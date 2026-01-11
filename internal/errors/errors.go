package errors

type ErrNotImplemented struct{}

func (err ErrNotImplemented) Error() string {
	return "not implemented yet"
}
