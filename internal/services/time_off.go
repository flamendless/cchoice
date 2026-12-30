package services

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"cchoice/cmd/web/models"
	"cchoice/internal/constants"
	"cchoice/internal/database/queries"
	"cchoice/internal/encode"
	"cchoice/internal/enums"
	"cchoice/internal/errs"
	"cchoice/internal/logs"
	"cchoice/internal/utils"

	"go.uber.org/zap"
)

func sumHoursFromSQLCValue(v any) (float64, error) {
	switch n := v.(type) {
	case float64:
		return n, nil
	case int64:
		return float64(n), nil
	case int:
		return float64(n), nil
	default:
		return 0, fmt.Errorf("unexpected sum type %T", v)
	}
}

func (s *AttendanceService) leaveCreditTotals(
	ctx context.Context,
	q *queries.Queries,
	dbStaffID int64,
) (granted, used, remaining float64, err error) {
	grantedRaw, err := q.SumActiveStaffLeaveCreditHours(ctx, dbStaffID)
	if err != nil {
		return 0, 0, 0, err
	}
	usedRaw, err := q.SumReservedStaffTimeOffHours(ctx, dbStaffID)
	if err != nil {
		return 0, 0, 0, err
	}
	granted, err = sumHoursFromSQLCValue(grantedRaw)
	if err != nil {
		return 0, 0, 0, err
	}
	used, err = sumHoursFromSQLCValue(usedRaw)
	if err != nil {
		return 0, 0, 0, err
	}
	remaining = granted - used
	return granted, used, remaining, nil
}

func (s *AttendanceService) LeaveCreditSummary(ctx context.Context, staffID string) (models.LeaveCreditSummary, error) {
	dbStaffID := s.encoder.Decode(staffID)
	granted, used, remaining, err := s.leaveCreditTotals(ctx, s.dbRO.GetQueries(), dbStaffID)
	if err != nil {
		return models.LeaveCreditSummary{}, err
	}
	displayRemaining := remaining
	if displayRemaining < 0 {
		displayRemaining = 0
	}
	summary := models.LeaveCreditSummary{
		Granted:   granted,
		Used:      used,
		Remaining: displayRemaining,
	}
	validUntil, err := s.dbRO.GetQueries().NearestActiveStaffLeaveCreditValidUntil(ctx, dbStaffID)
	if err != nil {
		if err != sql.ErrNoRows {
			return models.LeaveCreditSummary{}, err
		}
	} else if validUntil != "" {
		summary.ValidUntilDisplay = utils.FormatLeaveCreditValidityDateDisplay(validUntil)
	}
	return summary, nil
}

func (s *AttendanceService) LeaveCreditBalance(ctx context.Context, staffID string) (float64, error) {
	summary, err := s.LeaveCreditSummary(ctx, staffID)
	if err != nil {
		return 0, err
	}
	return summary.Remaining, nil
}

func (s *AttendanceService) TimeOffRejectContext(
	ctx context.Context,
	timeOffID string,
) (requestHours float64, staffSummary models.LeaveCreditSummary, err error) {
	timeOff, err := s.dbRO.GetQueries().GetStaffTimeOffByID(ctx, s.encoder.Decode(timeOffID))
	if err != nil {
		return 0, models.LeaveCreditSummary{}, err
	}
	summary, err := s.LeaveCreditSummary(ctx, s.encoder.Encode(timeOff.StaffID))
	if err != nil {
		return 0, models.LeaveCreditSummary{}, err
	}
	return timeOff.Hours, summary, nil
}

