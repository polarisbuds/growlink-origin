package main

import (
	"errors"
)

type Node struct {
	Name     string
	No       int
	Parent   *Node
	Children []Node
}

func (n *Node) Push(c Node) {
	c.No = len(n.Children) + 1
	n.Children = append(n.Children, c)
}

func (n *Node) Pop() (Node, error) {
	lastIdx := len(n.Children)
	if lastIdx <= 0 {
		return Node{}, errors.New("pop is only grator than 1")
	}

	c := n.Children[lastIdx-1]
	n.Children = n.Children[:lastIdx-1]
	return c, nil
}

func (n *Node) Next() (Node, error) {
	next := n.No + 1
	if len(n.Parent.Children) >= next {
		return Node{}, errors.New("Not found next node.")
	}
	return n.Parent.Children[next], nil
}

func (n *Node) Prev() (Node, error) {
	prev := n.No - 1
	if prev < 0 {
		return Node{}, errors.New("Not found prev node.")
	}
	return n.Parent.Children[prev], nil
}

func main() {
}
