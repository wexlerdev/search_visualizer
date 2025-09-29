package main

import (
    "fmt"
    "search-visualizer/problems"
    "search-visualizer/search"
)

func main() {
    // Example graph:
    // A → B → D → E
    // A → C → D
    edges := map[string][]string{
        "A": {"B", "C"},
        "B": {"D"},
        "C": {"D"},
        "D": {"E"},
        "E": {},
    }

    problem := &problems.GraphProblem{
        Initial: problems.GraphState{Label: "A"},
        Goal:    problems.GraphState{Label: "E"},
        Edges:   problems.NewUnweightedGraph(edges),
    }

    fmt.Println("=== BFS Graph Search ===")
    bfsResult := search.GraphSearch(problem, search.NewQueueFrontier())
    if bfsResult != nil {
        fmt.Println("Path:", bfsResult.Path())
    } else {
        fmt.Println("No path found")
    }

    fmt.Println("\n=== DFS Graph Search ===")
    dfsResult := search.GraphSearch(problem, search.NewStackFrontier())
    if dfsResult != nil {
        fmt.Println("Path:", dfsResult.Path())
    } else {
        fmt.Println("No path found")
    }
}
