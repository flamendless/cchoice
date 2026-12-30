package server

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	compadmin "cchoice/cmd/web/components/admin"
	"cchoice/cmd/web/models"
	"cchoice/internal/constants"
	"cchoice/internal/enums"
	"cchoice/internal/errs"
	"cchoice/internal/httputil"
	"cchoice/internal/logs"
	"cchoice/internal/server/forms"
	"cchoice/internal/services"
	"cchoice/internal/types"
	"cchoice/internal/utils"

	"github.com/goccy/go-json"
	"go.uber.org/zap"
)

func (s *Server) adminStaffHomeHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Home Handler]"
	ctx := r.Context()

	staffIDStr := s.sessionManager.GetString(ctx, SessionStaffID)
	staff, err := s.services.staff.GetCurrentStaff(ctx, staffIDStr)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Int64("staff_id", staff.ID), zap.Error(err))
		redirectHXLogin(w, r)
		return
	}

	roles, err := s.services.role.GetByStaffID(ctx, staffIDStr)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Int64("staff_id", staff.ID), zap.Error(err))
	}

	currentUserFullName := utils.BuildFullName(staff.FirstName, staff.MiddleName.String, staff.LastName)

	pendingMemos, err := s.services.memo.GetPendingForStaff(ctx, staffIDStr)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Int64("staff_id", staff.ID), zap.Error(err))
	}

	memoCards := make([]models.StaffMemoCard, 0, len(pendingMemos))
	for _, m := range pendingMemos {
		memoCards = append(memoCards, models.StaffMemoCard{
			ID:      m.ID,
			Title:   m.Title,
			Message: m.Message,
			FileURL: m.FileURL,
		})
	}

	if err := compadmin.AdminStaffHomePage(currentUserFullName, roles, memoCards).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminStaffProfileHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Profile Handler]"
	ctx := r.Context()

	staff, err := s.services.staff.GetCurrentStaff(ctx, s.sessionManager.GetString(ctx, SessionStaffID))
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", staff.ID))
		redirectHXLogin(w, r)
		return
	}

	profile := s.services.staff.BuildProfile(staff)

	if err := compadmin.AdminProfilePage(profile).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminStaffProfileHeaderHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Profile Header Handler]"
	ctx := r.Context()

	staff, err := s.services.staff.GetCurrentStaff(ctx, s.sessionManager.GetString(ctx, SessionStaffID))
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", staff.ID))
		redirectHXLogin(w, r)
		return
	}

	profile := s.services.staff.BuildProfile(staff)

	if err := compadmin.AdminProfileHeader(profile).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Change Password Handler]"
	const page = "/admin/profile"
	ctx := r.Context()

	var f forms.AdminStaffChangePasswordForm
	if err := httputil.BindPostForm(r, &f); err != nil {
		redirectHX(w, r, utils.URLWithError(page, httputil.ErrorMessage(err)))
		return
	}
	if f.NewPassword != f.ConfirmPassword {
		redirectHX(w, r, utils.URLWithError(page, errs.ErrPasswordsDoNotMatch.Error()))
		return
	}

	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	if err := s.services.staff.UpdatePassword(ctx, staffID, f.NewPassword); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("staff_id", staffID))
		redirectHX(w, r, utils.URLWithError(page, errs.ErrStaffPasswordUpdateFailed.Error()))
		return
	}

	redirectHX(w, r, utils.URLWithSuccess(page, "Password updated successfully"))
}

