package search


import "container/heap"

type Frontier interface {
	Add(node * Node)
	Remove() *Node
	IsEmpty() bool
}

type PriorityQueueFrontier struct {
	nodes	PriorityQueue
}

type PriorityQueue []*Node

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
    return pq[i].PathCost < pq[j].PathCost // Min-heap by cost
}

func (pq PriorityQueue) Swap(i, j int) {
    pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
    *pq = append(*pq, x.(*Node))
}

func (pq *PriorityQueue) Pop() any {
    old := *pq
    n := len(old)
    node := old[n-1]
    *pq = old[0 : n-1]
    return node
}

func NewPriorityQueueFrontier() *PriorityQueueFrontier {
    pq := make(PriorityQueue, 0)
    heap.Init(&pq)
    return &PriorityQueueFrontier{nodes: pq}
}


func (f *PriorityQueueFrontier) Add(node *Node) {
    heap.Push(&f.nodes, node)
}

func (f *PriorityQueueFrontier) Remove() *Node {
    if len(f.nodes) == 0 {
        return nil
    }
    return heap.Pop(&f.nodes).(*Node)
}

func (f *PriorityQueueFrontier) IsEmpty() bool {
    return len(f.nodes) == 0
}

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
