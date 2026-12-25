# 0201. claude's usage from modelUsage

From a live report of 2026-12-24 (ST5). It amends decision [140](0140-every-providers-input-count-holds-its-cache.md) for `claude`.

**`claude`'s tokens are read from `modelUsage`, every model's added
(2026-12-24).** The `claude` adapter read the result's `usage`, which
counts the session's last query alone. A worker that starts a
background task ends its first query, and the task's notification
resumes the session (the result's `origin.kind` `task-notification`,
its `result_index` above 0): the result's `usage` and `num_turns` are
then the resumed query's, a few hundred thousand input tokens, about a
thousand output tokens and one to four turns, where the session read
millions. `total_cost_usd` and `modelUsage` count the whole session,
each model's `costUSD` adding up to `total_cost_usd` on every live
`claude` result. Of 2,026 kept `claude` results to 2026-12-24, 323
had a `usage` short of `modelUsage`: 69 resumed by a notification, 34
whose session ran a second model (a subagent's), the rest a session
whose own model's calls `usage` leaves out (a compaction's); none had a
`usage` above it, and none lacked `modelUsage`. The cost was right
throughout; the tokens, and so `tokens_in`, `tokens_out`,
`tokens_cached` and `cost_estimated` (the scorecard's estimate beside
the reported cost), were low: worker run 564-2 recorded 331,414/1,136
tokens, its estimate $0.10 against $1.93 reported; `modelUsage` gives
3,261,874/25,017.

**The adapter adds every model's `inputTokens`,
`cacheCreationInputTokens` and `cacheReadInputTokens` (`InTokens`, the
last `CachedTokens`) and `outputTokens`**, as decision 140 adds `usage`'s
three; a result without `modelUsage`, or with one that counts no token,
is read from `usage` as before.
The estimate prices every token at the row's model, so a second
model's tokens (a subagent's on a cheaper model) are priced at the
persona's rate; its `costUSD` is in `total_cost_usd`, which the row
reports. **`num_turns` stays the last query's**: the JSON result holds
no whole-session count, and `modelUsage` none either. The whole count
would need `--output-format stream-json`, whose every query ends in
its own `result` event, and a reader of the stream for `Report` and
the fault; not built here.

**The rows already written are corrected by `daisy swarm metrics
--reprice`**, which reads each collected run's kept `<run>/stdout`
through the adapter (decision 140) and supersedes a row whose usage
cells differ. A run's `cost` line in `<run>/result` is not rewritten;
its `tokens` stay the last query's.
