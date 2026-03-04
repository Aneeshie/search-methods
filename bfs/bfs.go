package bfs

import (
	"fmt"
	"search-problems/model"
	"search-problems/problem"
)

func Solve(initState model.State) {

	queue := []model.State{initState}
	visited := make(map[[2]int]bool)

	exploredNodes := 0

	for len(queue) > 0 {

		current := queue[0]
		queue = queue[1:]

		key := [2]int{current.Jug1, current.Jug2}

		if visited[key] {
			continue
		}

		visited[key] = true
		exploredNodes++

		if problem.IsGoalState(current) {
			fmt.Println("Solution found")
			fmt.Println("Number of explored nodes: ", exploredNodes)

			for _, s := range current.Path {
				fmt.Println(s.Jug1, s.Jug2)
			}

			fmt.Println(current.Jug1, current.Jug2)
			return
		}

		nextStates := problem.GetNewStates(current)

		for _, n := range nextStates {
			queue = append(queue, n)
		}

	}

}
