package search_test

import (
    "search-visualizer/problems"
    "search-visualizer/search"
    "testing"
    "reflect"
)



//
// 1. "Happy Path" Tests (core correctness)
//
func TestBFSFindsShortestPath(t * testing.T) {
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

    result := search.GraphSearch(problem, search.NewQueueFrontier())
	got := result.Path()
    want := []string{"Node(A)", "Node(B)", "Node(D)", "Node(E)"}
    if len(got) != len(want) {
        t.Fatalf("expected path length %d, got %d", len(want), len(got))
    }

    if !reflect.DeepEqual(got, want) {
        t.Errorf("expected path %v, got %v", want, got)
    }
}


func TestBFSChoosesShortestOfTwoPaths(t *testing.T) {
    edges := map[string][]string{
        "A": {"B", "C"},
        "B": {"D", "E"},
        "C": {"E"},
        "E": {"G"},
        "D": {"F"},
		"F": {"G"},
    }

    // There are two paths:
    // A-B-D-F-G (length 5)
    // A-C-E-G (length 4)
    // BFS should find one shortest path 
    problem := &problems.GraphProblem{
        Initial: problems.GraphState{Label: "A"},
        Goal:    problems.GraphState{Label: "G"},
        Edges:   problems.NewUnweightedGraph(edges),
    }

    result := search.GraphSearch(problem, search.NewQueueFrontier())
    if result == nil {
        t.Fatalf("expected path, got nil")
    }

    got := result.Path()
    if len(got) != 4 {
        t.Errorf("expected shortest path of length 4, got %v", got)
    }
}

func TestDFSFindsAPath(t *testing.T) {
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
	result := search.GraphSearch(problem, search.NewStackFrontier())
    if result == nil {
        t.Fatalf("expected path, got nil")
    }

	got := result.Path()
    if got[0] != "Node(A)" || got[len(got)-1] != "Node(E)" {
        t.Errorf("DFS path must start at A and end at E, got %v", got)
    }

}

//
//Edge Cases
//

func TestNoSolutionReturnsNil(t *testing.T) {
    edges := map[string][]string{
        "A": {"B"},
        "B": {"C"},
        "C": {}, // E is never reached
    }

    problem := &problems.GraphProblem{
        Initial: problems.GraphState{Label: "A"},
        Goal:    problems.GraphState{Label: "E"},
        Edges:   problems.NewUnweightedGraph(edges),
    }

    result := search.GraphSearch(problem, search.NewQueueFrontier())
    if result != nil {
        t.Errorf("expected nil, got path %v", result.Path())
    }
}

// Test that GraphSearch handles cycles without infinite loops
func TestGraphSearchHandlesCycle(t *testing.T) {
    edges := map[string][]string{
        "A": {"B"},
        "B": {"C"},
        "C": {"A"}, // cycle back to A
    }

    problem := &problems.GraphProblem{
        Initial: problems.GraphState{Label: "A"},
        Goal:    problems.GraphState{Label: "Z"}, // unreachable
        Edges:   problems.NewUnweightedGraph(edges),
    }

    result := search.GraphSearch(problem, search.NewQueueFrontier())
    if result != nil {
        t.Errorf("expected nil (no goal), got path %v", result.Path())
    }
}


func TestGoalIsStartState(t *testing.T) {
    edges := map[string][]string{
        "A": {"B"},
        "B": {"C"},
    }

    problem := &problems.GraphProblem{
        Initial: problems.GraphState{Label: "A"},
        Goal:    problems.GraphState{Label: "A"},
        Edges:   problems.NewUnweightedGraph(edges),
    }

    result := search.GraphSearch(problem, search.NewQueueFrontier())
    if result == nil {
        t.Fatalf("expected path, got nil")
    }

    got := result.Path()
    want := []string{"Node(A)"}

    if !reflect.DeepEqual(got, want) {
        t.Errorf("expected path %v, got %v", want, got)
    }
}

//
// Unit Tests
//

// QueueFrontier should behave FIFO
func TestQueueFrontierFIFO(t *testing.T) {
    f := search.NewQueueFrontier()
    n1 := &search.Node{State: problems.GraphState{Label: "A"}}
    n2 := &search.Node{State: problems.GraphState{Label: "B"}}

    f.Add(n1)
    f.Add(n2)

    got1 := f.Remove()
    got2 := f.Remove()

    if got1.State.Key() != "A" || got2.State.Key() != "B" {
        t.Errorf("QueueFrontier is not FIFO, got order %v then %v", got1.State.Key(), got2.State.Key())
    }
}

// StackFrontier should behave LIFO
func TestStackFrontierLIFO(t *testing.T) {
    f := search.NewStackFrontier()
    n1 := &search.Node{State: problems.GraphState{Label: "A"}}
    n2 := &search.Node{State: problems.GraphState{Label: "B"}}

    f.Add(n1)
    f.Add(n2)

    got1 := f.Remove()
    got2 := f.Remove()

    if got1.State.Key() != "B" || got2.State.Key() != "A" {
        t.Errorf("StackFrontier is not LIFO, got order %v then %v", got1.State.Key(), got2.State.Key())
    }
}

//should be a min heap on path cost
func TestPriorityQueueFrontier(t *testing.T) {
    f := search.NewPriorityQueueFrontier()

    n1 := &search.Node{State: problems.GraphState{Label: "A"}, PathCost: 10}
    n2 := &search.Node{State: problems.GraphState{Label: "B"}, PathCost: 5}
    n3 := &search.Node{State: problems.GraphState{Label: "C"}, PathCost: 7}

    f.Add(n1)
    f.Add(n2)
    f.Add(n3)

    got := []string{}
    for !f.IsEmpty() {
        got = append(got, f.Remove().State.Key())
    }

    want := []string{"B", "C", "A"}
    if !reflect.DeepEqual(got, want) {
        t.Errorf("expected removal order %v, got %v", want, got)
    }
}

// Node.Path should build from root to leaf
func TestNodePathBuildsCorrectOrder(t *testing.T) {
    a := &search.Node{State: problems.GraphState{Label: "A"}}
    b := &search.Node{State: problems.GraphState{Label: "B"}, Parent: a}
    c := &search.Node{State: problems.GraphState{Label: "C"}, Parent: b}

    got := c.Path()
    want := []string{"Node(A)", "Node(B)", "Node(C)"}

    if !reflect.DeepEqual(got, want) {
        t.Errorf("expected path %v, got %v", want, got)
    }
}
