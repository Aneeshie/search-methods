package main

import (
	"fmt"
	"search-problems/bfs"
	"search-problems/dfs"
	"search-problems/iddfs"
	"search-problems/model"
	"time"
)

func main() {
	start := model.NewState(0, 0, []model.State{})

	fmt.Println("BFS: ")
	startTime := time.Now()
	bfs.Solve(start)
	fmt.Println("Time taken: ", time.Since(startTime))

	fmt.Println("DFS: ")
	startTime = time.Now()
	dfs.Solve(start)
	fmt.Println("Time taken: ", time.Since(startTime))

	fmt.Println("IDDFS:")
	startTime = time.Now()
	iddfs.Solve(start, 10)
	fmt.Println("Time taken:", time.Since(startTime))
	fmt.Println("Number of nodes is large because, the same node is visited multiple times")

}
