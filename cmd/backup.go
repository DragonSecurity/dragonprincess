package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	root.AddCommand(&cobra.Command{
		Use:   "backup <dest.db>",
		Short: "Write a consistent snapshot of the database (safe while serving)",
		Long: "Runs VACUUM INTO, producing a compact, self-contained copy of the whole site:\n" +
			"content, images and passkeys. For continuous replication use Litestream\n" +
			"(see deploy/litestream.yml).",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, st, err := openStore(cmd.Context())
			if err != nil {
				return err
			}
			defer st.Close()
			if err := st.Backup(cmd.Context(), args[0]); err != nil {
				return err
			}
			fmt.Println("wrote", args[0])
			return nil
		},
	})
}
