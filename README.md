# glean-cmd

A small command-line client for [Glean](https://www.glean.com/), built for
agents and humans who want quick, scriptable access to the same operations
exposed by Glean's MCP server (search, chat, document lookup, people lookup) —
without having to speak MCP.

The binary is named `glean`.

## Why this instead of the Glean MCP server?

Short answer: **context budget**. When an agent like Claude Code talks to
Glean through its MCP server, every response lands directly in the model's
context window — and Glean's responses carry a lot of structural overhead
the agent doesn't actually need.

A concrete bake-off (see [`comparison.md`](./comparison.md) for methodology):

| Operation | MCP response | `glean` CLI (text) | Reduction |
| --------- | -----------: | -----------------: | --------: |
| `search "kafka"` | ~26,000 bytes | 3,876 | ~85% |
| `chat` (one-sentence question) | ~50,000 bytes | 454 | ~99% |
| `read` (one document) | 7,692 bytes | 4,985 | ~35% |

The chat gap is the dramatic one. A Glean chat response ships the full
workflow trace — `UPDATE` messages narrating each retrieval step, the
structured metadata of every candidate document the assistant considered,
plus per-fragment `messageTrackingToken` / `queryTrackingToken` strings
(base64-heavy, many tokens per byte). The CLI filters all of that out and
prints just the answer.

Other things you get from a CLI that you don't get from the MCP tool:

- **Pipe-friendly.** `glean search foo | head -20`, `glean read URL | wc -l`,
  `glean chat --json ... | jq '.messages[-1]'`. An agent only pays for
  what it actually reads.
- **Explicit filtering.** `--app github` narrows a search to one
  datasource; `glean apps` lists what's available.
- **Works outside of Claude Code.** Shell scripts, cron jobs, CI, vim
  `!{cmd}`, etc. — anywhere a CLI fits.
- **Different rate-limit bucket.** In testing, REST-API calls succeeded
  when the same MCP tool call returned HTTP 429. Not guaranteed, but a
  nice side effect.

When the MCP server is still the right call: workflows where the model
benefits from the structured tool-use protocol (typed results, follow-up
prompts threaded back into chat, automatic citation tracking).

## Install

### Homebrew (recommended)

Via the Etsy Homebrew tap:

```bash
brew tap etsy/etsy git@github.com:etsy/homebrew-etsy.git   # one-time
brew install etsy/etsy/glean
```

Prerequisites:

- [Homebrew](https://brew.sh)
- [GitHub CLI](https://cli.github.com/), authenticated with `gh auth login`
  (the formula uses your `gh` token at install time to download release
  assets from the private tap repo)
- SSH access to `github.com/etsy` (needed for `brew tap`)

To upgrade later:

```bash
brew update && brew upgrade etsy/etsy/glean
```

### From source

```bash
git clone git@github.com:etsy/glean-cmd.git
cd glean-cmd
go build -o glean .
```

## Configure

Set your Glean instance URL via environment variable:

| Variable           | Description                                                            |
| ------------------ | ---------------------------------------------------------------------- |
| `GLEAN_SERVER_URL` | Your Glean backend URL, e.g. `https://acme-be.glean.com`. **Required.**|
| `GLEAN_INSTANCE`   | Fallback: `acme` expands to `https://acme-be.glean.com`.               |
| `GLEAN_API_TOKEN`  | Optional. If set, used directly as a bearer token (CI / scripting).    |

Then sign in:

```bash
glean login
```

This runs the OAuth 2.1 authorization-code + PKCE flow:

1. Discovers OAuth endpoints from `/.well-known/oauth-authorization-server`.
2. Performs RFC 7591 dynamic client registration (no Glean admin involvement).
3. Spins a temporary loopback HTTP server on `127.0.0.1:<random-port>`.
4. Opens your browser to authorize.
5. Persists the resulting access + refresh tokens to
   `$XDG_CONFIG_HOME/glean/<host>.json` (default `~/.config/glean/<host>.json`)
   with `0600` permissions.

Access tokens are refreshed automatically on subsequent commands.

Verify:

```bash
glean whoami
```

To sign out:

```bash
glean logout
```

If `GLEAN_API_TOKEN` is set, that token is used directly and OAuth is skipped.

## Usage

### Search

```bash
glean search "kafka consumer lag"
glean search --top 5 'owner:"jane.doe" updated:past_week onboarding'
glean search --app github "service-platform"
glean search --json "release notes" | jq '.results[].url'
```

Inline query filters: `owner:"name"`, `from:"name"`, `updated:past_week`,
`after:YYYY-MM-DD`, `before:YYYY-MM-DD`.

`--app NAME` restricts results to one datasource. Use `glean apps` to
list what's available on your instance (`github`, `jira`, `gdrive`,
`slack`, etc.).

### Chat

```bash
glean chat "what teams own the checkout service?"
glean chat -f prompt.md
echo "summarize the kafka runbook" | glean chat
```

Continue a conversation across invocations with `--session NAME`:

```bash
glean chat --session research "explain bullet points 1 and 2"
glean chat --session research "now expand on point 2"
glean chat --session research --new "start over"
```

The server-issued chat ID is persisted per-host at
`~/.config/glean/sessions/<host>/<name>.json`. Default output is
buffered plain text; pass `--stream` for token-by-token streaming.

### Read

```bash
glean read "https://docs.example.com/some-page"
glean read <glean-doc-id>
glean read URL1 URL2                          # batch
```

### People

```bash
glean people "jane doe"
glean people "platform sre"
glean people --top 20 "ml infra"
```

### Apps (datasource discovery)

```bash
glean apps
```

### Agent integration

```bash
glean claude-md            # print the block to review
glean claude-md --append   # append to ~/.claude/CLAUDE.md
```

### Global flags

| Flag      | Effect                                                    |
| --------- | --------------------------------------------------------- |
| `--json`  | Emit the raw API response as JSON.                        |
| `--debug` | Verbose stderr logging: HTTP (Authorization redacted), OAuth flow, streaming chunks. |

## Design

- Talks directly to Glean's Client REST API — no MCP transport layer, no
  daemon, no local index.
- All configuration via environment variables and the per-host token file. No
  hardcoded org-specific defaults; the binary is safe to share publicly.
- OAuth via standard discovery + dynamic client registration, so deploying to
  a new Glean instance requires nothing on the Glean side.
- Plain-text output by default for humans, `--json` for scripts and agents.

## License

TBD.
