package cmd

import (
	"testing"

	"cchoice/internal/constants"
)

func TestCreateAdminPasswordValidation(t *testing.T) {
	t.Parallel()
	if !constants.RePassword.MatchString("Password123") {
		t.Fatal("expected Password123 to pass admin password pattern")
	}
}