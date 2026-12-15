package cmd

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/DragonSecurity/dragonprincess/internal/api"
	"github.com/DragonSecurity/dragonprincess/internal/auth"
	"github.com/DragonSecurity/dragonprincess/internal/config"
	"github.com/DragonSecurity/dragonprincess/internal/theme"
	"github.com/DragonSecurity/dragonprincess/themes"
)

func init() {
	root.AddCommand(&cobra.Command{
		Use:   "serve",
		Short: "Serve the site, the CMS API and the admin UI",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			cfg, st, err := openStore(ctx)
			if err != nil {
				return err
			}
			defer st.Close()
			authSvc, err := auth.New(ctx, st, cfg)
			if err != nil {
				return err
			}
			th, err := openTheme(cfg, ctx.Done())
			if err != nil {
				return err
			}
			handler, _ := api.New(cfg, api.Deps{Store: st, Auth: authSvc, Theme: th})

			srv := &http.Server{
				Addr:              cfg.Addr,
				Handler:           handler,
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       30 * time.Second,
				WriteTimeout:      30 * time.Second,
				IdleTimeout:       120 * time.Second,
			}
			errc := make(chan error, 1)
			go func() { errc <- srv.ListenAndServe() }()
			slog.Info("serving", "addr", cfg.Addr, "base_url", cfg.BaseURL.String(),
				"frontend", cfg.Frontend, "theme", cfg.Theme, "db", cfg.DBPath())

			select {
			case err := <-errc:
				return err
			case <-ctx.Done():
			}
			slog.Info("shutting down")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	})
}

// openTheme loads the configured theme: from the binary in production, and
// from ./themes with live reload when developing (DP_FRONTEND=proxy).
func openTheme(cfg config.Config, done <-chan struct{}) (*theme.Theme, error) {
	switch {
	case cfg.Theme == "" || cfg.Frontend == "none":
		return nil, nil
	case cfg.Frontend == "proxy":
		return theme.Open(os.DirFS("themes"), cfg.Theme, theme.Options{Live: true, Done: done})
	}
	return theme.Open(themes.FS, cfg.Theme, theme.Options{})
}
