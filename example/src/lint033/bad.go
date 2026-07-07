package lint033

import (
	"errors" // want `LINT-033: use "github\.com/daiteo/relint/example/src/lint033/pkgerrors" instead of the standard errors package`

	"github.com/daiteo/relint/example/src/lint033/external"
	pkgerrors "github.com/daiteo/relint/example/src/lint033/pkgerrors"
)

func StandardError() error {
	return errors.New("bad") // want `LINT-033: raw external error must be wrapped with "github\.com/daiteo/relint/example/src/lint033/pkgerrors" before returning`
}

func DirectExternalCall() error {
	return external.Fail() // want `LINT-033: raw external error must be wrapped with "github\.com/daiteo/relint/example/src/lint033/pkgerrors" before returning`
}

func AssignedExternalCall() error {
	err := external.Fail()
	return err // want `LINT-033: raw external error must be wrapped with "github\.com/daiteo/relint/example/src/lint033/pkgerrors" before returning`
}

func TupleExternalCall() error {
	_, err := external.Load()
	return err // want `LINT-033: raw external error must be wrapped with "github\.com/daiteo/relint/example/src/lint033/pkgerrors" before returning`
}

func AllowedWrapped() error {
	err := external.Fail()
	return pkgerrors.Wrap(err)
}
