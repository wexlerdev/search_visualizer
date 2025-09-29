package search

type Node struct {
	State		State
	Parent		*Node
	Action		string
	PathCost	int
	Depth		int
}

func (p * Node) MakeChildNode(problem Problem, action string) *Node {
	state := problem.Result(p.State, action)
	cost := p.PathCost + problem.StepCost(p.State, action, state)

	return &Node {
		State: state,
		Parent: p,
		Action: action,
		PathCost: cost,
		Depth: p.Depth + 1,
	}
}

//returns path from current node to root
func (n *Node) Path() []string {
	path := []string{}
	for current := n; current != nil; current = current.Parent {
		path = append([]string{current.State.Stringify()}, path...)
	}
	return path
}
