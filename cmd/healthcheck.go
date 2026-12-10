package cmd

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/spf13/cobra"

	"github.com/DragonSecurity/dragonprincess/internal/config"
)

func init() {
	root.AddCommand(&cobra.Command{
		Use:   "healthcheck",
		Short: "Exit 0 if the local server is ready (for Docker HEALTHCHECK; the image has no curl)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			url, err := readyURL(cfg.Addr)
			if err != nil {
				return err
			}
			client := &http.Client{Timeout: 3 * time.Second}
			resp, err := client.Get(url)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusNoContent {
				return fmt.Errorf("%s returned %s", url, resp.Status)
			}
			return nil
		},
	})
}

// readyURL turns a listen address into a loopback URL: ":8080" and
// "0.0.0.0:8080" are probed on 127.0.0.1, "[::]:8080" on [::1].
func readyURL(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("DP_ADDR %q: %w", addr, err)
	}
	switch host {
	case "", "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/readyz", nil
}
