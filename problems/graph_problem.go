package problems

import (
	"search-visualizer/search"
	"fmt"
)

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
	Edges			map[string][]string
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
	return gp.Edges[gs.Label]
		
}

func (gp * GraphProblem) Result(state search.State, action string)	search.State {
	//action is a string with the label of the next node
	//is there any consideration needed with state? Since result is from action,
	//can we assume that the next state is simply action?
	return GraphState{Label: action}

}

func (gp * GraphProblem) StepCost(state1 search.State, action string, state2 search.State) int {
	return 1
}
