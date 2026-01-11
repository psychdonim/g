package executable

import "gitlab.com/psychdonim/G/pkg/interfaces"

type Executor interface {
	Execute(s interfaces.Storage) (string, error)
}
