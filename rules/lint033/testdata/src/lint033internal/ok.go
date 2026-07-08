package lint033internal

import (
	"daiteo.io/smarthub/server/types"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func Sentinel() error {
	return types.ErrSmarthubUserNotFound
}

func TemporalSentinel() error {
	return temporal.ErrActivityResultPending
}

func TemporalWorkflowError(ctx workflow.Context) error {
	return workflow.ExecuteActivity(ctx, "activity").Get(ctx, nil)
}
