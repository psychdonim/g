package executable

import (
	"gitlab.com/psychdonim/G/pkg/interfaces"
)

type Create struct {
	notes []*interfaces.Note
}

func (c *Create) Execute(s interfaces.Storage) (string, error) {
	node := &interfaces.Node{
		Id:    0,
		In:    make([]*interfaces.Node, 0),
		Out:   make([]*interfaces.Node, 0),
		Notes: make(map[string]*interfaces.Note),
	}

	for _, note := range c.notes {
		node.Notes[note.Label] = note
	}

	err := s.Create(node)
	return "CREATED", err
}
