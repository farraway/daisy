package provider

import "testing"

// The claim (section 9; decision 196): codex's adapter counts the member's tool
// calls, each item.completed event of a command_execution item, not one
// only started nor an agent message, reasoning or a file change, past a
// line that is no event; a stream with no event counts none (ok false);
// claude's and grok's adapters, whose one JSON result reports no call,
// are no Counter.
func TestCodexCountsCalls(t *testing.T) {
	stream := `not json
{"type":"thread.started","thread_id":"t"}
{"type":"item.started","item":{"type":"command_execution","command":"ls"}}
{"type":"item.completed","item":{"type":"command_execution","command":"ls","aggregated_output":"a"}}
{"type":"item.completed","item":{"type":"agent_message","text":"ok"}}
{"type":"item.completed","item":{"type":"reasoning","text":"hm"}}
{"type":"item.completed","item":{"type":"file_change"}}
{"type":"item.completed","item":{"type":"command_execution","command":"cat x","aggregated_output":"b"}}
{"type":"item.started","item":{"type":"command_execution","command":"sleep 9"}}
{"type":"turn.completed","usage":{"input_tokens":10,"cached_input_tokens":5,"output_tokens":1}}
`
	c, ok := Providers["openai"].Adapter.(Counter)
	if !ok {
		t.Fatal("codex's adapter is no Counter")
	}
	if n, ok := c.Calls([]byte(stream)); n != 2 || !ok {
		t.Errorf("Calls = %d, %v; want 2, true", n, ok)
	}
	for _, out := range []string{"", "no events\n"} {
		if n, ok := c.Calls([]byte(out)); n != 0 || ok {
			t.Errorf("Calls(%q) = %d, %v; want 0, false", out, n, ok)
		}
	}
	for _, name := range []string{"anthropic", "xai"} {
		if _, ok := Providers[name].Adapter.(Counter); ok {
			t.Errorf("%s's adapter counts calls", name)
		}
	}
}
