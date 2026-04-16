package cmd

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/rafeco/glean-cmd/internal/auth"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Sign in to Glean via OAuth (browser)",
	Long: `Run the OAuth authorization-code + PKCE flow against your Glean instance.

Reads GLEAN_SERVER_URL (e.g. https://your-instance-be.glean.com) to know which
instance to authenticate against. On success, tokens are written to
$XDG_CONFIG_HOME/glean/<host>.json (default ~/.config/glean/<host>.json) with
0600 permissions, and refreshed automatically as needed.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		serverURL := strings.TrimSpace(os.Getenv("GLEAN_SERVER_URL"))
		if serverURL == "" {
			if inst := strings.TrimSpace(os.Getenv("GLEAN_INSTANCE")); inst != "" {
				serverURL = fmt.Sprintf("https://%s-be.glean.com", inst)
			}
		}
		if serverURL == "" {
			return fmt.Errorf("set GLEAN_SERVER_URL to your Glean backend URL first (e.g. https://your-instance-be.glean.com)")
		}
		if u, err := url.Parse(serverURL); err != nil || u.Scheme == "" || u.Host == "" {
			return fmt.Errorf("GLEAN_SERVER_URL must be a full URL, got %q", serverURL)
		}

		_, err := auth.Login(context.Background(), auth.LoginOptions{
			ServerURL:   serverURL,
			OpenBrowser: true,
			Out:         os.Stderr,
		})
		return err
	},
}

func init() {
	rootCmd.AddCommand(loginCmd)
}
