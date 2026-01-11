package executable

import (
	"gitlab.com/psychdonim/G/internal/errors"
	"gitlab.com/psychdonim/G/pkg/interfaces"
)

type Find struct{}

func (find *Find) Execute(s interfaces.Storage) error {
	return errors.ErrNotImplemented{}
}
