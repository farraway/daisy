package provider

import "testing"

// claude's result counts the whole session in modelUsage and
// total_cost_usd, and its last query alone in usage and num_turns. The
// fixtures are live results (2026-12-23..24), their text and ids
// replaced, their numbers kept: a worker resumed by a background task's
// notification (result_index 1), an architect whose session ran two
// models, and one whose usage leaves out tokens of the same model. The
// input and output are modelUsage's, every model's added; the turns
// num_turns, the last query's. A result whose modelUsage is absent,
// empty or all zero is read from usage, and a cut one reports nothing.
func TestClaudeReportWholeSession(t *testing.T) {
	claude := Providers["anthropic"].Adapter
	for _, tc := range []struct {
		name, stdout string
		want         Report
	}{
		{"resumed by a task notification",
			`{"type":"result","subtype":"success","is_error":false,"num_turns":3,"result":"Done.","session_id":"s","total_cost_usd":1.933136,` +
				`"usage":{"input_tokens":8,"cache_creation_input_tokens":1874,"cache_read_input_tokens":329532,"output_tokens":1136,"output_tokens_details":{"thinking_tokens":17},` +
				`"iterations":[{"input_tokens":2,"output_tokens":673,"cache_read_input_tokens":110252,"cache_creation_input_tokens":1039,"type":"message"}]},` +
				`"modelUsage":{"claude-opus-5-5":{"inputTokens":78,"outputTokens":25017,"cacheReadInputTokens":3161780,"cacheCreationInputTokens":100016,"webSearchRequests":0,"costUSD":1.933136,"contextWindow":1000000,"thinkingTokens":3907}},` +
				`"origin":{"kind":"task-notification"},"result_index":1}`,
			Report{Known: true, CostKnown: true, CostUSD: 1.933136, InTokens: 78 + 3161780 + 100016, CachedKnown: true, CachedTokens: 3161780, OutTokens: 25017, Turns: 3}},
		{"two models",
			`{"type":"result","is_error":false,"num_turns":28,"result":"Done.","total_cost_usd":1.4377448000000004,` +
				`"usage":{"input_tokens":54,"cache_creation_input_tokens":87985,"cache_read_input_tokens":1786504,"output_tokens":17518},` +
				`"modelUsage":{"claude-opus-5-5":{"inputTokens":54,"outputTokens":17518,"cacheReadInputTokens":1786504,"cacheCreationInputTokens":87985,"costUSD":1.4117568000000005},` +
				`"claude-haiku-5-5":{"inputTokens":32825,"outputTokens":5411,"cacheReadInputTokens":0,"cacheCreationInputTokens":0,"costUSD":0.025988}},"result_index":0}`,
			Report{Known: true, CostKnown: true, CostUSD: 1.4377448000000004, InTokens: 54 + 1786504 + 87985 + 32825, CachedKnown: true, CachedTokens: 1786504, OutTokens: 17518 + 5411, Turns: 28}},
		{"one model, usage short",
			`{"type":"result","is_error":false,"num_turns":49,"result":"Done.","total_cost_usd":1.9840826000000003,` +
				`"usage":{"input_tokens":78,"cache_creation_input_tokens":243697,"cache_read_input_tokens":3561763,"output_tokens":51929},` +
				`"modelUsage":{"claude-fable-5-2":{"inputTokens":5726,"outputTokens":62529,"cacheReadInputTokens":3725526,"cacheCreationInputTokens":243697,"costUSD":1.9840826000000003}},"result_index":0}`,
			Report{Known: true, CostKnown: true, CostUSD: 1.9840826000000003, InTokens: 5726 + 3725526 + 243697, CachedKnown: true, CachedTokens: 3725526, OutTokens: 62529, Turns: 49}},
		{"no modelUsage",
			`{"type":"result","is_error":false,"num_turns":2,"total_cost_usd":0.5,"usage":{"input_tokens":3,"cache_read_input_tokens":40,"output_tokens":5}}`,
			Report{Known: true, CostKnown: true, CostUSD: 0.5, InTokens: 43, CachedKnown: true, CachedTokens: 40, OutTokens: 5, Turns: 2}},
		{"empty modelUsage",
			`{"type":"result","is_error":true,"num_turns":1,"total_cost_usd":0,"usage":{"input_tokens":3,"output_tokens":5},"modelUsage":{}}`,
			Report{Known: true, CostKnown: true, InTokens: 3, CachedKnown: true, OutTokens: 5, Turns: 1}},
		{"zero modelUsage",
			`{"type":"result","is_error":true,"num_turns":1,"total_cost_usd":0,"usage":{"input_tokens":3,"output_tokens":5},"modelUsage":{"claude-opus-5-5":{"inputTokens":0,"outputTokens":0}}}`,
			Report{Known: true, CostKnown: true, InTokens: 3, CachedKnown: true, OutTokens: 5, Turns: 1}},
		{"cut short",
			`{"type":"result","is_error":false,"num_turns":2,"total_cost_usd":0.5,"usage":{"input_tokens":3},"modelUsage":{"claude-opus-5-5":{"inputTok`,
			Report{}},
	} {
		if got := claude.Report([]byte(tc.stdout)); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
