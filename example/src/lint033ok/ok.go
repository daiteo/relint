package lint033ok

import (
	pkgerrors "github.com/daiteo/relint/example/src/lint033/pkgerrors"
	"github.com/daiteo/relint/example/src/lint033ok/external"
)

func AllowedNew() error {
	return pkgerrors.New("ok")
}

func AllowedWrap() error {
	err := external.Fail()
	return pkgerrors.Wrap(err)
}

func NilError() error {
	return nil
}
