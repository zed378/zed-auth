// Command bootstrap-admin provisions the first deployment administrator.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/zed378/zed-auth/backend/internal/bootstrap"
	"github.com/zed378/zed-auth/backend/internal/config"
	"github.com/zed378/zed-auth/backend/internal/storage/postgres"
)

func main() {
	if err := run(os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "bootstrap-admin: "+err.Error())
		os.Exit(1)
	}
}

func parse(args []string, getenv func(string) string) (bootstrap.Options, error) {
	var o bootstrap.Options
	f := flag.NewFlagSet("bootstrap-admin", flag.ContinueOnError)
	// Flag parser diagnostics include rejected arguments. Discard them so a
	// mistakenly supplied password or DSN can never be reflected to stderr.
	f.SetOutput(io.Discard)
	f.StringVar(&o.Email, "email", "", "administrator email")
	f.StringVar(&o.Organization, "org", "default", "organization name")
	f.StringVar(&o.DisplayName, "display-name", "Administrator", "administrator display name")
	f.StringVar(&o.ConsoleURL, "console-url", "", "console origin")
	f.BoolVar(&o.RequireMFA, "require-mfa", true, "require organization MFA")
	f.BoolVar(&o.ReissueLink, "reissue-link", false, "replace an unused first-owner invite")
	if err := f.Parse(args); err != nil || f.NArg() != 0 {
		return o, errors.New("invalid arguments; use -email and -console-url, or -reissue-link -email; passwords are not accepted")
	}
	if o.ReissueLink {
		incompatible := false
		f.Visit(func(v *flag.Flag) {
			if v.Name != "email" && v.Name != "reissue-link" {
				incompatible = true
			}
		})
		if incompatible {
			return o, errors.New("reissue accepts only -reissue-link and -email; omit creation flags")
		}
	}
	o.Issuer = getenv("AUTH_ISSUER")
	o.MFASealKeyRef = getenv("AUTH_MFA_SEAL_KEY_REF")
	return bootstrap.Validate(o)
}

func run(args []string, getenv func(string) string, out io.Writer) error {
	o, err := parse(args, getenv)
	if err != nil {
		return err
	}
	dsn := getenv("AUTH_MIGRATE_DSN")
	if dsn == "" {
		return errors.New("AUTH_MIGRATE_DSN is required; supply the schema owner's connection")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, err := postgres.Open(ctx, config.PostgresConfig{DSN: dsn, MaxOpenConns: 1, MaxIdleConns: 1}, log)
	if err != nil {
		return errors.New("database connection failed; check AUTH_MIGRATE_DSN and database availability")
	}
	defer db.Close()
	result, err := bootstrap.Run(ctx, db, o)
	if err != nil {
		return err
	}
	if err := result.WriteOutput(out); err != nil {
		return errors.New("bootstrap committed but stdout failed; use -reissue-link -email to obtain a replacement link")
	}
	return nil
}
