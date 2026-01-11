package executable

import "gitlab.com/psychdonim/G/pkg/interfaces"

type Connect struct {
	from, to   int
	edgeType   string
	properties map[string]any
}

func NewConnect(from, to int, edgeType string, properties map[string]any) *Connect {
	return &Connect{
		from,
		to,
		edgeType,
		properties,
	}
}

func (connect *Connect) Execute(s interfaces.Storage) error {
	note := &interfaces.Note{
		Label: connect.edgeType,
		Items: connect.properties,
	}

	err := s.Connect(connect.from, connect.to, note)
	return err
}
