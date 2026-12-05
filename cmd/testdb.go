// cmd/testdb.go — file sementara, hapus setelah selesai testing
package cmd

import (
	"gacor/internal/ui"

	"github.com/spf13/cobra"
)

var testDBCmd = &cobra.Command{
	Use:    "testdb",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		ui.DatabaseSummary("PostgreSQL", "19.0", "127.0.0.1", 5432, "kocak", "root", "")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(testDBCmd)
}