func (s *Server) adminProfileEditFormHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Profile Edit Form Handler]"
	ctx := r.Context()

	staff, err := s.services.staff.GetCurrentStaff(ctx, s.sessionManager.GetString(ctx, SessionStaffID))
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", staff.ID))
		redirectHXLogin(w, r)
		return
	}

	profile := s.services.staff.BuildProfile(staff)

	if err := compadmin.AdminProfileEditForm(profile).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.Int64("staff_id", staff.ID),
			zap.Error(err),
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminProfileUpdateHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Profile Update Handler]"
	const page = "/admin/profile"
	ctx := r.Context()

	var f forms.AdminStaffProfileUpdateForm
	if err := httputil.BindPostForm(r, &f); err != nil {
		redirectHX(w, r, utils.URLWithError(page, httputil.ErrorMessage(err)))
		return
	}
	if !constants.ReMobileNumber.MatchString(f.MobileNo) {
		redirectHX(w, r, utils.URLWithError(page, errs.ErrValidationInvalidMobileNumber.Error()))
		return
	}

	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	if err := s.services.staff.UpdateProfile(ctx, services.UpdateProfileParams{
		ID:         staffID,
		FirstName:  f.FirstName,
		MiddleName: f.MiddleName,
		LastName:   f.LastName,
		MobileNo:   f.MobileNo,
		Birthdate:  f.Birthdate,
		DateHired:  f.DateHired,
	}); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.String("staff_id", staffID))
		redirectHX(w, r, utils.URLWithError(page, errs.ErrStaffUpdateFailed.Error()))
		return
	}

	redirectHX(w, r, utils.URLWithSuccess(page, "Profile updated successfully"))
}

func (s *Server) adminStaffListHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff List Handler]"
	ctx := r.Context()

	staff, err := s.services.staff.GetCurrentStaff(ctx, s.sessionManager.GetString(ctx, SessionStaffID))
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", staff.ID))
		redirectHXLogin(w, r)
		return
	}

	var list []models.Staff
	switch enums.ParseStaffUserTypeToEnum(staff.UserType) {
	case enums.STAFF_USER_TYPE_STAFF:
		list = append(list, models.Staff{
			ID:       s.encoder.Encode(staff.ID),
			FullName: utils.BuildFullName(staff.FirstName, staff.MiddleName.String, staff.LastName),
			Email:    staff.Email,
			Position: staff.Position,
			UserType: enums.ParseStaffUserTypeToEnum(staff.UserType),
		})
	case enums.STAFF_USER_TYPE_SUPERUSER:
		list, err = s.services.staff.GetAll(ctx, 100)
		if err != nil {
			logs.Log().Error(logtag, zap.Int64("staff id", staff.ID), zap.Error(err))
		}
	}
	if err := compadmin.StaffOptions(list).Render(ctx, w); err != nil {
		logs.Log().Error(logtag, zap.Int64("staff id", staff.ID), zap.Error(err))
	}
}

