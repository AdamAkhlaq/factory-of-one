# Spikes

A spike is a small experiment with a written result: the commands, the output and what it means for the design. The six spikes come from section 17 of the [kickoff brief](../kickoff.md).

| # | Question | Result |
| --- | --- | --- |
| 1 | [Can a cloud session mark a commit as passed?](01-commit-status.md) | No. The session's proxy refuses the request |
| 2 | [Do subagents really run on the model and effort asked for?](02-model-and-effort.md) | Yes for the model. The effort is recorded as sent, not as applied |
| 3 | [What usage data can we get?](03-usage-data.md) | Tokens, cost, model, skills and the effort sent, for each agent. The transcripts are the source to use for now |
| 4 | [Can a separate session do the review?](04-separate-session.md) | Yes, but GitHub cannot tell it apart from the session that built the change. Steps to set up a trigger are included |
| 5 | [How fast is CI?](05-ci-speed.md) | A median of 19.5 seconds with a warm cache and 28 with a cold one. The budget of 30 holds for now. The saved cache is never refreshed, so warm runs will get slower |
| 6 | [How should low-risk pull requests merge without the developer?](06-merge-automation.md) | A proposal: one workflow on `main` that checks every gate and merges one exact commit. Nothing is built |
