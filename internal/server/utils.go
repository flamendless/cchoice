package server

import (
	"cchoice/internal/utils"
	"net/http"
)

func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func redirectHX(w http.ResponseWriter, r *http.Request, url string) {
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", url)
	} else {
		http.Redirect(w, r, url, http.StatusSeeOther)
	}
}

// leaveBalanceChangedHX notifies HTMX clients to refresh leave balance partials (staff form, admin grant preview).
const leaveBalanceChangedHX = "leaveBalanceChanged"

func setLeaveBalanceChangedTrigger(w http.ResponseWriter) {
	w.Header().Set("HX-Trigger", leaveBalanceChangedHX)
}

func writeHTMXSuccess(w http.ResponseWriter, successMessage string) {
	setLeaveBalanceChangedTrigger(w)
	if successMessage != "" {
		w.Header().Set("X-Success-Message", successMessage)
	}
	w.WriteHeader(http.StatusOK)
}

func redirectHXLogin(w http.ResponseWriter, r *http.Request) {
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", utils.URL("/admin"))
	} else {
		http.Redirect(w, r, utils.URL("/admin"), http.StatusSeeOther)
	}
}
