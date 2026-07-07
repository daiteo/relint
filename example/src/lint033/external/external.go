package external

import "errors"

func Fail() error {
	return errors.New("bad")
}

func Load() (string, error) {
	return "", errors.New("bad")
}
