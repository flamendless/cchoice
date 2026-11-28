package cmd

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"cchoice/internal/constants"
	"cchoice/internal/database"
	"cchoice/internal/database/queries"
	"cchoice/internal/enums"
	"cchoice/internal/logs"

	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var (
	adminEmail          string
	adminPassword       string
	adminFirstName      string
	adminLastName       string
	adminSuperuser      bool
	adminUpdatePassword bool
)

var cmdCreateAdmin = &cobra.Command{
	Use:   "create_admin",
	Short: "Create a local admin (staff) account from the CLI",
	Long: `Create a staff or superuser account for the admin portal.

Password may be passed with --password or the CCHOICE_ADMIN_PASSWORD environment variable.
Uses bcrypt with the same cost as the web app.

If the email already exists, the command fails unless --update-password is set.`,
	Run: func(cmd *cobra.Command, args []string) {
		password := adminPassword
		if password == "" {
			password = os.Getenv("CCHOICE_ADMIN_PASSWORD")
		}
		if password == "" {
			fmt.Fprintln(os.Stderr, "password is required: use --password or CCHOICE_ADMIN_PASSWORD")
			os.Exit(1)
		}
		if !constants.RePassword.MatchString(password) {
			fmt.Fprintln(os.Stderr, "password must be alphanumeric [a-z A-Z 0-9 - _ . ? # @]")
			os.Exit(1)
		}
		email := strings.TrimSpace(strings.ToLower(adminEmail))
		if !constants.ReEmail.MatchString(email) {
			fmt.Fprintln(os.Stderr, "invalid email")
			os.Exit(1)
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to hash password: %v\n", err)
			os.Exit(1)
		}

		db := database.New(database.DB_MODE_RW)
		defer db.Close()

		ctx := cmd.Context()
		q := db.GetQueries()

		existing, err := q.GetStaffByEmail(ctx, email)
		if err == nil {
			if !adminUpdatePassword {
				fmt.Fprintf(os.Stderr, "staff with email %q already exists (id=%d); use --update-password to reset password\n", email, existing.ID)
				os.Exit(1)
			}
			if _, err := q.UpdateStaffPassword(ctx, queries.UpdateStaffPasswordParams{
				Password: string(hash),
				ID:       existing.ID,
			}); err != nil {
				fmt.Fprintf(os.Stderr, "failed to update password: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Updated password for existing staff %q (id=%d)\n", email, existing.ID)
			return
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			fmt.Fprintf(os.Stderr, "lookup staff: %v\n", err)
			os.Exit(1)
		}

		userType := enums.STAFF_USER_TYPE_STAFF
		if adminSuperuser {
			userType = enums.STAFF_USER_TYPE_SUPERUSER
		}

		hired := time.Now().UTC().Format(constants.DateLayoutISO)
		_, err = q.CreateStaff(ctx, queries.CreateStaffParams{
			FirstName:       adminFirstName,
			MiddleName:      sql.NullString{},
			LastName:        adminLastName,
			Birthdate:       "1990-01-01",
			Sex:             "M",
			DateHired:       hired,
			TimeInSchedule:  sql.NullString{Valid: true, String: "08:00"},
			TimeOutSchedule: sql.NullString{Valid: true, String: "17:00"},
			Position:        "Administrator",
			UserType:        userType.String(),
			Email:           email,
			MobileNo:        "9179000000",
			Password:        string(hash),
			RequireInShop:   false,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create admin: %v\n", err)
			os.Exit(1)
		}

		logs.Log().Info("admin staff created via CLI",
			zap.String("email", email),
			zap.Stringer("user_type", userType),
		)
		fmt.Printf("Created %s admin %q (%s %s)\n", userType, email, adminFirstName, adminLastName)
	},
}

func init() {
	f := cmdCreateAdmin.Flags()
	f.StringVar(&adminEmail, "email", "", "Admin login email (required)")
	f.StringVar(&adminPassword, "password", "", "Password (or set CCHOICE_ADMIN_PASSWORD)")
	f.StringVar(&adminFirstName, "first-name", "Local", "First name")
	f.StringVar(&adminLastName, "last-name", "Admin", "Last name")
	f.BoolVar(&adminSuperuser, "superuser", true, "Create as SUPERUSER (full admin access)")
	f.BoolVar(&adminUpdatePassword, "update-password", false, "If the email exists, update password only")

	if err := cmdCreateAdmin.MarkFlagRequired("email"); err != nil {
		panic(err)
	}

	rootCmd.AddCommand(cmdCreateAdmin)
}