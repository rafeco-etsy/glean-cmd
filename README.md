# glean-cmd

A small command-line client for [Glean](https://www.glean.com/), built for
agents and humans who want quick, scriptable access to the same operations
exposed by Glean's MCP server (search, chat, document lookup, people lookup) —
without having to speak MCP.

The binary is named `glean`.

## Status

Early. Today it ships `login`, `logout`, `whoami`, and `search`. `chat`,
`read`, and `people` (search) are next.

## Install

Build from source:

```bash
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
glean search --json "release notes" | jq '.results[].url'
```

Filters can be inlined in the query string. Common ones:

- `owner:"name"` — created by person
- `from:"name"` — updated/commented by person
- `updated:past_week`, `updated:today`
- `after:YYYY-MM-DD`, `before:YYYY-MM-DD`

Default output is human-readable; `--json` emits the raw API response.

### whoami

```bash
glean whoami
```

Validates your auth and prints the authenticated user.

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
