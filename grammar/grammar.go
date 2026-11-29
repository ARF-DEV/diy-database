// go struct based context free grammar implementation
package grammar

import (
	"fmt"
)

type (
	Symbol     int
	Production struct {
		Symbol Symbol
		Parts  []Symbol
	}
	LRItem struct {
		ProductionIdx int
		DotPosition   int

		parentStateIdx int
	}

	// Note: states == item sets
	State []LRItem
)

const (
	// terminal symbols
	AugmentStart Symbol = iota
	KeywordSelect
	KeywordFrom
	Identifier
	OperatorSemi
	OperatorComma

	// non-terminal symbols
	Statement // augment grammar
	StatementSelect
	SelectList
)

// symbols expect augment grammar
var symbols []Symbol = []Symbol{
	AugmentStart,
	KeywordSelect,
	KeywordFrom,
	Identifier,
	OperatorSemi,
	OperatorComma,
	Statement,
	StatementSelect,
	SelectList,
}

type generator struct {
	startSymbol     Symbol
	productions     []Production
	visited         map[LRItem]int
	transitionTable [][]int
}

func NewGenerator(productions []Production, startSymbol Symbol, ignoreStart bool) generator {
	g := generator{
		startSymbol: startSymbol,
		visited:     map[LRItem]int{},
	}
	if ignoreStart {
		g.productions = productions
	} else {
		p := make([]Production, len(productions)+1)
		p[0] = g.augment()
		for i := 1; i < len(p); i++ {
			p[i] = productions[i-1]
		}
		g.productions = p
	}
	return g
}

func (g *generator) closure(symbol Symbol) []LRItem {
	lrItems := []LRItem{}
	for idx, p := range g.productions {
		if p.Symbol == symbol {
			lrItems = append(lrItems, LRItem{ProductionIdx: idx, DotPosition: 0})
		}
	}
	return lrItems
}

func (g *generator) getStateV2(item LRItem, id int) State {
	state := State{}
	// item.parentStateIdx = id
	stack := []LRItem{item}

	for len(stack) > 0 {
		currentItem := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if _, visited := g.visited[item]; visited {
			continue
		}
		g.visited[currentItem] = id
		state = append(state, currentItem)

		if currentItem.DotPosition >= len(g.productions[currentItem.ProductionIdx].Parts) {
			continue
		}

		nextSymbol := g.productions[currentItem.ProductionIdx].Parts[currentItem.DotPosition]
		if !isNonTerminal(nextSymbol) {
			continue
		}

		clsr := g.closureV2(nextSymbol, nil)
		// for i := range len(clsr) {
		// 	clsr[i].parentStateIdx = id
		// }
		state = append(state, clsr...)
	}
	return state
}

func (g *generator) closureV2(sym Symbol, visited []bool) []LRItem {
	if visited == nil {
		visited = make([]bool, len(symbols))
	}

	clsr := []LRItem{}
	if !isNonTerminal(sym) || visited[sym] {
		return []LRItem{}
	}
	visited[sym] = true

	for idx, p := range g.productions {
		if p.Symbol == sym {
			clsr = append(clsr, LRItem{ProductionIdx: idx, DotPosition: 0})
			clsr = append(clsr, g.closureV2(p.Parts[0], visited)...)
		}
	}

	return clsr
}

func isNonTerminal(symbol Symbol) bool {
	nonTerminalMap := map[Symbol]struct{}{
		AugmentStart:    {},
		StatementSelect: {},
		Statement:       {},
		SelectList:      {},
	}
	_, found := nonTerminalMap[symbol]
	return found
}

// TODO: find out ways to generate transition matrix
func (g *generator) GenerateStatesV2() []State {
	states := []State{}
	startItemStack := []LRItem{
		{ProductionIdx: 0, DotPosition: 0},
	}

	for len(startItemStack) > 0 {
		startItem := startItemStack[len(startItemStack)-1]
		startItemStack = startItemStack[:len(startItemStack)-1]

		curState := len(states)
		state := g.getStateV2(startItem, curState)
		states = append(states, state)
		if startItem.DotPosition < len(g.productions[startItem.ProductionIdx].Parts) {
			// next state
			for _, stateItem := range state {
				stateItem.DotPosition++
				stateItem.parentStateIdx = curState
				if stateItem.DotPosition > len(g.productions[stateItem.ProductionIdx].Parts) {
					continue
				}
				startItemStack = append(startItemStack, stateItem)
			}
		}
	}
	return states
}

func (g *generator) GenerateStates() []State {
	// start from augment
	stack := []LRItem{
		{ProductionIdx: 0, DotPosition: 0},
	}
	states := []State{}
	for len(stack) > 0 {
		item := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// all state start with one start LR item
		state := g.getState(item)
		states = append(states, state)
		curState := len(states) - 1
		// handle transition
		for _, s := range state {
			production := g.productions[s.ProductionIdx]
			if s.DotPosition < len(production.Parts) {
				// transition
				sCopy := s
				sCopy.DotPosition++
				sCopy.parentStateIdx = curState // record valid entry point to a state candidate
				stack = append(stack, sCopy)
			}
		}
	}
	return states
}

func (g *generator) getState(startState LRItem) []LRItem {
	stack := []LRItem{startState}
	finalState := []LRItem{}
	for len(stack) > 0 {
		// each stack item is a start of a state
		item := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, visited := g.visited[item]; visited {
			continue
		}
		if g.visited == nil {
			g.visited = map[LRItem]int{}
		}
		g.visited[item] = 0
		production := g.productions[item.ProductionIdx]
		if item.DotPosition < len(production.Parts) {
			nextSymbol := production.Parts[item.DotPosition]
			if isNonTerminal(nextSymbol) {
				stack = append(stack, g.closure(nextSymbol)...)
			}
		}
		finalState = append(finalState, item)
	}
	return finalState
}

func (g *generator) augment() Production {
	return Production{
		Symbol: AugmentStart,
		Parts: []Symbol{
			g.startSymbol,
		},
	}
}

func (g *generator) generateTransitionTable(states []State) [][]int {
	transitionTable := make([][]int, len(states))
	// TODO: maybe need some validation?

	// init empty table
	for i := range len(states) {
		row := make([]int, len(symbols))
		for i := range row {
			row[i] = -1
		}
		transitionTable[i] = row
	}
	fmt.Println(transitionTable)

	// the table dimensions are States x Symbols
	for i := range len(states) {
		state := states[i]
		fmt.Println("Debug state: ", i)
		for _, item := range state {
			p := g.productions[item.ProductionIdx]
			if item.DotPosition-1 == len(p.Parts) {
				fmt.Printf("DEBUG: EOF -> %s\n", item.String(g.productions))
				continue
			}

			sym := p.Parts[max(0, item.DotPosition-1)]
			fmt.Println(item.String(g.productions), sym, symbolToStr[sym], i)
			// TODO: i think this is related to conflict handling, need to learn how to handle this
			transitionTable[item.parentStateIdx][sym] = i // TODO: ?? maybe i ??
		}
	}
	return transitionTable
}
