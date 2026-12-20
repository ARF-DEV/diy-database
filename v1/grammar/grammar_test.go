package grammar

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProductionString(t *testing.T) {
	production := Production{
		Symbol: SelectList,
		Parts:  []Symbol{SelectList, OperatorComma, Identifier},
	}
	expected := "symbol: Select_List\nparts: [Select_List,Comma,Ident]\n"
	assert.Equal(t, expected, production.String())
}

func TestLRItemString(t *testing.T) {
	productions := []Production{
		{
			Symbol: SelectList,
			Parts:  []Symbol{SelectList, OperatorComma, Identifier},
		},
	}

	cases := []struct {
		name     string
		item     LRItem
		expected string
	}{
		{
			name:     "dot at start",
			item:     LRItem{ProductionIdx: 0, DotPosition: 0},
			expected: "* Select_List Comma Ident",
		},
		{
			name:     "dot in middle",
			item:     LRItem{ProductionIdx: 0, DotPosition: 2},
			expected: "Select_List Comma * Ident",
		},
		{
			name:     "dot at end",
			item:     LRItem{ProductionIdx: 0, DotPosition: 3},
			expected: "Select_List Comma Ident *",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.item.String(productions))
		})
	}
}
