package search

//stack frontier typically used for DFS
type StackFrontier struct {
	nodes	[]*Node
}

func NewStackFrontier() *StackFrontier {
	return &StackFrontier{nodes: []*Node{}}
}

func (f *StackFrontier) Add(node *Node) {
	f.nodes = append(f.nodes, node)
}

func (f *StackFrontier) Remove() *Node {
	//remove the node at the top/end of slice
	if f.IsEmpty() {
		return nil
	}
	node := f.nodes[len(f.nodes) - 1]
	f.nodes = f.nodes[:len(f.nodes) -1]
	return node
}

func (f *StackFrontier) IsEmpty() bool {
	return len(f.nodes) == 0
}
