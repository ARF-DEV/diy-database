// Package grammar provides the core data model for context-free grammars
// and LR items.
package grammar

type (
	Symbol int
	LRItem struct {
		ProductionIdx int
		DotPosition   int
	}
	Production struct {
		Symbol Symbol
		Parts  []Symbol
	}
	// State is a set of LR items.
	State []LRItem
)

const (
	// Terminal symbols.
	AugmentStart Symbol = iota
	KeywordSelect
	KeywordFrom
	Identifier
	OperatorSemi
	OperatorComma

	// Non-terminal symbols.
	Statement
	StatementSelect
	SelectList
)
