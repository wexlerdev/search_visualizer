package search

type Frontier interface {
	Add(node * Node)
	Remove() *Node
	IsEmpty() bool
}


