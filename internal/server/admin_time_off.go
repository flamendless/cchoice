package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	compadmin "cchoice/cmd/web/components/admin"
	"cchoice/cmd/web/models"
	"cchoice/internal/constants"
	"cchoice/internal/errs"
	"cchoice/internal/httputil"
	"cchoice/internal/logs"
	"cchoice/internal/server/forms"
	"cchoice/internal/utils"

	"go.uber.org/zap"
)

const adminTimeOffManagePage = "/admin/time-off"

func grantDefaultValidityDates() (fromDate, untilDate string) {
	nowPH := utils.NowPH()
	until := time.Date(nowPH.Year(), 12, 31, 0, 0, 0, 0, nowPH.Location())
	return nowPH.Format(constants.DateLayoutISO), until.Format(constants.DateLayoutISO)
}

func grantFormStateFromForm(f forms.AdminStaffLeaveCreditGrantForm) models.TimeOffGrantFormState {
	return models.TimeOffGrantFormState{
		StaffID:        f.StaffID,
		Hours:          f.Hours,
		Note:           f.Note,
		ValidFromDate:  f.ValidFromDate,
		ValidUntilDate: f.ValidUntilDate,
	}
}

func humanizeGrantFormError(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, errs.ErrInvalidParams):
		return "Please select a valid staff member."
	case errors.Is(err, errs.ErrInvalidLeaveHours):
		return "Grant hours must be greater than zero."
	case errors.Is(err, errs.ErrLeaveGrantHoursExceedsMax):
		return errs.ErrLeaveGrantHoursExceedsMax.Error()
	case errors.Is(err, errs.ErrInvalidLeaveCreditValidity):
		return errs.ErrInvalidLeaveCreditValidity.Error()
	case errors.Is(err, errs.ErrTimeParse):
		return "Valid from and valid until dates must be valid."
	}
	msg := err.Error()
	if strings.Contains(msg, "staff_id") {
		return "Staff is required."
	}
	if strings.Contains(msg, "hours") {
		return "Grant hours are required."
	}
	if strings.Contains(msg, "valid-from") || strings.Contains(msg, "valid-until") {
		return "Validity start and end are required."
	}
	return msg
}

func (s *Server) renderTimeOffGrantForm(
	w http.ResponseWriter,
	r *http.Request,
	staffList []models.Staff,
	state models.TimeOffGrantFormState,
) {
	ctx := r.Context()
	if err := compadmin.TimeOffGrantForm(staffList, state).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error("[Admin Time Off Grant Form Render]", zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminTimeOffManagePageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Time Off Manage Page Handler]"
	ctx := r.Context()

	staffList, err := s.services.staff.ListActiveStaffForSelect(ctx)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	fromDate, untilDate := grantDefaultValidityDates()
	if err := compadmin.AdminTimeOffManagePage(staffList, fromDate, untilDate).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminTimeOffStaffBalanceHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	staffID := r.URL.Query().Get("staff_id")
	if staffID == "" {
		if err := compadmin.StaffLeaveBalancePartial(models.LeaveCreditSummary{}).Render(ctx, w); err != nil {
			http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		}
		return
	}
	encodedID, err := httputil.RequireEncodedID(s.encoder, staffID)
	if err != nil {
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	summary, err := s.services.attendance.LeaveCreditSummary(ctx, encodedID)
	if err != nil {
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	if err := compadmin.StaffLeaveBalancePartial(summary).Render(ctx, w); err != nil {
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminTimeOffManageTableHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Time Off Manage Table Handler]"
	ctx := r.Context()

	timeOffs, err := s.services.staff.GetAllTimeOffs(ctx)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}

	if err := compadmin.AdminTimeOffManageTable(timeOffs).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
	}
}

