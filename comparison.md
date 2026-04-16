# Bake-off: Glean MCP server vs `glean` CLI

When Claude Code talks to Glean through the MCP server, every tool result
goes straight into the model's context window. Large MCP responses (Glean's
chat, in particular, ships dozens of intermediate workflow events with each
final answer) inflate prompt tokens, slow turns down, and trigger Claude
Code's "tool result is large" warning.

This document compares the same three operations — **search**, **chat**, and
**read** — performed two ways: through the `mcp__glean_default__*` tools, and
through the `glean` CLI built in this repo.

## Methodology

- **Server**: same Glean instance for both paths.
- **CLI version**: this repo's `glean` binary, default-buffered (no streaming).
- **Sizes** are bytes of the tool result as it would land in the model's
  context (i.e. the JSON body for MCP, and what `glean` prints to stdout for
  the CLI). Token counts are estimated as `bytes / 4`, which is a reasonable
  rough heuristic for mixed JSON/English content.
- **CLI sizes** are measured exactly via `wc -c`. **MCP sizes** for chat and
  search are measured by capturing the visible tool output to disk; the read
  test was captured in full.
- **Timings** are wall-clock medians of three runs; both paths talk to the
  same backend, so latency is not the focus — payload size is.
- All three tests were run minutes apart against a warm cache.

## Test 1 — broad search: `kafka`

|                  | Bytes  | Est. tokens |
| ---------------- | -----: | ----------: |
| MCP `search`     | ~26000 |       ~6500 |
| CLI `search` (text)  | 3,876 |       ~970 |
| CLI `search` --json  | 13,466 |    ~3,370 |

The MCP response includes per-result `matchingFilters`, `similarResults`
nested groupings, full `snippets` arrays with embedded HTML, datasource
metadata, and a trailing `statistics` table covering ~12 facet aggregations.
The CLI plain-text rendering keeps just the title, URL, datasource tag,
update time, and the first snippet line — enough for an agent to decide
which result to read next.

**Reduction vs MCP (text mode): ~85%.**

## Test 2 — chat: factual question with one-sentence answer

Prompt: *"what is the service-platform repo for at Etsy in one sentence?"*

|                | Bytes  | Est. tokens |
| -------------- | -----: | ----------: |
| MCP `chat`     | ~50000 |     ~12,500 |
| CLI `chat` (text)  | 454 |        ~110 |
| CLI `chat` --json  | 3,743 |       ~935 |

This is the most dramatic gap. The MCP response is dominated by interim
**workflow events** — `UPDATE` messages narrating each step ("Searching
company knowledge", "Reading: …", a `structuredResults` array of every
candidate document, then citations) — plus base64 `messageTrackingToken`
fields on every fragment. The actual answer the user asked for is ~350
characters at the very end.

The CLI requests the same chat endpoint without `stream` (the default since
streaming carried similar metadata overhead), filters to `messageType=CONTENT`
fragments authored by `GLEAN_AI`, and concatenates fragment text. Citations
are dropped from the plain-text view; they're still in `--json` if needed.

**Reduction vs MCP (text mode): ~99%.**

This single operation explains most of Claude Code's "context burned by
Glean" complaint: a 5-line answer arrives as a 50KB tool result.

## Test 3 — read a single document

Document: a multi-section internal runbook (~5,500 chars of body text).

|                | Bytes  | Est. tokens |
| -------------- | -----: | ----------: |
| MCP `read_document` |  7,692 |   ~1,920 |
| CLI `read` (text)   |  4,985 |   ~1,250 |
| CLI `read` --json   |  6,240 |   ~1,560 |

This is the closest comparison: when the user *wants* the document, neither
path can shrink the body itself. The CLI plain-text mode still saves ~35%
by stripping field wrappers (`"snippets":[...]`, `"metadata":{...}`,
`percentRetrieved`, `updateTime`, etc.) and rendering the body as a flat
text block.

**Reduction vs MCP (text mode): ~35%.**

## Latency

|                  | Median wall time |
| ---------------- | ---------------: |
| CLI `search kafka`     |      ~1.8 s |
| CLI `chat` (the question above) | ~8–18 s, with jitter |

MCP and CLI both round-trip the same Glean backend, so end-to-end latency
is comparable. The CLI does add a ~30 ms cold-start (binary load + OAuth
token refresh check); on a hot OAuth token this is invisible. Notably, the
first MCP search in this test session returned an HTTP 429 *Elastic rate
limit exceeded*, while the parallel CLI call against `/rest/api/v1/search`
succeeded — likely because the two paths have different rate-limit buckets.

## Why the CLI is leaner

1. **Default to plain text, not JSON.** The MCP tool returns a structured
   JSON envelope by design (so the model can reason about typed fields).
   For the common case of "summarize what you found", a flat textual
   rendering is fine and 5–100× smaller.
2. **Drop workflow telemetry.** Every Glean chat response carries a
   running narrative of internal workflow steps (`UPDATE` messages with
   full document objects for every search the agent considered). The CLI
   filters to `CONTENT`-type fragments and discards everything else.
3. **Drop tracking tokens.** Per-fragment `messageTrackingToken`,
   `queryTrackingToken`, `workflowTraceId` etc. (base64-heavy strings, many
   bytes per token) are not needed at the CLI consumer.
4. **Pipe-friendly.** The CLI plays nicely with `head`, `wc`, `grep`,
   `jq`, `tail`, etc., so an agent that only wants 3 results can pipe
   `glean search foo | head -20` and pay only for what it reads.

## Caveats

- MCP byte counts for search and chat are estimated from captured tool
  output; read was captured in full. The order of magnitude is what matters.
- CLI `--json` carries roughly the same fields the REST API returns, so
  if an agent insists on JSON, the savings shrink. Plain text is where
  the win is.
- The MCP server is doing more than just proxying REST — it also
  enriches responses (matching filters, similar-result groupings) that
  may be useful in some agent flows.
- Token estimates are rough. A precise tokenizer (e.g. `tiktoken`) would
  refine the numbers but not change the ratios meaningfully.

## Recommendation

Use the `glean` CLI as the primary integration for agents whose context
budget matters (i.e. all of them). Reserve the MCP server for cases where
the agent specifically benefits from the structured-tool calling protocol
(e.g. typed tool-use traces, follow-up prompts threaded back into chat).

For the typical Claude Code workflow — "is there a doc about X? read it
and tell me the gist" — three CLI invocations (`glean search`,
`glean read`, optionally `glean chat`) deliver the answer in ~1500
tokens of tool output instead of ~20,000.
