package types

import "daiteo.io/core/errors"

var ErrSmarthubUserNotFound = errors.Sentinel("SMARTHUB_USER_NOT_FOUND", "No smarthub user is associated with this account")
