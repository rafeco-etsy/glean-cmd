package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/rafeco/glean-cmd/internal/client"
	"github.com/rafeco/glean-cmd/internal/config"
	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Verify auth and show the authenticated Glean user",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		c := client.New(cfg.ServerURL, cfg.TokenSource)
		// Calling /people with an empty request returns the current user.
		resp, err := c.People(context.Background(), client.PeopleRequest{})
		if err != nil {
			return err
		}
		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(map[string]any{
				"serverURL": cfg.ServerURL,
				"results":   resp.Results,
			})
		}
		fmt.Printf("Server: %s\n", cfg.ServerURL)
		fmt.Printf("Auth:   %s\n", cfg.AuthMethod)
		if len(resp.Results) == 0 {
			fmt.Println("(no user returned)")
			return nil
		}
		for _, p := range resp.Results {
			fmt.Printf("User:   %s", p.Name)
			if p.Email != "" {
				fmt.Printf(" <%s>", p.Email)
			}
			fmt.Println()
			if p.ObfuscatedID != "" {
				fmt.Printf("ID:     %s\n", p.ObfuscatedID)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}
