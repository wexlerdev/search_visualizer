package problems

import (
	"search-visualizer/search"
	"fmt"
)

type Edge struct {
    To   string
    Cost int
}

type GraphState struct {
	Label string
} 

func (s GraphState) Key() string {
	return s.Label
}

func (s GraphState) Stringify() string {
	return fmt.Sprintf("Node(%s)", s.Label)
}

//Problem Time!
type GraphProblem struct {
	Initial			search.State
	Goal			search.State
	Edges			map[string][]Edge
}

//Initial State returns starting node
func (gp *GraphProblem) InitialState() search.State {
	return gp.Initial
}

func (gp * GraphProblem) IsGoalState(state search.State) bool {
	gs, ok := state.(GraphState)
	if !ok {
		panic(fmt.Sprintf("expected GraphState, got %T", state))
	}
	return gs.Label == gp.Goal.(GraphState).Label
}

func (gp * GraphProblem) Actions(state search.State) []string {
	gs, ok := state.(GraphState)
	if !ok {
		panic(fmt.Sprintf("expected GraphState, got %T", state))
	}
	edges := gp.Edges[gs.Label]
	actions := make([]string, len(edges))
	for i, e := range edges {
		actions[i] = e.To
	}
	return actions
}

func (gp * GraphProblem) Result(state search.State, action string)	search.State {
	//action is a string with the label of the next node
	//is there any consideration needed with state? Since result is from action,
	//can we assume that the next state is simply action?
	return GraphState{Label: action}

}

func (gp * GraphProblem) StepCost(state1 search.State, action string, state2 search.State) int {
	from := state1.(GraphState).Label
	for _, e := range gp.Edges[from] {
		if e.To == action {
			return e.Cost
		}
	}
	//if edge not found
	fmt.Println("EDGE NOT FOUND")
	return 1
}



// NewUnweightedGraph converts a map[string][]string into a weighted map with all costs = 1.
// This lets BFS/DFS tests continue using simple input.
func NewUnweightedGraph(edges map[string][]string) map[string][]Edge {
    out := make(map[string][]Edge)
    for src, dests := range edges {
        for _, d := range dests {
            out[src] = append(out[src], Edge{To: d, Cost: 1})
        }
    }
    return out
}
