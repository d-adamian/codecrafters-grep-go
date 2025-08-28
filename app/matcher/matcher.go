package matcher

import (
	"fmt"
	"slices"

	"github.com/codecrafters-io/grep-starter-go/app/containers"
	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

type Matcher struct {
	Runes   []rune
	Pattern patterns.Pattern
}

type backtrackItem struct {
	isBacktrackable bool
	state           *patterns.PatternElement
	consumptions    containers.Stack[int]
}

func (bi backtrackItem) String() string {
	return fmt.Sprintf("BI: %v %v %v", bi.isBacktrackable, bi.state, bi.consumptions)
}

func NewMatcher(line []byte, regex string) (*Matcher, error) {
	p := parser.NewParser(regex)
	pattern, err := p.Parse()
	if err != nil {
		return nil, err
	}
	return &Matcher{
		Runes:   []rune(string(line)),
		Pattern: pattern,
	}, nil
}

func MatchLine(line []byte, regex string) (bool, error) {
	matcher, err := NewMatcher(line, regex)
	if err != nil {
		return false, err
	}

	isMatching, err := matcher.MatchPattern()
	return isMatching, err
}

func (m *Matcher) MatchPattern() (bool, error) {
	for startPos := range len(m.Runes) {
		searchState := m.newSearchState(startPos)
		isMatching, _, err := searchState.matches()
		if err != nil {
			return false, err
		}
		if isMatching {
			return isMatching, nil
		}
	}
	return false, nil
}

type searchState struct {
	matcher               *Matcher
	queue                 containers.Deque[patterns.PatternElement]
	pos                   int
	backtrackStack        containers.Stack[backtrackItem]
	currentState          *patterns.PatternElement
	matchedBackreferences []string
}

func (ss *searchState) String() string {
	return fmt.Sprintf("SS: queue=%q, pos=%d, stack=%q, current=%q", ss.queue, ss.pos, ss.backtrackStack, ss.currentState)
}

func (m *Matcher) newSearchState(startPos int) *searchState {
	queue := containers.Deque[patterns.PatternElement]{}
	for _, elem := range m.Pattern {
		queue.PushBack(&elem)
	}

	currentState := queue.PopFront()
	return &searchState{
		matcher:        m,
		queue:          queue,
		pos:            startPos,
		backtrackStack: containers.Stack[backtrackItem]{},
		currentState:   currentState,
	}
}

func (ss *searchState) backtrack() bool {
	ss.queue.PushFront(ss.currentState)
	couldBacktrack := false

	for !ss.backtrackStack.IsEmpty() {
		stackItem := ss.backtrackStack.Pop()

		if stackItem.isBacktrackable {
			if stackItem.consumptions.IsEmpty() {
				ss.queue.PushFront(stackItem.state)
				continue
			}

			n := stackItem.consumptions.Pop()
			ss.pos -= n
			ss.backtrackStack.Push(backtrackItem{
				isBacktrackable: stackItem.isBacktrackable,
				state:           stackItem.state,
				consumptions:    stackItem.consumptions,
			})
			couldBacktrack = true
			break
		} else {
			ss.queue.PushFront(stackItem.state)
			for _, n := range stackItem.consumptions.Items {
				ss.pos -= n
			}
		}
	}

	if couldBacktrack {
		ss.currentState = ss.queue.PopFront()
	}

	return couldBacktrack
}

func (ss *searchState) matches() (bool, int, error) {
	for ss.currentState != nil {
		switch ss.currentState.Quantifier {
		case patterns.ExactlyOnce:
			isMatch, consumed, err := ss.matchesElementAtPosition()
			if err != nil {
				return false, 0, err
			}

			if !isMatch {
				indexBeforeBacktracking := ss.pos
				couldBacktrack := ss.backtrack()
				if !couldBacktrack {
					return false, indexBeforeBacktracking, nil
				}
				continue
			}

			ss.pushExactlyOnce(consumed)
			continue
		case patterns.ZeroOrOnce:
			if err := ss.processZeroOrOnce(); err != nil {
				return false, 0, err
			}
			continue
		case patterns.ZeroOrMoreTimes:
			if err := ss.processZeroOrMore(); err != nil {
				return false, 0, err
			}
			continue
		default:
			return false, 0, fmt.Errorf("unsupported quantifier: %v", ss.currentState.Quantifier)
		}
	}

	return true, ss.pos, nil
}

func (ss *searchState) newBacktrackItem(isBacktrackable bool, consumptions ...int) backtrackItem {
	return backtrackItem{
		isBacktrackable: isBacktrackable,
		state:           ss.currentState,
		consumptions:    containers.Stack[int]{Items: consumptions},
	}
}

func (ss *searchState) pushBacktrackItem(isBacktrackable bool, consumptions ...int) {
	if ss.currentState.Type == patterns.Alternatives {
		// Push was already done in matchesItemAtPosition()
		return
	}
	ss.backtrackStack.Push(ss.newBacktrackItem(isBacktrackable, consumptions...))
}

func (ss *searchState) processZeroOrOnce() error {
	if ss.isAfterEndOfString() {
		ss.pushBacktrackItem(false, 0)
		ss.currentState = ss.queue.PopFront()
	} else {
		isMatch, consumed, err := ss.matchesElementAtPosition()
		if err != nil {
			return err
		}
		ss.pos += consumed
		ss.pushBacktrackItem(isMatch && consumed > 0, consumed)
		ss.currentState = ss.queue.PopFront()
	}
	return nil
}

func (ss *searchState) isAfterEndOfString() bool {
	return ss.pos >= len(ss.matcher.Runes)
}

func (ss *searchState) processZeroOrMore() error {
	backtrackState := ss.newBacktrackItem(true)

	for {
		if ss.isAfterEndOfString() {
			if backtrackState.consumptions.IsEmpty() {
				backtrackState.consumptions.Push(0)
				backtrackState.isBacktrackable = false
			}
			ss.backtrackStack.Push(backtrackState)
			ss.currentState = ss.queue.PopFront()
			break
		}

		isMatch, consumed, err := ss.matchesElementAtPosition()
		if err != nil {
			return err
		}
		if !isMatch || consumed == 0 {
			if backtrackState.consumptions.IsEmpty() {
				backtrackState.consumptions.Push(0)
				backtrackState.isBacktrackable = false
			}
			ss.backtrackStack.Push(backtrackState)
			ss.currentState = ss.queue.PopFront()
			break
		}

		backtrackState.consumptions.Push(consumed)
		ss.pos += consumed
	}
	return nil
}

func (ss *searchState) pushExactlyOnce(consumed int) {
	ss.pushBacktrackItem(false, consumed)
	ss.pos += consumed
	ss.currentState = ss.queue.PopFront()
}

func (ss *searchState) matchesElementAtPosition() (bool, int, error) {
	element := ss.currentState
	switch {
	case ss.pos >= len(ss.matcher.Runes):
		isMatching := element.Type == patterns.EndOfString
		return isMatching, 0, nil
	case element.Type == patterns.StartOfString:
		isMatching := ss.pos == 0
		return isMatching, 0, nil
	case element.Type == patterns.Alternatives:
		alternatives := element.Alternatives
		restOfLine := ss.matcher.Runes[ss.pos:]

		currentBackRefIdx := len(ss.matchedBackreferences)
		ss.matchedBackreferences = append(ss.matchedBackreferences, "")

		backtrackStack := ss.backtrackStack.Copy()

		for _, subPattern := range alternatives {
			subMatcher := &Matcher{Runes: restOfLine, Pattern: subPattern}
			subSearchState := subMatcher.newSearchState(0)
			subSearchState.matchedBackreferences = ss.matchedBackreferences
			isMatching, consumed, err := subSearchState.matches()
			if err != nil {
				return false, 0, err
			}
			if isMatching {
				matchedPart := restOfLine[:consumed]
				ss.matchedBackreferences = subSearchState.matchedBackreferences
				ss.matchedBackreferences[currentBackRefIdx] = string(matchedPart)

				for _, item := range subSearchState.backtrackStack.Items {
					backtrackStack.Push(item)
				}
				ss.backtrackStack = *backtrackStack

				return true, consumed, nil
			}
		}
		ss.matchedBackreferences = slices.Delete(ss.matchedBackreferences, currentBackRefIdx, currentBackRefIdx+1)
		return false, 0, nil
	case element.Type == patterns.Backreference:
		backrefIdx := element.BackreferenceNumber
		if backrefIdx <= 0 || backrefIdx > len(ss.matchedBackreferences) {
			return false, 0, fmt.Errorf("wrong backreference number: %v", element)
		}
		backref := ss.matchedBackreferences[backrefIdx-1]
		if backref == "" {
			return false, 0, fmt.Errorf("backreference not defined at position %d", ss.pos)
		}
		for i, backrefRune := range backref {
			shiftedPos := ss.pos + i
			if shiftedPos >= len(ss.matcher.Runes) {
				return false, 0, nil
			}
			currentRune := ss.matcher.Runes[shiftedPos]
			if backrefRune != currentRune {
				return false, 0, nil
			}
		}
		return true, len(backref), nil
	default:
		r := ss.matcher.Runes[ss.pos]
		if element.CharMatcher.IsMatching(r) {
			return true, 1, nil
		}
		return false, 0, nil
	}
}