func (s *Server) adminStaffPageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Page Handler]"
	const page = "/admin/staff"
	ctx := r.Context()

	staff, err := s.services.staff.GetCurrentStaff(ctx, s.sessionManager.GetString(ctx, SessionStaffID))
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", staff.ID))
		redirectHXLogin(w, r)
		return
	}

	today := time.Now().Format(constants.DateLayoutISO)
	attendance, err := s.services.staff.GetAttendanceByDate(ctx, staff.ID, today)
	var hasTimeIn, hasTimeOut bool
	var hasLunchBreakIn, hasLunchBreakOut bool
	var myAttendance *models.Attendance
	var inShop, outShop *bool
	var locationDisplay string
	var distanceMeters float64
	if err != nil {
		if err != sql.ErrNoRows {
			logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
			redirectHX(w, r, utils.URLWithError(page, errs.ErrInternalServer.Error()))
			return
		}
	} else {
		hasTimeIn = attendance.TimeIn.Valid
		hasTimeOut = attendance.TimeOut.Valid
		hasLunchBreakIn = attendance.LunchBreakIn.Valid
		hasLunchBreakOut = attendance.LunchBreakOut.Valid

		rec := s.services.attendance.ComputeData(
			services.StaffRowBase(staff),
			services.StaffRow{
				ID:                       staff.ID,
				StaffID:                  staff.ID,
				ForDate:                  attendance.ForDate,
				TimeIn:                   attendance.TimeIn,
				TimeOut:                  attendance.TimeOut,
				InLocation:               attendance.InLocation,
				OutLocation:              attendance.OutLocation,
				InUseragentID:            attendance.InUseragentID,
				OutUseragentID:           attendance.OutUseragentID,
				LunchBreakIn:             attendance.LunchBreakIn,
				LunchBreakOut:            attendance.LunchBreakOut,
				LunchBreakInLocation:     attendance.LunchBreakInLocation,
				LunchBreakOutLocation:    attendance.LunchBreakOutLocation,
				LunchBreakInUseragentID:  attendance.LunchBreakInUseragentID,
				LunchBreakOutUseragentID: attendance.LunchBreakOutUseragentID,
				CreatedAt:                attendance.CreatedAt,
				UpdatedAt:                attendance.UpdatedAt,
			},
		)
		myAttendance = &rec
	}

	inShop, outShop = s.services.location.CheckShopRadius(
		ctx,
		s.sessionManager,
		attendance.InLocation,
		attendance.OutLocation,
	)

	scheduledTimeIn := staff.TimeInSchedule.String
	scheduledTimeOut := staff.TimeOutSchedule.String

	canTimeIn := !hasTimeIn
	canTimeOut := hasTimeIn && !hasTimeOut
	canLunchBreakIn := hasTimeIn && !hasLunchBreakIn
	canLunchBreakOut := !hasTimeOut && hasLunchBreakIn && !hasLunchBreakOut

	//INFO: (flam) - allow all for now
	// if staff.RequireInShop {
	// 	if inShop == nil || !*inShop {
	// 		canTimeIn = false
	// 		canTimeOut = false
	// 	}
	// }

	locationDisplay, distanceMeters = s.services.location.ComputeLocationDisplay(ctx, s.sessionManager)
	profile := s.services.staff.BuildProfile(staff)
	profile.ScheduledTimeIn = scheduledTimeIn
	profile.ScheduledTimeOut = scheduledTimeOut
	profile.SelectedDate = today
	profile.CurrentDate = time.Now().Format(constants.DateLayoutDisplay)
	profile.CurrentTime = time.Now().Format(constants.TimeLayoutDisplay)
	profile.HasTimeIn = hasTimeIn
	profile.HasTimeOut = hasTimeOut
	profile.CanTimeIn = canTimeIn
	profile.CanTimeOut = canTimeOut
	profile.CanLunchBreakIn = canLunchBreakIn
	profile.CanLunchBreakOut = canLunchBreakOut
	profile.MyAttendance = myAttendance
	profile.InShop = inShop
	profile.OutShop = outShop
	profile.LocationDisplay = locationDisplay
	profile.DistanceMeters = distanceMeters

	if err := compadmin.AdminStaffPage(profile).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminStaffAttendanceTableHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Attendance Table Handler]"
	ctx := r.Context()

	staff, err := s.services.staff.GetCurrentStaff(ctx, s.sessionManager.GetString(ctx, SessionStaffID))
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", staff.ID))
		redirectHXLogin(w, r)
		return
	}

	var q forms.AdminStaffAttendanceDateQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Warn(logtag, zap.Error(err))
	}
	date := utils.ParseAttendanceDate(q.Date)
	attendance, err := s.services.staff.GetAttendanceByDate(ctx, staff.ID, date)
	var record *models.Attendance
	if err == nil {
		rec := s.services.attendance.ComputeData(
			services.StaffRowBase(staff),
			services.StaffRow{
				ID:                       staff.ID,
				StaffID:                  staff.ID,
				ForDate:                  attendance.ForDate,
				TimeIn:                   attendance.TimeIn,
				TimeOut:                  attendance.TimeOut,
				InLocation:               attendance.InLocation,
				OutLocation:              attendance.OutLocation,
				InUseragentID:            attendance.InUseragentID,
				OutUseragentID:           attendance.OutUseragentID,
				LunchBreakIn:             attendance.LunchBreakIn,
				LunchBreakOut:            attendance.LunchBreakOut,
				LunchBreakInLocation:     attendance.LunchBreakInLocation,
				LunchBreakOutLocation:    attendance.LunchBreakOutLocation,
				LunchBreakInUseragentID:  attendance.LunchBreakInUseragentID,
				LunchBreakOutUseragentID: attendance.LunchBreakOutUseragentID,
				CreatedAt:                attendance.CreatedAt,
				UpdatedAt:                attendance.UpdatedAt,
			},
		)
		record = &rec
	}

	if err := compadmin.StaffAttendanceSingleTable(record).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminStaffAttendanceRowsHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Attendance Rows Handler]"
	ctx := r.Context()

	staff, err := s.services.staff.GetCurrentStaff(ctx, s.sessionManager.GetString(ctx, SessionStaffID))
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", staff.ID))
		redirectHXLogin(w, r)
		return
	}

	var q forms.AdminStaffAttendanceRowsQuery
	if err := httputil.BindQuery(r, &q); err != nil {
		logs.LogCtx(ctx).Warn(logtag, zap.Error(err))
	}
	date := utils.ParseAttendanceDate(q.DateSelector)
	attendance, err := s.services.staff.GetAttendanceByDate(ctx, staff.ID, date)
	var record *models.Attendance
	if err == nil {
		rec := s.services.attendance.ComputeData(
			services.StaffRowBase(staff),
			services.StaffRow{
				ID:                       staff.ID,
				StaffID:                  staff.ID,
				ForDate:                  attendance.ForDate,
				TimeIn:                   attendance.TimeIn,
				TimeOut:                  attendance.TimeOut,
				InLocation:               attendance.InLocation,
				OutLocation:              attendance.OutLocation,
				InUseragentID:            attendance.InUseragentID,
				OutUseragentID:           attendance.OutUseragentID,
				LunchBreakIn:             attendance.LunchBreakIn,
				LunchBreakOut:            attendance.LunchBreakOut,
				LunchBreakInLocation:     attendance.LunchBreakInLocation,
				LunchBreakOutLocation:    attendance.LunchBreakOutLocation,
				LunchBreakInUseragentID:  attendance.LunchBreakInUseragentID,
				LunchBreakOutUseragentID: attendance.LunchBreakOutUseragentID,
				CreatedAt:                attendance.CreatedAt,
				UpdatedAt:                attendance.UpdatedAt,
			},
		)
		record = &rec
	}

	if record == nil {
		if err := compadmin.StaffAttendanceEmpty().Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}
	if err := compadmin.StaffAttendanceRows(record).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminStaffTimeInHandler(w http.ResponseWriter, r *http.Request) {
	const page = "/admin/staff/attendance"
	ctx := r.Context()
	now := time.Now().UTC().Format(constants.DateTimeLayoutISO)
	date := utils.NowPH().Format(constants.DateLayoutISO)
	location := GetLocation(ctx, s.sessionManager)
	useragentID := getOrCreateUserAgentID(ctx, s.dbRW, r.UserAgent())
	if err := s.services.attendance.TimeIn(ctx, s.sessionManager.GetString(ctx, SessionStaffID), date, now, location, useragentID); err != nil {
		http.Error(w, "Unable to time in", http.StatusBadRequest)
		return
	}
	redirectHX(w, r, utils.URLWithSuccess(page, "Time in recorded successfully"))
}

