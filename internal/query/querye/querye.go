package querye

import (
	"errors"
	"strings"

	"gitlab.com/psychdonim/G/internal/query/querye/executable"
	"gitlab.com/psychdonim/G/pkg/interfaces"
)

type QueryE struct {
	lastResult string
	storage    interfaces.Storage
}

func (q *QueryE) Hook(s interfaces.Storage) {
	q.storage = s
}

func (q *QueryE) Execute(query string) error {
	cmd, body, err := splitTokens(strings.ToLower(query))
	if err != nil {
		return err
	}

	exec, err := executable.MakeExecutable(cmd, body)
	if err != nil {
		return err
	}

	q.lastResult, err = exec.Execute(q.storage)
	return err
}

func splitTokens(query string) (cmd string, body string, err error) {
	cmd, body, ok := strings.Cut(query, " ")

	if !ok {
		err = errors.New("query doesn't match \"<cmd> <body>\" pattern (i.e. there is no space between cmd and body)")
	}

	return
}

func (q *QueryE) LastResult() string {
	return q.lastResult
}
