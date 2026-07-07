package pkgerrors

func New(message string) error {
	return wrappedError{message: message}
}

func Wrap(err error) error {
	return err
}

type wrappedError struct {
	message string
}

func (e wrappedError) Error() string {
	return e.message
}
