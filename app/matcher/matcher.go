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
	consumptions    []int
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

func (m *Matcher) MatchPattern() (bool, int) {
	for startPos := range len(m.Runes) {
		isMatching, consumed := m.matchesPatternAtPosition(startPos)
		if isMatching {
			return isMatching, consumed
		}
	}
	return false, 0
}

func (m *Matcher) matchesPatternAtPosition(startPos int) (bool, int) {
	queue := deque{}
	for _, elem := range m.Pattern {
		queue.pushBack(&elem)
	}

	pos := startPos
	backtrackStack := stack{}
	currentState := queue.popFront()

	backtrack := func() bool {
		queue.pushFront(currentState)
		couldBacktrack := false

		for !backtrackStack.isEmpty() {
			stackItem := backtrackStack.pop()

			if stackItem.isBacktrackable {
				if len(stackItem.consumptions) == 0 {
					queue.pushFront(stackItem.state)
					continue
				}

				n := stackItem.consumptions[len(stackItem.consumptions)-1]
				consumptions := stackItem.consumptions[:len(stackItem.consumptions)-1]
				pos -= n
				backtrackStack.push(backtrackItem{
					isBacktrackable: stackItem.isBacktrackable,
					state:           stackItem.state,
					consumptions:    consumptions,
				})
				couldBacktrack = true
				break
			} else {
				queue.pushFront(stackItem.state)
				for _, n := range stackItem.consumptions {
					pos -= n
				}
			}
		}

		if couldBacktrack {
			currentState = queue.popFront()
		}

		return couldBacktrack
	}

	for currentState != nil {
		switch currentState.Quantifier {
		case patterns.ExactlyOnce:
			isMatch, consumed := m.matchesElementAtPosition(currentState, pos)

			if !isMatch {
				indexBeforeBacktracking := pos
				couldBacktrack := backtrack()
				if !couldBacktrack {
					return false, indexBeforeBacktracking
				}
				continue
			}

			backtrackStack.push(backtrackItem{
				isBacktrackable: false,
				state:           currentState,
				consumptions:    []int{consumed},
			})
			pos += consumed
			currentState = queue.popFront()
			continue
		case patterns.ZeroOrMoreTimes:
			backtrackState := backtrackItem{
				isBacktrackable: true,
				state:           currentState,
				consumptions:    []int{},
			}

			for {
				if pos >= len(m.Runes) {
					if len(backtrackState.consumptions) == 0 {
						backtrackState.consumptions = append(backtrackState.consumptions, 0)
						backtrackState.isBacktrackable = false
					}
					backtrackStack.push(backtrackState)
					currentState = queue.popFront()
					break
				}

				isMatch, consumed := m.matchesElementAtPosition(currentState, pos)
				if !isMatch || consumed == 0 {
					if len(backtrackState.consumptions) == 0 {
						backtrackState.consumptions = append(backtrackState.consumptions, 0)
						backtrackState.isBacktrackable = false
					}
					backtrackStack.push(backtrackState)
					currentState = queue.popFront()
					break
				}

				backtrackState.consumptions = append(backtrackState.consumptions, consumed)
				pos += consumed
			}

			continue
		default:
			// TODO: return error
			fmt.Println("Unsupported quantifier")
		}
	}

	return true, pos
}

type deque struct {
	items []*patterns.PatternElement
}

func (d *deque) pushFront(item *patterns.PatternElement) {
	d.items = append([]*patterns.PatternElement{item}, d.items...)
}

func (d *deque) isEmpty() bool {
	return len(d.items) == 0
}

func (d *deque) popFront() *patterns.PatternElement {
	if d.isEmpty() {
		return nil
	}
	item := d.items[0]
	d.items = d.items[1:]
	return item
}

func (d *deque) pushBack(item *patterns.PatternElement) {
	d.items = append(d.items, item)
}

type stack struct {
	items []backtrackItem
}

func (s *stack) push(item backtrackItem) {
	s.items = append(s.items, item)
}

func (s *stack) isEmpty() bool {
	return len(s.items) == 0
}

func (s *stack) pop() backtrackItem {
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item
}
