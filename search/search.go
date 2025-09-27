package search

func TreeSearch(problem Problem, frontier Frontier) *Node {
	root := &Node{State: problem.InitialState()}
	frontier.Add(root)

	for !frontier.IsEmpty() {
		node := frontier.Remove()	
		if problem.IsGoalState(node.State) {
			return node
		}
		//if node is node the goal, then expand it (generate children and add to frontier)
		for _, action := range problem.Actions(node.State) {
			child := node.MakeChildNode(problem, action)
			frontier.Add(child)
		}
	}
	return nil
}

func GraphSearch(problem Problem, frontier Frontier) *Node {
	root := &Node{State: problem.InitialState()}
	frontier.Add(root)

	explored := make(map[string]bool)

	for !frontier.IsEmpty() {
		node := frontier.Remove()
		if problem.IsGoalState(node.State) {
			return node
		}

		if !explored[node.State.Key()] {
			explored[node.State.Key()] = true
			for _, action := range problem.Actions(node.State) {
				child := node.MakeChildNode(problem, action)
				frontier.Add(child)
			}
		}
	}
	return nil
}
