package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/DragonSecurity/dragonprincess/internal/auth"
)

func init() {
	owner := &cobra.Command{Use: "owner", Short: "Manage the site owner's passkeys"}

	owner.AddCommand(&cobra.Command{
		Use:   "enroll",
		Short: "Print a one-time link that registers a passkey",
		Long: "Mints a single-use enrollment token, valid for 15 minutes, and prints the admin\n" +
			"link that redeems it. Shell access to the server is the root of trust: this is\n" +
			"how the first passkey is created, and how you recover after losing all of them.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, st, err := openStore(cmd.Context())
			if err != nil {
				return err
			}
			defer st.Close()
			svc, err := auth.New(cmd.Context(), st, cfg)
			if err != nil {
				return err
			}
			tok, err := svc.IssueEnrollToken(cmd.Context())
			if err != nil {
				return err
			}
			// The token rides in the fragment, which browsers never send to the
			// server, so it does not land in access logs or Referer headers.
			fmt.Printf("Open within %s to register a passkey:\n\n  %s/admin/enroll#token=%s\n\n",
				auth.EnrollTTL, cfg.Origin(), tok)
			return nil
		},
	})

	var yes bool
	reset := &cobra.Command{
		Use:   "reset",
		Short: "Delete every passkey and session (then run `owner enroll`)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !yes {
				return fmt.Errorf("this signs out everywhere and removes all passkeys; re-run with --yes")
			}
			_, st, err := openStore(cmd.Context())
			if err != nil {
				return err
			}
			defer st.Close()
			if err := st.ResetAuth(cmd.Context()); err != nil {
				return err
			}
			fmt.Println("All passkeys and sessions removed. Run `dragonprincess owner enroll`.")
			return nil
		},
	}
	reset.Flags().BoolVar(&yes, "yes", false, "confirm")
	owner.AddCommand(reset)

	root.AddCommand(owner)
}
