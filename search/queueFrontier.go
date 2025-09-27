package search

type QueueFrontier struct {
	nodes	[]*Node
}

func NewQueueFrontier() *QueueFrontier {
	return &QueueFrontier{nodes: []*Node{}}
}

func (f *QueueFrontier) Add(node *Node) {
	f.nodes = append(f.nodes, node)
}

func (f *QueueFrontier) Remove() *Node {
	if f.IsEmpty() {
		return nil
	}
	node := f.nodes[0]
	f.nodes = f.nodes[1:]
	return node
}

func (f *QueueFrontier) IsEmpty() bool {
	return len(f.nodes) == 0
}
