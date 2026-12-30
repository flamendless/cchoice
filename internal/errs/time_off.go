package errs

import "errors"

var (
	ErrInsufficientLeaveCredits    = errors.New("insufficient leave credit hours")
	ErrInvalidLeaveHours           = errors.New("leave hours must be greater than zero")
	ErrInvalidLeaveCreditValidity  = errors.New("leave credit validity end must be after start")
	ErrLeaveGrantHoursExceedsMax   = errors.New("grant hours cannot exceed 999")
	ErrTimeOffNotPending        = errors.New("time off request is not pending")
	ErrTimeOffRejectReason      = errors.New("rejection reason is required")
)
