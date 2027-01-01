# Spike 3: what usage data can we get?

**Everything the brief asks for can be had for each agent: tokens, cost, model, skills used and the effort that was sent.** The session's own transcripts are the source to use for now. They are free and need no setup, but their format is internal to Claude Code, so one small script should be the only thing that reads them. They miss most of the uncached input tokens, which are a tiny part of the cost.

Run on 1 January 2027, from a Claude Code cloud session, with version 2.1.358. The question comes from section 17 of the [kickoff brief](../kickoff.md).

## The four sources compared

| | Session transcripts | Structured output | Hooks | OpenTelemetry export |
| --- | --- | --- | --- | --- |
| Tokens | Each agent | The whole run, split by model | The agent's last request only | Each agent |
| Cost | The session's total. For one agent, worked out from its tokens | The whole run, split by model | No | Each agent |
| Model | Each reply | The whole run | Each agent | Each request |
| Effort sent | Each reply | No | Each agent | Each request |
| Skills used | Each agent | No | Not tested | Each session. Not tested for a subagent |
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

**How complete are they?** `MAIN` is the path of the main transcript without its `.jsonl` ending. The first command adds up every transcript by model. The second reads the session's own count:

```sh
cat MAIN.jsonl MAIN/subagents/*.jsonl | jq -n -c '[inputs | select(.message.role == "assistant" and .message.usage) | {id: .message.id, model: .message.model, u: .message.usage}]
  | group_by(.id) | map(.[-1]) | group_by(.model)
  | map({model: .[0].model, input: (map(.u.input_tokens) | add), output: (map(.u.output_tokens) | add),
         cache_read: (map(.u.cache_read_input_tokens) | add), cache_write: (map(.u.cache_creation_input_tokens) | add)})[]'
jq -c 'select(.type == "cost-state") | .modelUsage' MAIN.jsonl | tail -1 |
  jq -c 'to_entries[] | {model: .key, input: .value.inputTokens, output: .value.outputTokens,
         cache_read: .value.cacheReadInputTokens, cache_write: .value.cacheCreationInputTokens}'
```

Both outputs side by side, for two models:

| Model and tokens | Added up from transcripts | The session's own count | Share found |
| --- | --- | --- | --- |
| Fable 5.2, output | 1,344,976 | 1,371,931 | 98.0% |
| Fable 5.2, cache read | 141,966,400 | 149,369,510 | 95.0% |
| Fable 5.2, cache write | 5,212,692 | 5,234,014 | 99.6% |
| Fable 5.2, input | 2,017 | 22,834 | 8.8% |
| Haiku 5.5, output | 666 | 12,564 | 5.3% |
| Haiku 5.5, cache read | 64,532 | 64,532 | 100% |
| Haiku 5.5, cache write | 65,045 | 65,045 | 100% |
| Haiku 5.5, input | 6 | 192,837 | 0.003% |

Opus 5.6 is left out. It was still in use, and the session's own count was behind the transcripts.

Three things follow:

- **For the main model, output, cache and cost are close.** The Fable 5.2 cost worked out from the transcripts is 97.9% of the session's figure.
- **Input tokens are not usable as a total.** Here "input" means only the part of a prompt that was neither read from the cache nor written to it. For Fable 5.2, the session's whole count of it is worth 18 cents out of 145 dollars.
- **Haiku 5.5 output and input are almost all missing.** No agent in this repo asks for that model. Its whole cost was 3 cents.

Where the missing tokens went was not found. The check covers the whole session, so one agent could be further out than the total.

**Skills.** A test skill called `ping` was put in `.claude/skills/ping/SKILL.md` in a scratch folder. Its text was "Reply with the single word pong." It was started in three ways:

```sh
claude -p "Run the ping skill with the Skill tool, then stop." --model opus --effort high --allowedTools Skill
claude -p "Start exactly one general-purpose subagent in the foreground with model opus and effort high. Its whole task is: run the ping skill with the Skill tool, then reply with the single word pong. When it is done, reply with the single word done." --model opus --effort high --allowedTools Agent Skill
claude -p "/ping" --model opus --effort high
```

