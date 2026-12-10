// Package cmd is the dragonprincess CLI. One binary serves the site, mints
// passkey enrollment links, backs up the database and generates the SDK.
package cmd

import (
	"context"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/DragonSecurity/dragonprincess/internal/buildinfo"
	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/store"
)

var root = &cobra.Command{
	Use:           "dragonprincess",
	Short:         "Portfolio site and headless CMS for dragonprincess.info",
	Version:       buildinfo.Version,
	SilenceUsage:  true,
	SilenceErrors: false,
}

func Execute() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

// openStore loads config and opens the database: shared by every command
// that touches data.
func openStore(ctx context.Context) (config.Config, *store.Store, error) {
	cfg, err := config.Load()
	if err != nil {
		return cfg, nil, err
	}
	st, err := store.Open(ctx, cfg.DBPath())
	return cfg, st, err
}
