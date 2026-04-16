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

var (
	searchTop int
	searchApp string
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search the Glean index",
	Long: `Search Glean's content index. Filters can be inlined in the query, e.g.:

  glean search 'owner:"jane" updated:past_week kafka'
  glean search --app github "service-platform"
  glean search --app jira "kafka incident"`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		c := client.New(cfg.ServerURL, cfg.TokenSource)
		query := strings.Join(args, " ")
		req := client.SearchRequest{
			Query:    query,
			PageSize: searchTop,
		}
		if searchApp != "" {
			req.RequestOptions = &client.SearchRequestOptions{
				DatasourcesFilter: []string{searchApp},
			}
		}
		resp, err := c.Search(context.Background(), req)
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp)
		}
		renderSearchText(os.Stdout, resp)
		return nil
	},
}

func init() {
	searchCmd.Flags().IntVar(&searchTop, "top", 10, "Maximum results to request")
	searchCmd.Flags().StringVar(&searchApp, "app", "", "Restrict to a datasource (e.g. github, jira, gdrive, slack). See 'glean apps'")
	rootCmd.AddCommand(searchCmd)
}

func renderSearchText(w *os.File, resp *client.SearchResponse) {
	if len(resp.Results) == 0 {
		fmt.Fprintln(w, "(no results)")
		return
	}
	for i, r := range resp.Results {
		title := r.Title
		if title == "" && r.Document != nil {
			title = r.Document.Title
		}
		if title == "" {
			title = "(untitled)"
		}
		fmt.Fprintf(w, "%d. %s\n", i+1, title)
		fmt.Fprintf(w, "   %s\n", r.URL)
		if r.Document != nil {
			meta := []string{}
			if r.Document.Datasource != "" {
				meta = append(meta, r.Document.Datasource)
			}
			if r.Document.Metadata != nil {
				if r.Document.Metadata.ObjectType != "" {
					meta = append(meta, r.Document.Metadata.ObjectType)
				}
				if r.Document.Metadata.UpdateTime != "" {
					meta = append(meta, "updated "+r.Document.Metadata.UpdateTime)
				}
				if r.Document.Metadata.Author != nil && r.Document.Metadata.Author.Name != "" {
					meta = append(meta, "by "+r.Document.Metadata.Author.Name)
				}
			}
			if len(meta) > 0 {
				fmt.Fprintf(w, "   [%s]\n", strings.Join(meta, " · "))
			}
		}
		for _, s := range r.Snippets {
			text := strings.TrimSpace(collapseWhitespace(s.Text))
			if text == "" {
				continue
			}
			fmt.Fprintf(w, "   > %s\n", text)
		}
		fmt.Fprintln(w)
	}
}

func collapseWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
