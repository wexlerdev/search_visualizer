package search

import (
	
)

func UniformCostSearch(problem Problem) *Node {
	root := &Node{
		State: problem.InitialState(),
		PathCost: 0,
	}

	frontier := NewPriorityQueueFrontier()
	frontier.Add(root)

    explored := make(map[string]float64) // stores best cost so far per state

	for !frontier.IsEmpty() {
		node := frontier.Remove()
		
		//check if this is the goal node
		if problem.IsGoalState(node.State) {
			return node
		}
        // If this node is worse than an already found path, skip it
        if prevCost, seen := explored[node.State.Key()]; seen && float64(node.PathCost) > prevCost {
            continue
        }
		//add the current node to explored
		explored[node.State.Key()] = float64(node.PathCost)

        for _, action := range problem.Actions(node.State) {
            child := node.MakeChildNode(problem, action)

            // If the child’s path is cheaper than previously known, or unseen, add to frontier
            bestCost, seen := explored[child.State.Key()]
            if !seen || float64(child.PathCost) < bestCost {
                frontier.Add(child)
            }
        }
	}
	return nil
}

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
