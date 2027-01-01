# Spike 3: what usage data can we get?

**Everything the brief asks for can be had for each agent: tokens, cost, model, skills used and the effort that was sent.** The session's own transcripts are the source to use for now. They are free and need no setup, but their format is internal to Claude Code, so one small script should be the only thing that reads them.

Run on 1 January 2027, from a Claude Code cloud session, with version 2.1.358. The question comes from section 17 of the [kickoff brief](../kickoff.md).

## The four sources compared

| | Session transcripts | Structured output | Hooks | OpenTelemetry export |
| --- | --- | --- | --- | --- |
| Tokens | Each agent | The whole run, split by model | No | Each agent |
| Cost | The session's total. For one agent, worked out from its tokens | The whole run, split by model | No | Each agent |
| Model | Each reply | The whole run | Each agent | Each request |
| Effort sent | Each reply | No | Each agent | Each request |
| Skills used | Yes | No | Not tested | Yes |
| Works in a session that is already running | Yes | No, only for a run started with `claude -p` | Not tested | No, it is set when a session starts |
| Needs setup | No | No | A hook in the settings | A place to receive the data |
| Documented | The location is, the format is not | Yes | Yes | Yes |

Effort is what was sent with each request. [Spike 2](02-model-and-effort.md) explains why that does not prove it was applied.

## What was run

Field names and numbers were read, never message content. Identifiers are left out of the output below.

### 1. Session transcripts

Each subagent has its own transcript file. One reply can fill more than one line and repeats its token counts on each, so each reply is counted once by its id:

```sh
jq -s -c '[.[] | select(.message.role == "assistant" and .message.usage) | {id: .message.id, model: .message.model, effort, u: .message.usage}]
  | group_by(.id) | map(.[-1])
  | {model: (map(.model) | unique), effort_sent: (map(.effort) | unique), replies: length,
     input: (map(.u.input_tokens) | add), output: (map(.u.output_tokens) | add),
     cache_read: (map(.u.cache_read_input_tokens) | add),
     cache_write_5m: (map(.u.cache_creation.ephemeral_5m_input_tokens) | add),
     cache_write_1h: (map(.u.cache_creation.ephemeral_1h_input_tokens) | add)}' TRANSCRIPT
```

For Reviewer A in round one of pull request 25:

```json
{"model":["claude-fable-5-2"],"effort_sent":["high"],"replies":16,"input":32,"output":18030,"cache_read":1247586,"cache_write_5m":104367,"cache_write_1h":0}
```

The main transcript also holds the session's running cost, split by model, on lines of the type `cost-state`.

**How complete are they?** The Fable 5.2 tokens in the main transcript and all the subagent transcripts were added up, and compared with the session's own count for that model:

| Tokens | Added up from transcripts | The session's own count | Share found |
| --- | --- | --- | --- |
| Output | 1,344,976 | 1,371,931 | 98.0% |
| Cache read | 141,966,400 | 149,369,510 | 95.0% |
| Cache write | 5,212,692 | 5,234,014 | 99.6% |

So a total from the transcripts is a little low. Where the rest went was not found.

**Skills.** A test skill was run in a scratch folder. The transcript recorded the use by name:

```json
{"name":"Skill","skill":"ping"}
```

### 2. Structured output

```sh
claude -p "TASK" --model opus --effort high --output-format json
```

The task told the session to start one subagent. From the result:

```json
{"total_cost_usd":0.1724694,"modelUsage":{"claude-opus-5-6":{"inputTokens":6,"outputTokens":194,"cacheReadInputTokens":39962,"cacheCreationInputTokens":26207,"costUSD":0.1724694}}}
```

