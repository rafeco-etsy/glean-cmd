package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/rafeco/glean-cmd/internal/client"
	"github.com/rafeco/glean-cmd/internal/config"
	"github.com/spf13/cobra"
)

var appsCmd = &cobra.Command{
	Use:   "apps",
	Short: "List available datasources (apps) for search filtering",
	Long: `Discover which datasources (apps) are connected to your Glean instance.

The results come from sampling recent content — a datasource appears if at
least one document from it was found. Pass a datasource name to
'glean search --app NAME' to restrict results.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		c := client.New(cfg.ServerURL, cfg.TokenSource)

		// Run a broad wildcard search with a large page size to discover
		// unique datasource names from the results.
		resp, err := c.Search(context.Background(), client.SearchRequest{
			Query:    "*",
			PageSize: 200,
		})
		if err != nil {
			return err
		}

		type appInfo struct {
			Name  string `json:"name"`
			Count int    `json:"count"`
		}
		counts := map[string]int{}
		for _, r := range resp.Results {
			if r.Document != nil && r.Document.Datasource != "" {
				counts[r.Document.Datasource]++
			}
		}
		apps := make([]appInfo, 0, len(counts))
		for name, count := range counts {
			apps = append(apps, appInfo{Name: name, Count: count})
		}
		sort.Slice(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(apps)
		}

		if len(apps) == 0 {
			fmt.Println("(no datasources found)")
			return nil
		}
		fmt.Println("Available datasources (use with 'glean search --app NAME'):\n")
		for _, a := range apps {
			fmt.Printf("  %-30s  (%d recent results)\n", a.Name, a.Count)
		}
		fmt.Println("\nNote: this list is based on recent content sampling and may not be exhaustive.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(appsCmd)
}
