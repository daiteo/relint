package lint033internal

import "daiteo.io/smarthub/server/types"

func Sentinel() error {
	return types.ErrSmarthubUserNotFound
}