func (s *Server) adminStaffTimeOutHandler(w http.ResponseWriter, r *http.Request) {
	const page = "/admin/staff/attendance"
	ctx := r.Context()
	now := time.Now().UTC().Format(constants.DateTimeLayoutISO)
	date := utils.NowPH().Format(constants.DateLayoutISO)
	location := GetLocation(ctx, s.sessionManager)
	useragentID := getOrCreateUserAgentID(ctx, s.dbRW, r.UserAgent())
	if err := s.services.attendance.TimeOut(ctx, s.sessionManager.GetString(ctx, SessionStaffID), date, now, location, useragentID); err != nil {
		http.Error(w, "Unable to time out", http.StatusBadRequest)
		return
	}
	redirectHX(w, r, utils.URLWithSuccess(page, "Time out recorded successfully"))
}

func (s *Server) adminStaffLunchBreakInHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Lunch Break Start Handler]"
	const page = "/admin/staff/attendance"
	ctx := r.Context()
	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	now := time.Now().UTC().Format(constants.DateTimeLayoutISO)
	date := utils.NowPH().Format(constants.DateLayoutISO)
	location := GetLocation(ctx, s.sessionManager)
	useragentID := getOrCreateUserAgentID(ctx, s.dbRW, r.UserAgent())
	if err := s.services.attendance.LunchBreakIn(ctx, staffID, date, now, location, useragentID); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
			zap.String("staff_id", staffID),
			zap.String("date", date),
		)
		http.Error(w, "Unable to lunchbreak in", http.StatusBadRequest)
		return
	}
	redirectHX(w, r, utils.URLWithSuccess(page, "Lunch break start recorded successfully"))
}

func (s *Server) adminStaffLunchBreakOutHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Lunch Break End Handler]"
	const page = "/admin/staff/attendance"
	ctx := r.Context()
	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	now := time.Now().UTC().Format(constants.DateTimeLayoutISO)
	date := utils.NowPH().Format(constants.DateLayoutISO)
	location := GetLocation(ctx, s.sessionManager)
	useragentID := getOrCreateUserAgentID(ctx, s.dbRW, r.UserAgent())
	if err := s.services.attendance.LunchBreakOut(ctx, staffID, date, now, location, useragentID); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.Error(err),
			zap.String("staff_id", staffID),
			zap.String("date", date),
		)
		http.Error(w, "Unable to lunchbreak out", http.StatusBadRequest)
		return
	}
	redirectHX(w, r, utils.URLWithSuccess(page, "Lunch break end recorded successfully"))
}

func (s *Server) adminStaffTimeOffWorkingHoursHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Time Off Working Hours Handler]"
	ctx := r.Context()
	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	if staffID == "" {
		redirectHXLogin(w, r)
		return
	}
	startStr := r.URL.Query().Get("start-date")
	endStr := r.URL.Query().Get("end-date")
	preview := models.LeaveRangeWorkingHoursPreview{}
	render := func() {
		if err := compadmin.LeaveRangeWorkingHoursPill(preview).Render(ctx, w); err != nil {
			logs.LogCtx(ctx).Error(logtag, zap.Error(err))
			http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		}
	}
	if startStr == "" || endStr == "" {
		render()
		return
	}
	startDate, err := time.Parse(constants.DateLayoutISO, startStr)
	if err != nil {
		render()
		return
	}
	endDate, err := time.Parse(constants.DateLayoutISO, endStr)
	if err != nil {
		render()
		return
	}
	staff, err := s.services.staff.GetCurrentStaff(ctx, staffID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	timeIn := ""
	timeOut := ""
	if staff.TimeInSchedule.Valid {
		timeIn = staff.TimeInSchedule.String
	}
	if staff.TimeOutSchedule.Valid {
		timeOut = staff.TimeOutSchedule.String
	}
	holidayMap := make(map[string]enums.HolidayType)
	holidays, err := s.services.holiday.GetHolidaysByDateRange(ctx, startDate, endDate)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
	} else {
		for _, h := range holidays {
			holidayMap[h.Date] = h.Type
		}
	}
	work := utils.LeaveWorkingHoursBetween(startDate, endDate, timeIn, timeOut, holidayMap)
	preview.InvalidRange = work.InvalidRange
	preview.WorkingDays = work.WorkingDays
	preview.WorkingHours = work.WorkingHours
	preview.UsedDefaultSchedule = work.UsedDefaultSchedule
	if !preview.InvalidRange {
		balance, err := s.services.attendance.LeaveCreditSummary(ctx, staffID)
		if err != nil {
			logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		} else {
			preview.ExceedsBalance = preview.WorkingHours > balance.Remaining
		}
	}
	render()
}

func (s *Server) adminStaffTimeOffPageHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Request Time Off Page Handler]"
	ctx := r.Context()
	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	summary, err := s.services.attendance.LeaveCreditSummary(ctx, staffID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		summary = models.LeaveCreditSummary{}
	}
	if err := compadmin.AdminStaffRequestTimeOffPage(summary).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(
			logtag,
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminStaffTimeOffHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Time Off Handler]"
	const page = "/admin/staff/time-off"
	ctx := r.Context()
	var f forms.AdminStaffTimeOffForm
	if err := httputil.BindPostForm(r, &f); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	timeOffType := enums.ParseTimeOffToEnum(f.Type)
	if timeOffType == enums.TIME_OFF_UNDEFINED {
		http.Error(w, "Invalid time off type", http.StatusBadRequest)
		return
	}
	description := f.Description
	if description == "" {
		http.Error(w, "Description is required", http.StatusBadRequest)
		return
	}
	startDate, err := time.Parse(constants.DateLayoutISO, f.StartDate)
	if err != nil {
		http.Error(w, "Invalid start date", http.StatusBadRequest)
		return
	}
	endDate, err := time.Parse(constants.DateLayoutISO, f.EndDate)
	if err != nil {
		http.Error(w, "Invalid end date", http.StatusBadRequest)
		return
	}
	if endDate.Before(startDate) {
		http.Error(w, "end date must not be before start date", http.StatusBadRequest)
		return
	}
	hours, err := strconv.ParseFloat(f.Hours, 64)
	if err != nil || hours <= 0 {
		http.Error(w, errs.ErrInvalidLeaveHours.Error(), http.StatusBadRequest)
		return
	}
	useragentID := getOrCreateUserAgentID(ctx, s.dbRW, r.UserAgent())
	if err := s.services.attendance.TimeOff(
		ctx,
		s.sessionManager.GetString(ctx, SessionStaffID),
		timeOffType,
		description,
		startDate,
		endDate,
		hours,
		useragentID,
	); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if isHTMX(r) {
		writeHTMXSuccess(w, "Time off request submitted")
		return
	}
	redirectHX(w, r, utils.URLWithSuccess(page, "Time off request submitted"))
}

func (s *Server) adminStaffLeaveBalancePartialHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Leave Balance Partial Handler]"
	ctx := r.Context()
	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	if staffID == "" {
		redirectHXLogin(w, r)
		return
	}
	summary, err := s.services.attendance.LeaveCreditSummary(ctx, staffID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	if err := compadmin.StaffPageLeaveBalancePartial(summary).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminStaffLeaveHoursPickerPartialHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Leave Hours Picker Partial Handler]"
	ctx := r.Context()
	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	if staffID == "" {
		redirectHXLogin(w, r)
		return
	}
	summary, err := s.services.attendance.LeaveCreditSummary(ctx, staffID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
		return
	}
	if err := compadmin.StaffLeaveHoursPickerPartial(summary).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err))
		http.Error(w, errs.ErrInternalServer.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) adminStaffTimeOffTableHandler(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Admin Staff Time Off Table Handler]"
	ctx := r.Context()

	staffID := s.sessionManager.GetString(ctx, SessionStaffID)
	if staffID == "" {
		redirectHXLogin(w, r)
		return
	}

	staffTimeOffs, err := s.services.staff.GetTimeOffs(ctx, staffID)
	if err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.Error(err), zap.Int64("staff_id", s.encoder.Decode(staffID)))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if err := compadmin.StaffTimeOffsTable(staffTimeOffs).Render(ctx, w); err != nil {
		logs.LogCtx(ctx).Error(logtag, zap.String("path", r.URL.Path), zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) adminStaffAttendanceLocationHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	staffIDStr := s.sessionManager.GetString(ctx, SessionStaffID)
	staff, err := s.services.staff.GetCurrentStaff(ctx, staffIDStr)
	if err != nil {
		redirectHXLogin(w, r)
		return
	}

	lat, lng, err := s.services.location.ComputeLocationFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	locationJSON, _ := json.Marshal(types.Location{Lat: lat, Lng: lng})
	attendanceLocation := sql.NullString{String: string(locationJSON), Valid: true}

	locationResult := s.services.location.ComputeLocation(attendanceLocation, GetLocation(ctx, s.sessionManager))

	profile := s.services.staff.BuildProfile(staff)
	profile.InShop = locationResult.InShop
	profile.LocationDisplay = locationResult.LocationDisplay
	profile.DistanceMeters = locationResult.DistanceMeters

	_ = compadmin.StaffLocationStatus(profile).Render(ctx, w)
}
