package executable

import (
	"errors"
	"fmt"
	"strings"

	"gitlab.com/psychdonim/G/pkg/interfaces"
)

func MakeExecutable(command, body string) (exe Executor, err error) {
	switch command {
	case "create":
		exe, err = parseCreate(body)
	case "connect":
		exe = p.parseConnect(body)
	case "find":
		exe = p.parseFind(body)
	default:
		err = errors.New(fmt.Sprintf("unknown command %s", command))
	}

	return
}

func parseCreate(body string) (*Create, error) {
	settings, found := strings.CutPrefix(body, "node")
	if !found {
		return nil, errors.New("query doesn't match \"create node[(props):label, ...]\" pattern")
	}

	notesList, ok := cutAround(settings, "[", "]")
	if !ok {
		return nil, errors.New("query doesn't match \"create node[(props):label; ...]\" pattern")
	}

	notesTokens := strings.Split(notesList, ";")
	notes := make([]*interfaces.Note, len(notesTokens))

	for _, noteToken := range notesTokens {
		note := new(interfaces.Note)

		properties, label, ok := strings.Cut(noteToken, ":")

		if !ok {
			// only label or props without label
		}

		note.Label = label
		note.Items = make(map[string]any)
		pairsList, ok := cutAround(properties, "(", ")")
		if !ok {
			// mismatched
		}

		pairs := strings.Split(pairsList, ",")
		for _, pair := range pairs {
			key, value, ok := strings.Cut(pair, "=")
			note.Items[key] = value
		}
	}

	return &Create{notes}, nil
}

func cutAround(str string, prefix, postfix string) (string, bool) {
	prefixless, prefixFound := strings.CutPrefix(str, prefix)
	cut, postfixFound := strings.CutSuffix(prefixless, postfix)

	return cut, prefixFound && postfixFound
}
