package grammar

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateState(t *testing.T) {
	t.Run("testing generate state", func(t *testing.T) {
		input := []Production{
			{
				Statement,
				[]Symbol{
					StatementSelect,
				},
			},
			{
				StatementSelect,
				[]Symbol{
					KeywordSelect,
					SelectList,
					KeywordFrom,
					Identifier,
					OperatorSemi,
				},
			},
			{
				Symbol: SelectList,
				Parts: []Symbol{
					SelectList,
					OperatorComma,
					Identifier,
				},
			},
		}
		expected := []State{
			{
				{ProductionIdx: 0, DotPosition: 0}, // augment -> * statement
				{ProductionIdx: 1, DotPosition: 0}, // statement -> * select_stmt
				{ProductionIdx: 2, DotPosition: 0}, // select_stmt -> * select_key ident from ident semi
			},
			{
				{ProductionIdx: 2, DotPosition: 1, parentStateIdx: 0}, // select_stmt -> select_key * select_list from ident semi
				{ProductionIdx: 3, DotPosition: 0, parentStateIdx: 0}, // select_list -> * select_list op_comma ident
			},
			{
				{ProductionIdx: 3, DotPosition: 1, parentStateIdx: 1}, // select_list -> select_list * op_comma ident
			},
			{
				{ProductionIdx: 3, DotPosition: 2, parentStateIdx: 2}, // select_list -> select_list op_comma * ident
			},
			{
				{ProductionIdx: 3, DotPosition: 3, parentStateIdx: 3}, // select_list -> select_list op_comma ident *
			},
			{
				{ProductionIdx: 2, DotPosition: 2, parentStateIdx: 1}, // select_stmt -> select_key select_list * from ident semi
			},
			{
				{ProductionIdx: 2, DotPosition: 3, parentStateIdx: 5}, // select_stmt -> select_key select_list from * ident semi
			},
			{
				{ProductionIdx: 2, DotPosition: 4, parentStateIdx: 6}, // select_stmt -> select_key select_list from ident * semi
			},
			{
				{ProductionIdx: 2, DotPosition: 5, parentStateIdx: 7}, // select_stmt -> select_key select_list from ident semi *
			},
			{
				{ProductionIdx: 1, DotPosition: 1, parentStateIdx: 0}, // statement -> select_stmt *
			},
			{
				{ProductionIdx: 0, DotPosition: 1, parentStateIdx: 0}, // augment -> statement *
			},
		}

		g := NewGenerator(input, Statement, false)
		states := g.GenerateStatesV2()
		printState(&g, states)
		assert.Equal(t, expected, states)
	})
}

func TestGenerateTransitionTable(t *testing.T) {
	t.Run("testing generate transition table", func(t *testing.T) {
		input := []Production{
			{
				Statement,
				[]Symbol{
					StatementSelect,
				},
			},
			{
				StatementSelect,
				[]Symbol{
					KeywordSelect,
					SelectList,
					KeywordFrom,
					Identifier,
					OperatorSemi,
				},
			},
			{
				SelectList,
				[]Symbol{
					SelectList,
					Identifier,
				},
			},
		}

		gen := NewGenerator(input, Statement, false)
		states := gen.GenerateStates()
		expected := [][]int{
			{-1, 1, -1, -1, -1, -1, 9, 8, -1},
			{-1, -1, -1, -1, -1, -1, -1, -1, 2},
			{-1, -1, -1, 3, -1, -1, -1, -1, -1},
			{-1, -1, -1, -1, -1, -1, -1, -1, -1},
			{-1, -1, 5, -1, -1, -1, -1, -1, -1},
			{-1, -1, -1, 6, -1, -1, -1, -1, -1},
			{-1, -1, -1, -1, 7, -1, -1, -1, -1},
			{-1, -1, -1, -1, -1, -1, -1, -1, -1},
			{-1, -1, -1, -1, -1, -1, -1, -1, -1},
			{-1, -1, -1, -1, -1, -1, -1, -1, -1},
		}
		printState(&gen, states)
		table := gen.generateTransitionTable(states)

		for _, s := range symbols {
			fmt.Println(s, symbolToStr[s])
		}
		for _, r := range table {
			fmt.Println(r)
		}

		require.Equal(t, expected, table)
	})
}

func printState(g *generator, s []State) {
	for i, s := range s {
		a := g.StateToString(s)
		fmt.Println("state", i)
		fmt.Println(a)
	}
	fmt.Println(g.productions)
}
