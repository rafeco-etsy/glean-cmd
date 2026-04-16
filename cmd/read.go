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

var readCmd = &cobra.Command{
	Use:   "read <url-or-id> [<url-or-id>...]",
	Short: "Read one or more Glean documents",
	Long: `Fetch full document content (and metadata) from Glean. Each argument is
either a Glean document ID or a URL — the tool guesses based on whether the
argument starts with "http".`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		c := client.New(cfg.ServerURL, cfg.TokenSource)

		specs := make([]client.DocumentSpec, 0, len(args))
		for _, a := range args {
			if strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://") {
				specs = append(specs, client.DocumentSpec{URL: a})
			} else {
				specs = append(specs, client.DocumentSpec{ID: a})
			}
		}

		resp, err := c.GetDocuments(context.Background(), client.GetDocumentsRequest{
			DocumentSpecs: specs,
			IncludeFields: []string{"DOCUMENT_CONTENT"},
		})
		if err != nil {
			return err
		}

		if jsonOutput {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(resp)
		}

		// Render in input order; the server keys the response by spec.
		first := true
		for i, a := range args {
			if !first {
				fmt.Println("\n---\n")
			}
			first = false
			doc, ok := lookupDoc(resp.Documents, a, specs[i])
			if !ok {
				fmt.Fprintf(os.Stderr, "no result for %s\n", a)
				continue
			}
			renderDocText(os.Stdout, a, doc)
		}
		return nil
	},
}

func lookupDoc(m map[string]client.DocumentOrError, arg string, spec client.DocumentSpec) (client.DocumentOrError, bool) {
	if d, ok := m[arg]; ok {
		return d, true
	}
	if spec.URL != "" {
		if d, ok := m[spec.URL]; ok {
			return d, true
		}
	}
	if spec.ID != "" {
		if d, ok := m[spec.ID]; ok {
			return d, true
		}
	}
	// Fall back to whatever single value the server returned.
	if len(m) == 1 {
		for _, d := range m {
			return d, true
		}
	}
	return client.DocumentOrError{}, false
}

func renderDocText(w *os.File, arg string, d client.DocumentOrError) {
	if d.Error != "" {
		fmt.Fprintf(w, "ERROR (%s): %s\n", arg, d.Error)
		return
	}
	title := d.Title
	if title == "" && d.Document != nil {
		title = d.Document.Title
	}
	url := d.URL
	if url == "" && d.Document != nil {
		url = d.Document.URL
	}
	if title != "" {
		fmt.Fprintln(w, title)
		fmt.Fprintln(w, strings.Repeat("=", lenRune(title)))
	}
	if url != "" {
		fmt.Fprintf(w, "URL: %s\n", url)
	}
	meta := d.Metadata
	if meta == nil && d.Document != nil {
		meta = d.Document.Metadata
	}
	if meta != nil {
		if meta.UpdateTime != "" {
			fmt.Fprintf(w, "Updated: %s\n", meta.UpdateTime)
		}
		if meta.Author != nil && meta.Author.Name != "" {
			fmt.Fprintf(w, "Author: %s\n", meta.Author.Name)
		}
	}
	fmt.Fprintln(w)

	if d.Content != nil {
		if d.Content.FullText != "" {
			fmt.Fprintln(w, d.Content.FullText)
		} else if len(d.Content.FullTextList) > 0 {
			fmt.Fprintln(w, strings.Join(d.Content.FullTextList, "\n"))
		}
	}
}

func lenRune(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

func init() {
	rootCmd.AddCommand(readCmd)
}
