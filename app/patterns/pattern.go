package patterns

type ElementType int

const (
	LiteralChar ElementType = iota
	DigitSymbol
)

type Pattern struct {
	Type ElementType
	Value string
}