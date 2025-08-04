package patterns

type ElementType int

const (
	SingleChar ElementType = iota
)

type Pattern struct {
	Type ElementType
	Value string
}