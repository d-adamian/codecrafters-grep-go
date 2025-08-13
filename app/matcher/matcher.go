package matcher

import (
	"fmt"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

type Matcher struct {
	Runes    []rune
	Pattern  patterns.Pattern
	MatchPos int
}

type backtrackItem struct {
	isBacktrackable bool
	state           *patterns.PatternElement
	consumptions    stack[int]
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
		Runes:    []rune(string(line)),
		Pattern:  pattern,
		MatchPos: 0,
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
	matcher        *Matcher
	queue          deque[patterns.PatternElement]
	pos            int
	backtrackStack stack[backtrackItem]
	currentState   *patterns.PatternElement
}

func (m *Matcher) newSearchState(startPos int) *searchState {
	queue := deque[patterns.PatternElement]{}
	for _, elem := range m.Pattern {
		queue.pushBack(&elem)
	}

	currentState := queue.popFront()
	return &searchState{
		matcher:        m,
		queue:          queue,
		pos:            startPos,
		backtrackStack: stack[backtrackItem]{},
		currentState:   currentState,
	}
}

func (ss *searchState) backtrack() bool {
	ss.queue.pushFront(ss.currentState)
	couldBacktrack := false

	for !ss.backtrackStack.isEmpty() {
		stackItem := ss.backtrackStack.pop()

		if stackItem.isBacktrackable {
			if stackItem.consumptions.isEmpty() {
				ss.queue.pushFront(stackItem.state)
				continue
			}

			n := stackItem.consumptions.pop()
			ss.pos -= n
			ss.backtrackStack.push(backtrackItem{
				isBacktrackable: stackItem.isBacktrackable,
				state:           stackItem.state,
				consumptions:    stackItem.consumptions,
			})
			couldBacktrack = true
			break
		} else {
			ss.queue.pushFront(stackItem.state)
			for _, n := range stackItem.consumptions.items {
				ss.pos -= n
			}
		}
	}

	if couldBacktrack {
		ss.currentState = ss.queue.popFront()
	}

	return couldBacktrack
}

func (ss *searchState) matches() (bool, int, error) {

	for ss.currentState != nil {
		switch ss.currentState.Quantifier {
		case patterns.ExactlyOnce:
			isMatch, consumed := ss.matchesElementAtPosition()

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
			ss.processZeroOrOnce()
			continue
		case patterns.ZeroOrMoreTimes:
			ss.processZeroOrMore()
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
		consumptions:    stack[int]{consumptions},
	}
}

func (ss *searchState) pushBacktrackItem(isBacktrackable bool, consumptions ...int) {
	ss.backtrackStack.push(ss.newBacktrackItem(isBacktrackable, consumptions...))
}

func (ss *searchState) processZeroOrOnce() {
	if ss.isAfterEndOfString() {
		ss.pushBacktrackItem(false, 0)
		ss.currentState = ss.queue.popFront()
	} else {
		isMatch, consumed := ss.matchesElementAtPosition()
		ss.pos += consumed
		ss.pushBacktrackItem(isMatch && consumed > 0, consumed)
		ss.currentState = ss.queue.popFront()
	}
}

func (ss *searchState) isAfterEndOfString() bool {
	return ss.pos >= len(ss.matcher.Runes)
}

func (ss *searchState) processZeroOrMore() {
	backtrackState := ss.newBacktrackItem(true)

	for {
		if ss.isAfterEndOfString() {
			if backtrackState.consumptions.isEmpty() {
				backtrackState.consumptions.push(0)
				backtrackState.isBacktrackable = false
			}
			ss.backtrackStack.push(backtrackState)
			ss.currentState = ss.queue.popFront()
			break
		}

		isMatch, consumed := ss.matchesElementAtPosition()
		if !isMatch || consumed == 0 {
			if backtrackState.consumptions.isEmpty() {
				backtrackState.consumptions.push(0)
				backtrackState.isBacktrackable = false
			}
			ss.backtrackStack.push(backtrackState)
			ss.currentState = ss.queue.popFront()
			break
		}

		backtrackState.consumptions.push(consumed)
		ss.pos += consumed
	}
}

func (ss *searchState) pushExactlyOnce(consumed int) {
	ss.pushBacktrackItem(false, consumed)
	ss.pos += consumed
	ss.currentState = ss.queue.popFront()
}

func (ss *searchState) matchesElementAtPosition() (bool, int) {
	element := ss.currentState
	switch {
	case ss.pos >= len(ss.matcher.Runes):
		isMatching := element.Type == patterns.EndOfString
		return isMatching, 0
	case element.Type == patterns.StartOfString:
		isMatching := ss.pos == 0
		return isMatching, 0
	default:
		r := ss.matcher.Runes[ss.pos]
		if element.CharMatcher.IsMatching(r) {
			return true, 1
		}
		return false, 0
	}
}
