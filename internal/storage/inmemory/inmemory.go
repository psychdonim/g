package inmemory

import (
	"slices"

	"gitlab.com/psychdonim/G/pkg/interfaces"
)

type InMemory struct {
	componentsRoots []*interfaces.Node
	nodes           []*interfaces.Node
}

func (storage *InMemory) Create(node *interfaces.Node) error {
	storage.componentsRoots = append(storage.componentsRoots, node)
	storage.nodes = append(storage.nodes, node)
	return nil
}

func (storage *InMemory) Connect(fromId, toId int, note *interfaces.Note) error {
	interNode := new(interfaces.Node)
	interNode.Id = len(storage.componentsRoots)
	interNode.Notes[note.Label] = note
	interNode.In = []*interfaces.Node{storage.nodes[fromId]}
	interNode.Out = []*interfaces.Node{storage.nodes[toId]}
	storage.nodes = append(storage.nodes, interNode)

	storage.nodes[fromId].Out = append(storage.nodes[fromId].Out, interNode)
	storage.nodes[toId].In = append(storage.nodes[toId].In, interNode)

	storage.componentsRoots = slices.DeleteFunc(storage.componentsRoots, func(node *interfaces.Node) bool { return node.Id == toId })
	return nil
}

func (storage *InMemory) Read(id int) (*interfaces.Node, error) {
	return storage.nodes[id], nil
}

func (storage *InMemory) Update(node *interfaces.Node) error {
	storage.nodes[node.Id] = node
	return nil
}

func (storage *InMemory) Delete(id int) error {
	nodeToDelete := storage.nodes[id]

	for _, outInterNode := range nodeToDelete.Out {
		out := outInterNode.Out[0]
		out.In = slices.DeleteFunc(out.In, func(node *interfaces.Node) bool { return node.Id == outInterNode.Id })
		if len(out.In) == 0 {
			storage.componentsRoots = append(storage.componentsRoots, out)
		}
	}

	for _, inInterNode := range nodeToDelete.In {
		in := inInterNode.In[0]
		in.Out = slices.DeleteFunc(in.Out, func(node *interfaces.Node) bool { return node.Id == inInterNode.Id })
	}

	return nil
}
