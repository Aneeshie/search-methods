# Uninformed Search Algorithms in Go

### BFS, DFS and IDDFS using the Milk & Water Jug Problem

## Overview

This project demonstrates the implementation of **Uninformed Search algorithms** using the **Milk and Water Jug Problem** as a search problem.

The algorithms implemented are:

* Breadth First Search (BFS)
* Depth First Search (DFS)
* Iterative Deepening Depth First Search (IDDFS)

These algorithms explore the **state space of the problem** to reach a goal state.

The implementation is written in **Go** and structured using separate packages for each search strategy.

---

# Problem Description

The **Milk and Water Jug Problem** is a classic Artificial Intelligence search problem.

We are given:

* Jug 1 capacity = **4 liters**
* Jug 2 capacity = **3 liters**
* Initial state = **(0,0)** (both jugs empty)

Goal:

Measure **exactly 2 liters of water** in one of the jugs.

A state is represented as:

(Jug1, Jug2)

Example:

(3,0) means Jug1 contains 3 liters and Jug2 contains 0 liters.

---

# Allowed Operations

From any state we can perform the following operations:

1. Fill Jug1
2. Fill Jug2
3. Empty Jug1
4. Empty Jug2
5. Pour Jug1 → Jug2
6. Pour Jug2 → Jug1

These operations generate the **successor states** used by the search algorithms.

---

# Project Structure

```
search-problems/

bfs/
    bfs.go

dfs/
    dfs.go

iddfs/
    iddfs.go

model/
    state.go

problem/
    jug.go

main.go
```

Description:

* **model**
  Defines the State structure used across algorithms.

* **problem**
  Implements the Milk and Water Jug problem logic and state transitions.

* **bfs**
  Contains Breadth First Search implementation.

* **dfs**
  Contains Depth First Search implementation.

* **iddfs**
  Contains Iterative Deepening Depth First Search implementation.

* **main.go**
  Runs all algorithms and compares their performance.

---

# Running the Project

Initialize the module:

```
go mod init search-problems
```

Run the program:

```
go run .
```

Example output:

```
BFS:
Solution found
(0,0)
(0,3)
(3,0)
(3,3)
(4,2)

DFS:
Solution found
(0,0)
(0,3)
(3,0)
(3,3)
(4,2)

IDDFS:
Solution found
(0,0)
(4,0)
(4,3)
(0,3)
(3,0)
(3,3)
(4,2)
```

---

# Algorithms Implemented

## 1. Breadth First Search (BFS)

BFS explores the search space **level by level**.

It uses a **queue** to store the nodes that need to be explored.

Properties:

* Complete (always finds a solution if one exists)
* Optimal for problems with equal step cost
* High memory usage

---

## 2. Depth First Search (DFS)

DFS explores the **deepest branch first** before backtracking.

It uses a **stack** or recursion.

Properties:

* Low memory usage
* May find solution faster
* Does not guarantee optimal solution

---

## 3. Iterative Deepening DFS (IDDFS)

IDDFS combines BFS and DFS.

It repeatedly performs **Depth Limited Search** with increasing depth limits.

Example:

```
Depth = 0
Depth = 1
Depth = 2
Depth = 3
...
```

Properties:

* Memory efficient like DFS
* Finds optimal depth like BFS
* Re-explores nodes multiple times

---

# Performance Comparison

| Algorithm | Nodes Explored                | Solution Depth         | Memory Usage |
| --------- | ----------------------------- | ---------------------- | ------------ |
| BFS       | Medium                        | Optimal                | High         |
| DFS       | Low                           | Not guaranteed optimal | Low          |
| IDDFS     | High (due to repeated search) | Optimal depth          | Low          |

### Observations

**BFS**

* Explores nodes level by level
* Guarantees the shortest path
* Requires more memory due to queue storage

**DFS**

* Explores deep paths first
* May find solutions faster
* Uses very little memory

**IDDFS**

* Combines advantages of BFS and DFS
* Uses less memory than BFS
* Re-explores nodes multiple times, increasing total node expansions

---

# Conclusion

This project demonstrates how different **uninformed search strategies** explore the same problem space.

Key insights:

* BFS guarantees optimal solutions but uses more memory.
* DFS uses less memory but may produce non-optimal solutions.
* IDDFS provides optimal solutions with lower memory usage at the cost of additional computation.

These algorithms form the foundation for many **Artificial Intelligence search techniques**.

---

# Author

Implementation in **Go (Golang)** for educational purposes.
