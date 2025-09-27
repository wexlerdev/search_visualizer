package search

type Problem interface {
	InitialState() 					State
	IsGoalState(state State)		bool
	Actions(state State)			[]string
	Result(state State, action string)	State
	StepCost(state1 State, action string, state2 State) int
}
