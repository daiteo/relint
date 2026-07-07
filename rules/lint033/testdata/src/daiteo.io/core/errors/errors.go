package errors

func Sentinel(code, message string) error {
	return sentinel{code: code, message: message}
}

type sentinel struct {
	code    string
	message string
}

func (e sentinel) Error() string {
	return e.message
}
