package iddfs

import (
	"fmt"
	"search-problems/model"
	"search-problems/problem"
)

func Solve(start model.State, maxDepth int) {

	nodesExplored := 0

	for i := 0; i <= maxDepth; i++ {

		visited := make(map[[2]int]bool)

		found, nodes := dls(start, i, visited)
		nodesExplored += nodes

		if found != nil {

			fmt.Println("Solution found at depth :", i)

			for _, s := range found.Path {
				fmt.Println(s.Jug1, s.Jug2)
			}

			fmt.Println(found.Jug1, found.Jug2)

			fmt.Println("Nodes explored:", nodesExplored)

			return
		}
	}
}

func dls(state model.State, limit int, visited map[[2]int]bool) (*model.State, int) {

	nodes := 1

	key := [2]int{state.Jug1, state.Jug2}

	if visited[key] {
		return nil, nodes
	}

	visited[key] = true

	if problem.IsGoalState(state) {
		return &state, nodes
	}

	if limit == 0 {
		return nil, nodes
	}

	nextStates := problem.GetNewStates(state)

	for _, next := range nextStates {

		result, n := dls(next, limit-1, visited)
		nodes += n

		if result != nil {
			return result, nodes
		}
	}

	return nil, nodes
}
