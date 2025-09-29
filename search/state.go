package search

type State interface {
	Key() string
	Stringify() string
}