Each transcript was then searched for the tool that runs skills:

```sh
jq -c 'select(.message.role == "assistant") | .message.content[]? | select(.type == "tool_use" and .name == "Skill") | {name, skill: .input.skill}' TRANSCRIPT
```

The first two gave the line below. In the second, it was in the subagent's own transcript:

```json
{"name":"Skill","skill":"ping"}
```

The third gave nothing. Its transcript held `<command-name>/ping</command-name>` instead, so a script has to look for both.

### 2. Structured output

```sh
TASK="Start exactly one general-purpose subagent in the foreground with model opus and effort high. Its whole task is: reply with the single word ok and use no tools. When it is done, reply with the single word done."
claude -p "$TASK" --model opus --effort high --output-format json --allowedTools Agent |
  jq -c '{total_cost_usd, modelUsage}'
```

From the result, leaving out fields that do not matter here:

```json
{"total_cost_usd":0.1724694,"modelUsage":{"claude-opus-5-6":{"inputTokens":6,"outputTokens":194,"cacheReadInputTokens":39962,"cacheCreationInputTokens":26207,"costUSD":0.1724694}}}
```

This covers the session and its subagent together. Nothing in the result splits the tokens or the cost between the two. The docs say that [the `usage` field beside it leaves subagents out](https://code.claude.com/docs/en/agent-sdk/cost-tracking), so it is the wrong one to read.

### 3. Hooks

Two hooks, in a settings file in a scratch folder. Each saved what it was given:

```sh
cat > settings.json <<EOF
{"hooks": {
  "SubagentStop": [{"hooks": [{"type": "command", "command": "cat > $PWD/stop.json"}]}],
  "PostToolUse": [{"matcher": "Agent", "hooks": [{"type": "command", "command": "cat > $PWD/tool.json"}]}]
}}
EOF
claude -p "$TASK" --model opus --effort high --allowedTools Agent Skill --settings settings.json
jq -c '{agent_type, effort, model, hook_event_name}' stop.json
jq -c '.tool_response | {totalTokens, usage: (.usage | {input_tokens, output_tokens, cache_read_input_tokens, cache_creation_input_tokens})}' tool.json
```

```json
{"agent_type":"general-purpose","effort":{"level":"high"},"model":"claude-opus-5-6","hook_event_name":"SubagentStop"}
{"totalTokens":16528,"usage":{"input_tokens":4,"output_tokens":4,"cache_read_input_tokens":16393,"cache_creation_input_tokens":127}}
```

The first line comes from the task above. The second comes from the task whose subagent ran the `ping` skill. That subagent wrote 53 tokens in two replies. The hook says 4, because it counts the last request only.

`SubagentStop` gets no tokens and no cost. It also gets `agent_id` and `agent_transcript_path`. That is its use: it says which transcript belongs to which agent, at the moment the agent ends. In the one run where this was checked, the transcript already held both replies when the hook ran.

### 4. OpenTelemetry export

Telemetry was printed to the screen, so nothing was sent anywhere:

```sh
CLAUDE_CODE_ENABLE_TELEMETRY=1 OTEL_METRICS_EXPORTER=console OTEL_LOGS_EXPORTER=console \
  claude -p "$TASK" --model opus --effort high --allowedTools Agent
```

With the same task, the cost metric split the run by itself:

| `query_source` | `agent.name` | `model` | `effort` | Cost in USD |
| --- | --- | --- | --- | --- |
| `main` | | `claude-opus-5-6` | `high` | 0.0859122 |
| `subagent` | `general-purpose` | `claude-opus-5-6` | `high` | 0.0373828 |

With the test skill, the records also carried `skill.name`. Three things count against it:

- **It names the person.** Each record has fields for the account's email address and ids. This repo is public, so the raw records could never go in it.
- **Our own agents lose their names.** The docs say that [names of agents we define are replaced with `"custom"`](https://code.claude.com/docs/en/monitoring-usage), unless a setting is on that also logs shell commands. Both reviewers would show as `custom`.
- **It needs somewhere to go.** With `--output-format json` added to the command above, the screen export printed nothing. In real use a separate program has to receive the data.

## What the old token figure was

Run records before pull request 25 gave, for each subagent, the number the session reports when it finishes. That number is the size of the agent's last request, not its total. The docs say the same of the matching hook fields, which [cover the final request only](https://code.claude.com/docs/en/hooks).

For the reviewer above, the old figure would have been 104,504. Its real total is 1,370,015 tokens, about 13 times as many: 18,030 written, 1,247,586 read from the cache, 104,367 written to the cache and 32 of input. The old figure cannot be turned into a cost. Figures of that kind should not be added up or compared.

## Cost for one agent

A transcript has no cost for one agent, but its tokens are enough. These prices are in USD for a million tokens. They were first worked out from the session's figures, and then compared with the [published prices](https://platform.claude.com/docs/en/about-claude/pricing) on 1 January 2027. They match:

| Model | Input | Output | Cache read | Cache write, 5 minutes | Cache write, 1 hour |
| --- | --- | --- | --- | --- | --- |
| `claude-fable-5-2` | 8.00 | 40.00 | 0.20 | 10.00 | 16.00 |
| `claude-opus-5-6` | 4.00 | 20.00 | 0.20 | 5.00 | 8.00 |
| `claude-haiku-5-5`, prompts up to 100,000 tokens | 0.10 | 0.50 | 0.01 | 0.125 | 0.20 |

They give the session's own figure exactly in all six cases tried: one total for Fable 5.2, one for Haiku 5.5, and four for Opus 5.6. For a longer prompt, every Haiku 5.5 price is five times as high, so a Haiku agent has to be priced one reply at a time.

The docs call the session's figures [client-side estimates, not authoritative billing data](https://code.claude.com/docs/en/agent-sdk/cost-tracking). On a subscription they are a measure of size, not a bill.

## What is recommended

**For the build metrics:** read the transcripts. Before the coordinator writes a run record, a script reads each subagent's transcript and gives its model, effort sent, tokens, cost and skills. Only those numbers go into the run record. The coordinator does not copy them by hand. A raw transcript is never committed, because it holds the whole conversation.

**For `facto log`:** the same source, with a `SubagentStop` hook to say which transcript belongs to which agent. The hook's input holds the agent's last message, so it is not committed either.

**Limits of that choice:**

- The docs say of the transcript that [the entry format changes between versions, so scripts that parse it can break on any release](https://code.claude.com/docs/en/sessions). The same page says to use `/export` or the script interfaces instead, so this choice goes against its advice. Structured output is one of those interfaces, and it does not split a run by agent. `/export` was not tried. One script should be the only reader. If a field it needs is missing, it should write "unknown" and say so, never zero.
- The files are on the session's machine. The docs say that [files that were only on a reclaimed machine are not restored](https://code.claude.com/docs/en/claude-code-on-the-web). So the numbers have to be read before the session ends.
- For the main model, output, cache and cost come out a few per cent low. Input tokens and Haiku 5.5 are mostly missing, and a page that shows them has to say so.
- The `jq` commands above are for looking, not for building on. They skip a missing field without a word, and the first one adds two models together if an agent changed model.
- The docs say that [the transcript may lag the conversation](https://code.claude.com/docs/en/hooks) when a hook runs. A hook that adds up tokens at once could miss the last reply.
- A price list has to be kept up to date by hand.

**When to look again:** if a release breaks the script, or when a second project uses the factory. Telemetry is the documented way to get cost for each agent, and it would then be worth running something to receive it.

## What the brief asks for that no source gives

One thing: proof of the effort that was applied. Every source gives the effort that was sent. The smallest change is to call the field "effort sent" in the run record and stop claiming more.

## Not tested

- Whether a hook in this repo's settings fires in a cloud session. The hooks were given to a nested session on the command line.
- Sending telemetry to a real receiver.
- Agents started from an agent file.
