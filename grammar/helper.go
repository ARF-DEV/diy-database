package grammar

import (
	"fmt"
	"strings"
)

func nameOf(symbol Symbol) string {
	if name, ok := symbolToStr[symbol]; ok {
		return name
	}
	return fmt.Sprintf("symbol(%d)", symbol)
}

func StateToString(state State, productions []Production) string {
	var b strings.Builder
	for _, item := range state {
		fmt.Fprintf(&b, "%v\n", item)
		b.WriteString(productions[item.ProductionIdx].String())
		fmt.Fprintf(&b, "%v\n\n", item.String(productions))
	}
	b.WriteString("======================\n")
	return b.String()
}

func (p Production) String() string {
	parts := make([]string, len(p.Parts))
	for i, part := range p.Parts {
		parts[i] = nameOf(part)
	}
	return fmt.Sprintf("symbol: %s\nparts: [%s]\n", nameOf(p.Symbol), strings.Join(parts, ","))
}

func (item LRItem) String(productions []Production) string {
	production := productions[item.ProductionIdx]
	parts := make([]string, 0, len(production.Parts)+1)
	for i, part := range production.Parts {
		if i == item.DotPosition {
			parts = append(parts, "*")
		}
		parts = append(parts, nameOf(part))
	}
	if item.DotPosition >= len(production.Parts) {
		parts = append(parts, "*")
	}
	return strings.Join(parts, " ")
}

var symbolToStr = map[Symbol]string{
	AugmentStart:    "Augment_Start",
	KeywordSelect:   "Keyword_Select",
	KeywordFrom:     "Keyword_From",
	Identifier:      "Ident",
	OperatorSemi:    "Semi",
	OperatorComma:   "Comma",
	Statement:       "Statement",
	StatementSelect: "Statement_Select",
	SelectList:      "Select_List",
}
