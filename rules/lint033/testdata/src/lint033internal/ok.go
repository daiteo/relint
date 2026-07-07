package lint033internal

import (
	"daiteo.io/smarthub/server/types"
	"go.temporal.io/sdk/temporal"
)

func Sentinel() error {
	return types.ErrSmarthubUserNotFound
}

func TemporalSentinel() error {
	return temporal.ErrActivityResultPending
}