func (s *AttendanceService) GrantLeaveCredits(
	ctx context.Context,
	staffID string,
	grantedByStaffID string,
	hours float64,
	note string,
	validFrom, validUntil time.Time,
) error {
	if hours <= 0 {
		return errs.ErrInvalidLeaveHours
	}
	if hours > constants.LeaveGrantHoursMax {
		return errs.ErrLeaveGrantHoursExceedsMax
	}
	if validUntil.Before(validFrom) {
		return errs.ErrInvalidLeaveCreditValidity
	}
	result := "success"
	defer func() {
		if err := s.staffLog.CreateLog(
			ctx,
			grantedByStaffID,
			constants.ActionGrant,
			constants.ModuleTimeOff,
			result,
			nil,
		); err != nil {
			logs.Log().Warn("create log", zap.Error(err))
		}
	}()

	var noteVal sql.NullString
	if note != "" {
		noteVal = sql.NullString{String: note, Valid: true}
	}
	_, err := s.dbRW.GetQueries().CreateStaffLeaveCreditGrant(ctx, queries.CreateStaffLeaveCreditGrantParams{
		StaffID:    s.encoder.Decode(staffID),
		Hours:      hours,
		Note:       noteVal,
		GrantedBy:  s.encoder.Decode(grantedByStaffID),
		ValidFrom:  utils.FormatDateTimeUTCStorage(validFrom),
		ValidUntil: utils.FormatDateTimeUTCStorage(validUntil),
	})
	if err != nil {
		result = err.Error()
	}
	return err
}

func mapStaffTimeOffStatus(approved sql.NullBool, status string) enums.TimeOffStatus {
	parsed := enums.ParseTimeOffStatusToEnum(status)
	if parsed != enums.TIME_OFF_STATUS_UNDEFINED {
		return parsed
	}
	if approved.Valid && approved.Bool {
		return enums.TIME_OFF_STATUS_APPROVED
	}
	return enums.TIME_OFF_STATUS_PENDING
}

func buildStaffTimeOffModel(
	encoder encode.IEncode,
	id int64,
	staffDBID int64,
	fullName string,
	typeStr string,
	startDate time.Time,
	endDate time.Time,
	hours float64,
	description string,
	status string,
	approved sql.NullBool,
	rejectReason sql.NullString,
	approverFirst sql.NullString,
	approverMiddle sql.NullString,
	approverLast sql.NullString,
	approvedAt sql.NullTime,
	rejectorFirst sql.NullString,
	rejectorMiddle sql.NullString,
	rejectorLast sql.NullString,
	rejectedAt sql.NullTime,
	createdAt string,
) models.StaffTimeOff {
	st := mapStaffTimeOffStatus(approved, status)
	reviewedBy, reviewedAtStr := timeOffReviewedByAt(
		st,
		approverFirst, approverMiddle, approverLast, approvedAt,
		rejectorFirst, rejectorMiddle, rejectorLast, rejectedAt,
	)
	rejectReasonStr := "-"
	if rejectReason.Valid && rejectReason.String != "" {
		rejectReasonStr = rejectReason.String
	}
	staffIDEncoded := ""
	if staffDBID != 0 {
		staffIDEncoded = encoder.Encode(staffDBID)
	}
	return models.StaffTimeOff{
		ID:           encoder.Encode(id),
		StaffID:      staffIDEncoded,
		FullName:     fullName,
		Type:         enums.ParseTimeOffToEnum(typeStr),
		CreatedAt:    utils.ConvertToPH(createdAt),
		StartDate:    startDate.Format(constants.DateLayoutISO),
		EndDate:      endDate.Format(constants.DateLayoutISO),
		Hours:        hours,
		Description:  description,
		Status:       st,
		RejectReason: rejectReasonStr,
		Approved:     st == enums.TIME_OFF_STATUS_APPROVED,
		ApprovedBy:   reviewedBy,
		ApprovedAt:   reviewedAtStr,
	}
}

func timeOffReviewedByAt(
	st enums.TimeOffStatus,
	approverFirst, approverMiddle, approverLast sql.NullString,
	approvedAt sql.NullTime,
	rejectorFirst, rejectorMiddle, rejectorLast sql.NullString,
	rejectedAt sql.NullTime,
) (string, string) {
	switch st {
	case enums.TIME_OFF_STATUS_APPROVED:
		if approverFirst.Valid {
			return utils.BuildFullName(approverFirst.String, approverMiddle.String, approverLast.String), formatNullTimePH(approvedAt)
		}
	case enums.TIME_OFF_STATUS_REJECTED:
		if rejectorFirst.Valid {
			return utils.BuildFullName(rejectorFirst.String, rejectorMiddle.String, rejectorLast.String), formatNullTimePH(rejectedAt)
		}
	}
	return "-", "-"
}

func formatNullTimePH(t sql.NullTime) string {
	if !t.Valid {
		return "-"
	}
	return utils.FormatTimePH(t.Time)
}