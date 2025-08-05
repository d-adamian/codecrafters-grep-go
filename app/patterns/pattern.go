package patterns

type ElementType int

const (
	LiteralChar ElementType = iota
	DigitSymbol
	AlphaNumericChar
)

type Pattern struct {
	Type ElementType
	Value string
}