func parseLeaveCreditValidityForm(f forms.AdminStaffLeaveCreditGrantForm) (time.Time, time.Time, error) {
	validFrom, err := utils.ParseLeaveGrantValidFromDatePH(f.ValidFromDate)
	if err != nil {
		return time.Time{}, time.Time{}, errs.ErrTimeParse
	}
	validUntil, err := utils.ParseLeaveGrantValidUntilDatePH(f.ValidUntilDate)
	if err != nil {
		return time.Time{}, time.Time{}, errs.ErrTimeParse
	}
	return validFrom, validUntil, nil
}

func (s *Server) adminTimeOffGrantCreditsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Time Off Grant Credits Handler]"
	ctx := r.Context()
	currentStaffID := s.sessionManager.GetString(ctx, SessionStaffID)

	staffList, err := s.services.staff.ListActiveStaffForSelect(ctx)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}

	var f forms.AdminStaffLeaveCreditGrantForm
	if err := httputil.BindPostForm(r, &f); err != nil {
		state := grantFormStateFromForm(f)
		state.FormError = humanizeGrantFormError(err)
		w.WriteHeader(http.StatusUnprocessableEntity)
		s.renderTimeOffGrantForm(w, r, staffList, state)
		return
	}
	state := grantFormStateFromForm(f)

	hours, err := strconv.ParseFloat(f.Hours, 64)
	if err != nil || hours <= 0 {
		state.FormError = humanizeGrantFormError(errs.ErrInvalidLeaveHours)
		w.WriteHeader(http.StatusUnprocessableEntity)
		s.renderTimeOffGrantForm(w, r, staffList, state)
		return
	}
	if hours > constants.LeaveGrantHoursMax {
		state.FormError = humanizeGrantFormError(errs.ErrLeaveGrantHoursExceedsMax)
		w.WriteHeader(http.StatusUnprocessableEntity)
		s.renderTimeOffGrantForm(w, r, staffList, state)
		return
	}
	staffID, err := httputil.RequireEncodedID(s.encoder, f.StaffID)
	if err != nil {
		state.FormError = humanizeGrantFormError(errs.ErrInvalidParams)
		w.WriteHeader(http.StatusUnprocessableEntity)
		s.renderTimeOffGrantForm(w, r, staffList, state)
		return
	}
	validFrom, validUntil, err := parseLeaveCreditValidityForm(f)
	if err != nil {
		state.FormError = humanizeGrantFormError(err)
		w.WriteHeader(http.StatusUnprocessableEntity)
		s.renderTimeOffGrantForm(w, r, staffList, state)
		return
	}
	if err := s.services.attendance.GrantLeaveCredits(
		ctx, staffID, currentStaffID, hours, f.Note, validFrom, validUntil,
	); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		state.FormError = humanizeGrantFormError(err)
		w.WriteHeader(http.StatusUnprocessableEntity)
		s.renderTimeOffGrantForm(w, r, staffList, state)
		return
	}
	setLeaveBalanceChangedTrigger(w)
	redirectHX(w, r, utils.URLWithSuccess(adminTimeOffManagePage, "Leave credits granted"))
}

func (s *Server) adminTimeOffApproveHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Time Off Approve Handler]"
	ctx := r.Context()
	currentStaffID := s.sessionManager.GetString(ctx, SessionStaffID)

	var p forms.AdminSuperuserTimeOffPath
	if err := httputil.BindPath(r, &p); err != nil {
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	timeOffID, err := httputil.RequireEncodedID(s.encoder, p.ID)
	if err != nil {
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	if err := s.services.attendance.ApproveTimeOff(ctx, timeOffID, currentStaffID); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("time_off_id", timeOffID), zap.Error(err))
		redirectHX(w, r, utils.URLWithError(adminTimeOffManagePage, err.Error()))
		return
	}
	setLeaveBalanceChangedTrigger(w)
	redirectHX(w, r, utils.URLWithSuccess(adminTimeOffManagePage, "Leave request approved"))
}

func (s *Server) adminTimeOffRejectModalHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Time Off Reject Modal Handler]"
	ctx := r.Context()
	var p forms.AdminSuperuserTimeOffPath
	if err := httputil.BindPath(r, &p); err != nil {
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	timeOffID, err := httputil.RequireEncodedID(s.encoder, p.ID)
	if err != nil {
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	requestHours, staffSummary, err := s.services.attendance.TimeOffRejectContext(ctx, timeOffID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	if err := compadmin.TimeOffRejectModal(timeOffID, requestHours, staffSummary).Render(ctx, w); err != nil {
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminTimeOffRejectHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Time Off Reject Handler]"
	ctx := r.Context()
	currentStaffID := s.sessionManager.GetString(ctx, SessionStaffID)

	var p forms.AdminSuperuserTimeOffPath
	if err := httputil.BindPath(r, &p); err != nil {
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	timeOffID, err := httputil.RequireEncodedID(s.encoder, p.ID)
	if err != nil {
		redirectHX(w, r, utils.URLWithError(adminTimeOffManagePage, errs.ErrInvalidParams.Error()))
		return
	}

	var f forms.AdminTimeOffRejectForm
	if err := httputil.BindPostForm(r, &f); err != nil {
		redirectHX(w, r, utils.URLWithError(adminTimeOffManagePage, httputil.ErrorMessage(err)))
		return
	}
	if err := s.services.attendance.RejectTimeOff(ctx, timeOffID, currentStaffID, f.RejectReason); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("time_off_id", timeOffID), zap.Error(err))
		redirectHX(w, r, utils.URLWithError(adminTimeOffManagePage, err.Error()))
		return
	}
	setLeaveBalanceChangedTrigger(w)
	redirectHX(w, r, utils.URLWithSuccess(adminTimeOffManagePage, "Leave request rejected"))
}

func (s *Server) adminTimeOffCancelApprovalHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Time Off Cancel Approval Handler]"
	ctx := r.Context()
	currentStaffID := s.sessionManager.GetString(ctx, SessionStaffID)

	var p forms.AdminSuperuserTimeOffPath
	if err := httputil.BindPath(r, &p); err != nil {
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	timeOffID, err := httputil.RequireEncodedID(s.encoder, p.ID)
	if err != nil {
		http.Error(w, errs.ErrInvalidParams.Error(), http.StatusBadRequest)
		return
	}
	if err := s.services.attendance.CancelTimeOff(ctx, timeOffID, currentStaffID); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("time_off_id", timeOffID), zap.Error(err))
		redirectHX(w, r, utils.URLWithError(adminTimeOffManagePage, err.Error()))
		return
	}
	setLeaveBalanceChangedTrigger(w)
	redirectHX(w, r, utils.URLWithSuccess(adminTimeOffManagePage, "Leave approval reverted to pending"))
}

// Legacy superuser routes delegate to the shared manage handlers.
func (s *Server) adminSuperuserTimeOffPageHandler(w http.ResponseWriter, r *http.Request) {
	s.adminTimeOffManagePageHandler(w, r)
}

func (s *Server) adminSuperuserTimeOffTableHandler(w http.ResponseWriter, r *http.Request) {
	s.adminTimeOffManageTableHandler(w, r)
}

func (s *Server) adminSuperuserTimeOffApproveHandler(w http.ResponseWriter, r *http.Request) {
	s.adminTimeOffApproveHandler(w, r)
}

func (s *Server) adminSuperuserTimeOffRejectModalHandler(w http.ResponseWriter, r *http.Request) {
	s.adminTimeOffRejectModalHandler(w, r)
}

func (s *Server) adminSuperuserTimeOffRejectHandler(w http.ResponseWriter, r *http.Request) {
	s.adminTimeOffRejectHandler(w, r)
}

func (s *Server) adminSuperuserTimeOffCancelHandler(w http.ResponseWriter, r *http.Request) {
	s.adminTimeOffCancelApprovalHandler(w, r)
}