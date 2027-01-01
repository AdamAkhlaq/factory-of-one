# Spike 2: do subagents run on the model and effort asked for?

**Yes for the model, as far as the session's own records show.** Every reply from every subagent came from the model that was asked for. **The effort level is recorded as sent with each request, and nothing in the reply confirms it was applied.**

Run on 31 December 2026, from a Claude Code cloud session. The question comes from section 17 of the [kickoff brief](../kickoff.md).

## Why it matters

When this was run, the model policy said that every agent runs on Fable 5.2 at `high` effort. Every run record before this spike says "unknown" for the model and effort a subagent really used, because nobody knew how to check. The next day the developer changed the model to Opus 5.6, so all the subagent evidence here comes from before that change.

## Where the proof comes from

The session keeps a transcript for each subagent it starts. It is a file on the session's machine with one JSON object on each line. Each line that holds a reply from the model has these fields:

| Field | What it holds | Where it comes from |
| --- | --- | --- |
| `message.model` | The model that answered | The reply itself. It sits beside the reply's id and its token counts |
| `requestedModel` | The model the session asked for | The session's own record of the request |
| `effort` | The effort level the session asked for | The session's own record of the request |

So `message.model` is what ran. `effort` is what was sent.

Two more fields are covered under "Limits". Only fields like these were read. The content of the transcripts was not.

## What was run

Two probes were started with the same one-line task. It needed no tools and no repo. It asked each probe to name its own model and effort.

| Probe | Asked for | Model in every reply | Effort sent | What the probe said about itself |
| --- | --- | --- | --- | --- |
| 1 | `fable`, `high` | `claude-fable-5-2` | `high` | "Claude Fable 5.2, unknown" |
| 2 | `haiku`, `low` | `claude-haiku-5-5` | `low` | "Claude Haiku 5.5, unknown" |

Probe 2 is the one exception to the model policy. The developer agreed to it before the build began, and [process.md](../process.md) records it.

The command, where `TRANSCRIPT` is the subagent's transcript file:

```sh
jq -r 'select(.message.role == "assistant" and .message.model)
  | [.requestedModel, .message.model, .effort] | @tsv' TRANSCRIPT | sort | uniq -c
```

Output for probe 1, then probe 2. The first number counts the lines, and one reply can fill more than one line:

```text
      3 claude-fable-5-2	claude-fable-5-2	high
      4 claude-haiku-5-5	claude-haiku-5-5	low
```

A probe's own statement is not proof, and the table shows why: both named their model correctly, and neither knew its effort.

### Every subagent so far

On 31 December the same command was run over every other subagent transcript the session still held: 38 subagents, which were 4 test writers and 34 reviewers. Together they hold 1,382 reply lines. Two of the reviewers were stopped early, and their lines are counted too.

Every one of those lines shows `claude-fable-5-2` asked for, `claude-fable-5-2` answering, and `high` effort sent. No reply came from another model.

### When the model changes part of the way through

The main session has a transcript too. On 1 January 2027 the developer switched its model, which gave a test that was not planned. This reads the main transcript in order, and counts each run of equal lines:

```sh
jq -r 'select(.message.role == "assistant" and .message.model)
  | [.requestedModel, .message.model, .effort] | @tsv' MAIN_TRANSCRIPT | uniq -c
```

```text
    387 claude-fable-5-2	claude-fable-5-2	high
      1 	<synthetic>	
    163 claude-fable-5-2	claude-fable-5-2	high
     10 claude-opus-5-6	claude-opus-5-6	high
```

The change shows at the first reply after the switch. The line marked `<synthetic>` is not a reply from a model: the same line is flagged as an API error and has no output tokens.

## What it means

- **The model can be confirmed.** The run record can hold the model that answered, and stop saying "unknown".
- **The effort can be recorded as sent, not as applied.** That is weaker, and the run record should say which one it holds.
- **Asking an agent what it is proves nothing.** It is right about its model and does not know its effort.
- **The aliases map as expected today.** `fable` gave `claude-fable-5-2`, and `haiku` gave `claude-haiku-5-5`.
- **A change of model part of the way through a run shows.** The model is recorded for each reply, and the switch in the main session was visible at once. No subagent changed model. A fallback that nobody asked for should show in the same way, but none happened, so that was not seen.

## What should change

1. The coordinator reads the model and the effort from each subagent's transcript before it writes the run record.
2. The run record gains a way to say "effort sent" apart from "effort used". That is a change to the record's format, so it belongs with the build-metrics work.
3. [process.md](../process.md) says that a subagent can confirm its own model. It should name the transcript as the source instead. That page is a protected path, so the change needs its own pull request.
4. Past run records stay as they are. This write-up covers only the transcripts the session still held, so it does not prove the model for every subagent they list.

## Limits

- **The transcript's format can change.** The Claude Code docs give its location, and say that ["the entry format is internal to Claude Code and changes between versions"](https://code.claude.com/docs/en/sessions). The field names here were found by looking, in version 2.1.358.
- **The proof does not outlive the session.** The transcripts are on the session's machine and go away with it. Anything worth keeping has to be copied into the run record at the time.
- **Agents started from an agent file were not tested.** The agent files in this repo do not load in a session that was already running, so every subagent here was started with the model and effort in the start call.
- **Whether a low effort changes how a model works was not measured.** The probes' task was too small to show it.
- **Nothing outside the transcript checks it.** That `message.model` comes from the reply is worked out from where it sits in the line, beside the reply's id and token counts. It is not documented.
- **Two more fields were seen.** `perTurnEffort` agrees with `effort` on every reply from a subagent, and is also the session's own record. `advisorModel` is unexplained. For probe 2 it named a model, `claude-opus-5-6`, that gave none of the probe's replies.

  ```sh
  jq -r 'select(.message.role == "assistant" and .message.model)
    | [.message.model, .effort, .perTurnEffort, .advisorModel] | @tsv' TRANSCRIPT | sort | uniq -c
  ```

  ```text
        3 claude-fable-5-2	high	high	claude-fable-5-2
        4 claude-haiku-5-5	low	low	claude-opus-5-6
  ```
