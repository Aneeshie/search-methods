package dfs

import (
	"fmt"
	"search-problems/model"
	"search-problems/problem"
)

func Solve(start model.State) {

	stack := []model.State{start}
	visited := make(map[[2]int]bool)

	exploredNodes := 0

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		key := [2]int{current.Jug1, current.Jug2}

		if visited[key] {
			continue
		}

		visited[key] = true
		exploredNodes++

		if problem.IsGoalState(current) {
			fmt.Println("Solution found: ")

			fmt.Println("Number of nodes explored: ", exploredNodes)

			for _, s := range current.Path {
				fmt.Println(s.Jug1, s.Jug2)
			}

			fmt.Println(current.Jug1, current.Jug2)
			return
		}

		nextStates := problem.GetNewStates(current)

		for _, n := range nextStates {
			stack = append(stack, n)
		}

	}
}
