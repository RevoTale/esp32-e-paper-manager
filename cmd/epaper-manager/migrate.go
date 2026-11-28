package main

import (
	"errors"
	"flag"
	"github.com/RevoTale/esp32-e-paper-manager/internal/onboarding"
)

func migrateV03(args []string) error {
	f := flag.NewFlagSet("migrate-v03", flag.ContinueOnError)
	data := f.String("data", "/data", "new private manager volume")
	legacy := f.String("legacy", "/legacy/credentials", "read-only v0.3.0 credentials")
	mobile := f.String("mobile", "/mobile", "existing mobile-init identity directory")
	endpoint := f.String("endpoint", "", "original device-facing HOST:PORT")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("unexpected migration arguments")
	}
	return onboarding.MigrateV03(*data, *legacy, *mobile, *endpoint)
}
