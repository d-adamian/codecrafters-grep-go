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

	isMatching, _ := matcher.MatchPattern()
	return isMatching, nil
}

func (m *Matcher) matchesElementAtPosition(element *patterns.PatternElement, position int) (bool, int) {
	switch {
	case position >= len(m.Runes):
		isMatching := element.Type == patterns.EndOfString
		return isMatching, 0
	case element.Type == patterns.StartOfString:
		isMatching := position == 0
		return isMatching, 0
	default:
		r := m.Runes[position]
		return element.CharMatcher.IsMatching(r), 1
	}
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
			isMatch, consumed := ss.matcher.matchesElementAtPosition(ss.currentState, ss.pos)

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
		case patterns.ZeroOrMoreTimes:
			ss.processZeroOrMore()

			continue
		default:
			return false, 0, fmt.Errorf("unsupported quantifier: %v", ss.currentState.Quantifier)
		}
	}

	return true, ss.pos, nil
}

func (ss *searchState) processZeroOrMore() {
	backtrackState := backtrackItem{
		isBacktrackable: true,
		state:           ss.currentState,
		consumptions:    stack[int]{},
	}

	for {
		if ss.pos >= len(ss.matcher.Runes) {
			if backtrackState.consumptions.isEmpty() {
				backtrackState.consumptions.push(0)
				backtrackState.isBacktrackable = false
			}
			ss.backtrackStack.push(backtrackState)
			ss.currentState = ss.queue.popFront()
			break
		}

		isMatch, consumed := ss.matcher.matchesElementAtPosition(ss.currentState, ss.pos)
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
	ss.backtrackStack.push(backtrackItem{
		isBacktrackable: false,
		state:           ss.currentState,
		consumptions:    stack[int]{[]int{consumed}},
	})
	ss.pos += consumed
	ss.currentState = ss.queue.popFront()
}
