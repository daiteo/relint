package external

import "errors"

func Fail() error {
	return errors.New("bad")
}
