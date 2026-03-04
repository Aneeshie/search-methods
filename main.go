package main

import (
	"fmt"
	"search-problems/bfs"
	"search-problems/dfs"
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
	startTimeDFS := time.Now()
	dfs.Solve(start)
	fmt.Println("Time taken: ", time.Since(startTimeDFS))

}
