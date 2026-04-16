package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/rafeco/glean-cmd/internal/client"
	"github.com/rafeco/glean-cmd/internal/config"
	"github.com/spf13/cobra"
)

var peopleTop int

var peopleCmd = &cobra.Command{
	Use:   "people <query>",
	Short: "Search the Glean people directory",
	Long: `Search Glean's people directory for users by name, email, title, or team.

Examples:
  glean people "jane doe"
  glean people "platform sre"
  glean people --top 20 "ml infra"`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		c := client.New(cfg.ServerURL, cfg.TokenSource)

		query := strings.Join(args, " ")
		resp, err := c.ListEntities(context.Background(), client.ListEntitiesRequest{
			Query:      query,
			EntityType: "PEOPLE",
			PageSize:   peopleTop,
		})
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp)
		}

		if len(resp.Results) == 0 {
			fmt.Println("(no people found)")
			return nil
		}
		for i, p := range resp.Results {
			email := p.Email
			if email == "" && p.Metadata != nil {
				email = p.Metadata.Email
			}
			fmt.Printf("%d. %s", i+1, p.Name)
			if email != "" {
				fmt.Printf(" <%s>", email)
			}
			fmt.Println()
			if p.Metadata != nil {
				bits := []string{}
				if p.Metadata.Title != "" {
					bits = append(bits, p.Metadata.Title)
				}
				if p.Metadata.Department != "" {
					bits = append(bits, p.Metadata.Department)
				}
				if p.Metadata.Location != "" {
					bits = append(bits, p.Metadata.Location)
				}
				if len(bits) > 0 {
					fmt.Printf("   %s\n", strings.Join(bits, " · "))
				}
				if p.Metadata.Manager != nil && p.Metadata.Manager.Name != "" {
					fmt.Printf("   Manager: %s\n", p.Metadata.Manager.Name)
				}
			}
			fmt.Println()
		}
		return nil
	},
}

func init() {
	peopleCmd.Flags().IntVar(&peopleTop, "top", 10, "Maximum results to request")
	rootCmd.AddCommand(peopleCmd)
}
