package utils

import (
	"strings"

	"cchoice/internal/constants"
)

// DisplayMobileNo formats a +63… mobile number for display (e.g. 0997 688 9482).
func DisplayMobileNo(mobile string) string {
	if len(mobile) == 13 && strings.HasPrefix(mobile, constants.PHMobilePrefix) {
		local := mobile[len(constants.PHMobilePrefix):]
		if len(local) == 10 {
			return "0" + local[:3] + " " + local[3:6] + " " + local[6:]
		}
	}
	return mobile
}

// TelURI returns a tel: link for the given mobile number.
func TelURI(mobile string) string {
	return "tel:" + mobile
}