This covers the session and its subagent together. Nothing in the result splits the tokens or the cost between the two. The docs say that [the `usage` field beside it leaves subagents out](https://code.claude.com/docs/en/agent-sdk/cost-tracking), so it is the wrong one to read.

### 3. Hooks

A hook on `SubagentStop`, in a scratch folder, saved what it was given. The fields that matter here:

```json
{"agent_type":"general-purpose","effort":{"level":"high"},"model":"claude-opus-5-6","hook_event_name":"SubagentStop"}
```

It also gets `agent_id` and `agent_transcript_path`. It gets no tokens and no cost. Its use is different: it says which transcript belongs to which agent, at the moment the agent ends.

### 4. OpenTelemetry export

Telemetry was printed to the screen, so nothing was sent anywhere:

```sh
CLAUDE_CODE_ENABLE_TELEMETRY=1 OTEL_METRICS_EXPORTER=console OTEL_LOGS_EXPORTER=console \
  claude -p "TASK" --model opus --effort high
```

With the same task, the cost metric split the run by itself:

| `query_source` | `agent.name` | `model` | `effort` | Cost in USD |
| --- | --- | --- | --- | --- |
| `main` | | `claude-opus-5-6` | `high` | 0.0859122 |
| `subagent` | `general-purpose` | `claude-opus-5-6` | `high` | 0.0373828 |

With the test skill, the records also carried `skill.name`. Three things count against it:

- **It names the person.** Each record has fields for the account's email address and ids. This repo is public, so the raw records could never go in it.
- **Our own agents lose their names.** The docs say that [names of agents we define are replaced with `"custom"`](https://code.claude.com/docs/en/monitoring-usage), unless a setting is on that also logs shell commands. Both reviewers would show as `custom`.
- **It needs somewhere to go.** With JSON output switched on, the screen export printed nothing. In real use a separate program has to receive the data.

## What the old token figure was

Run records before pull request 25 gave, for each subagent, the number the session reports when it finishes. That number is the size of the agent's last request, not its total. The docs say the same of the matching hook fields, which [cover the final request only](https://code.claude.com/docs/en/hooks).

For the reviewer above, the old figure would have been 104,504. It wrote 18,030 tokens and read 1,247,586 from the cache. The old figure is neither, and it cannot be turned into a cost. Figures of that kind should not be added up or compared.

## Cost for one agent

A transcript has no cost for one agent, but its tokens are enough. These prices, in USD for a million tokens, were worked out from figures the session gave, not looked up:

| Model | Input | Output | Cache read | Cache write, 5 minutes | Cache write, 1 hour |
| --- | --- | --- | --- | --- | --- |
| `claude-fable-5-2` | 8.00 | 40.00 | 0.20 | 10.00 | 16.00 |
| `claude-opus-5-6` | 4.00 | 20.00 | 0.20 | 5.00 | 8.00 |
| `claude-haiku-5-5` | 0.10 | 0.50 | 0.01 | 0.125 | 0.20 |

They give the session's own figure exactly in all six cases tried: one total for Fable 5.2, one for Haiku 5.5, and four for Opus 5.6. Check them against the published prices before relying on them.

The docs call the session's figures [client-side estimates, not authoritative billing data](https://code.claude.com/docs/en/agent-sdk/cost-tracking). On a subscription they are a measure of size, not a bill.

## What is recommended

**For the build metrics:** read the transcripts. Before the coordinator writes a run record, a script reads each subagent's transcript and gives its model, effort sent, tokens, cost and skills. Only those numbers go into the run record. The coordinator does not copy them by hand.

**For `facto log`:** the same source, with a `SubagentStop` hook to say which transcript belongs to which agent.

**Limits of that choice:**

- The docs say of the transcript that [the entry format changes between versions, so scripts that parse it can break on any release](https://code.claude.com/docs/en/sessions). One script should be the only reader. If a field it needs is missing, it should write "unknown" and say so, never zero.
- The files are on the session's machine. The docs say that [files that were only on a reclaimed machine are not restored](https://code.claude.com/docs/en/claude-code-on-the-web). So the numbers have to be read before the session ends.
- Totals come out a few per cent low.
- A price list has to be kept up to date by hand.

**When to look again:** if a release breaks the script, or when a second project uses the factory. Telemetry is the documented way to get cost for each agent, and it would then be worth running something to receive it.

## What the brief asks for that no source gives

One thing: proof of the effort that was applied. Every source gives the effort that was sent. The smallest change is to call the field "effort sent" in the run record and stop claiming more.

## Not tested

- Whether a hook in this repo's settings fires in a cloud session. The hooks were given to a nested session on the command line.
- Sending telemetry to a real receiver.
- Agents started from an agent file.
