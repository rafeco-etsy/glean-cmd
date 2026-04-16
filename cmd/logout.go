package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/rafeco/glean-cmd/internal/auth"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Delete saved OAuth tokens for the current Glean instance",
	RunE: func(cmd *cobra.Command, args []string) error {
		serverURL := strings.TrimSpace(os.Getenv("GLEAN_SERVER_URL"))
		if serverURL == "" {
			if inst := strings.TrimSpace(os.Getenv("GLEAN_INSTANCE")); inst != "" {
				serverURL = fmt.Sprintf("https://%s-be.glean.com", inst)
			}
		}
		if serverURL == "" {
			return fmt.Errorf("set GLEAN_SERVER_URL to identify which instance to log out of")
		}
		if err := auth.Delete(serverURL); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Removed credentials at %s\n", auth.Path(serverURL))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
