package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const claudeMDMarker = "## Glean (`glean` CLI)"

const claudeMDBlock = "## Glean (`glean` CLI)\n" +
	"\n" +
	"Use `glean` to query Glean (search, chat, document/people lookup) without going through the MCP server.\n" +
	"Set `GLEAN_SERVER_URL` to the instance URL (e.g. `https://acme-be.glean.com`) and run `glean login` once.\n" +
	"\n" +
	"- `glean search \"<query>\" [--top N] [--app NAME]` — search the company index. Filter to one datasource with `--app github|jira|gdrive|slack|...`; run `glean apps` to list what's available. Query-inline filters also work: `owner:\"name\"`, `from:\"name\"`, `updated:past_week`, `after:YYYY-MM-DD`.\n" +
	"- `glean apps` — list datasources available for `--app` filtering.\n" +
	"- `glean chat \"<prompt>\"` — single-shot question to Glean Assistant. Reads prompt from arg, `-f file`, or piped stdin. Use `--session NAME` to continue a thread across calls.\n" +
	"- `glean read <url-or-id> [...]` — fetch full document content + metadata for one or more Glean docs.\n" +
	"- `glean people \"<query>\"` — search the people directory by name, email, title, or team.\n" +
	"- `glean whoami` — verify auth and identify the current user.\n" +
	"\n" +
	"All commands support `--json` for structured output and `--debug` for verbose stderr logging.\n" +
	"When searching for documentation, prefer `docsreader` over `glean search` if the answer is likely in indexed Docusaurus sites.\n"

var claudeMDAppend bool

var claudeMDCmd = &cobra.Command{
	Use:   "claude-md",
	Short: "Print a CLAUDE.md block describing how agents should use glean",
	Long: `Prints a markdown block teaching coding agents how to use the glean CLI.

By default, prints to stdout so you can review or pipe it:
  glean claude-md >> ./CLAUDE.md

With --append, writes directly to ~/.claude/CLAUDE.md (creating it if needed,
and skipping if the block is already present).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !claudeMDAppend {
			fmt.Print(claudeMDBlock)
			fmt.Fprintln(os.Stderr, "# To add this to your user-level CLAUDE.md:")
			fmt.Fprintln(os.Stderr, "#   glean claude-md --append")
			fmt.Fprintln(os.Stderr, "# Or append to a project-level file:")
			fmt.Fprintln(os.Stderr, "#   glean claude-md >> ./CLAUDE.md")
			return nil
		}

		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir := filepath.Join(home, ".claude")
		path := filepath.Join(dir, "CLAUDE.md")

		existing, readErr := os.ReadFile(path)
		isNew := os.IsNotExist(readErr)
		if readErr != nil && !isNew {
			return fmt.Errorf("read %s: %w", path, readErr)
		}
		if !isNew && strings.Contains(string(existing), claudeMDMarker) {
			fmt.Fprintf(os.Stderr, "glean block already present in %s\n", path)
			return nil
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()

		content := claudeMDBlock
		if !isNew && len(existing) > 0 && !strings.HasSuffix(string(existing), "\n\n") {
			if strings.HasSuffix(string(existing), "\n") {
				content = "\n" + content
			} else {
				content = "\n\n" + content
			}
		}
		if _, err := f.WriteString(content); err != nil {
			return err
		}
		if isNew {
			fmt.Fprintf(os.Stderr, "Created %s with glean block\n", path)
		} else {
			fmt.Fprintf(os.Stderr, "Appended glean block to %s\n", path)
		}
		return nil
	},
}

func init() {
	claudeMDCmd.Flags().BoolVar(&claudeMDAppend, "append", false, "Append the block to ~/.claude/CLAUDE.md")
	rootCmd.AddCommand(claudeMDCmd)
}
