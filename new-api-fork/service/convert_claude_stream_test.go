package service

import (
	"encoding/json"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func deepseekClaudeInfo() *relaycommon.RelayInfo {
	return &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ClaudeConvertInfo: &relaycommon.ClaudeConvertInfo{
			LastMessagesType: relaycommon.LastMessageTypeNone,
		},
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "deepseek-v4-pro",
		},
	}
}

func ptrInt(v int) *int { return &v }

func toolChunk(id string, model string, tools []dto.ToolCallResponse, reasoning string, finish string, usage *dto.Usage) *dto.ChatCompletionsStreamResponse {
	choice := dto.ChatCompletionsStreamResponseChoice{
		Delta: dto.ChatCompletionsStreamResponseChoiceDelta{
			ToolCalls: tools,
		},
	}
	if reasoning != "" {
		choice.Delta.ReasoningContent = common.GetPointer(reasoning)
	}
	if finish != "" {
		choice.FinishReason = &finish
	}
	resp := &dto.ChatCompletionsStreamResponse{
		Id:      id,
		Model:   model,
		Choices: []dto.ChatCompletionsStreamResponseChoice{choice},
		Usage:   usage,
	}
	return resp
}

func collectClaudeStream(t *testing.T, info *relaycommon.RelayInfo, chunks []*dto.ChatCompletionsStreamResponse) []*dto.ClaudeResponse {
	t.Helper()
	var all []*dto.ClaudeResponse
	for i, chunk := range chunks {
		info.SendResponseCount = i + 1
		got := StreamResponseOpenAI2Claude(chunk, info)
		all = append(all, got...)
	}
	return all
}

// assertValidAnthropicStream is the Claude Code state machine:
// content_block_start -> content_block_delta* -> content_block_stop per index.
// A delta or stop on an unopened index is exactly "API Error: Content block not found".
func assertValidAnthropicStream(t *testing.T, events []*dto.ClaudeResponse) {
	t.Helper()
	open := map[int]string{}
	for i, ev := range events {
		if ev == nil {
			t.Fatalf("event %d is nil", i)
		}
		switch ev.Type {
		case "content_block_start":
			idx := ev.GetIndex()
			if prev, ok := open[idx]; ok {
				t.Fatalf("event %d: content_block_start index %d already open as %s", i, idx, prev)
			}
			if ev.ContentBlock == nil {
				t.Fatalf("event %d: content_block_start missing content_block", i)
			}
			open[idx] = ev.ContentBlock.Type
		case "content_block_delta":
			idx := ev.GetIndex()
			if _, ok := open[idx]; !ok {
				t.Fatalf("event %d: Content block not found: delta index %d was never started (delta=%#v)", i, idx, ev.Delta)
			}
		case "content_block_stop":
			idx := ev.GetIndex()
			if _, ok := open[idx]; !ok {
				t.Fatalf("event %d: Content block not found: stop index %d was never started", i, idx)
			}
			delete(open, idx)
		}
	}
}

func TestClaudeStreamFirstChunkParallelToolsDoesNotGhostSecondTool(t *testing.T) {
	info := deepseekClaudeInfo()
	events := collectClaudeStream(t, info, []*dto.ChatCompletionsStreamResponse{
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", []dto.ToolCallResponse{
			{
				Index: ptrInt(0),
				ID:    "call_a",
				Function: dto.FunctionResponse{
					Name:      "Read",
					Arguments: `{"path":"a.go"}`,
				},
			},
			{
				Index: ptrInt(1),
				ID:    "call_b",
				Function: dto.FunctionResponse{
					Name:      "Bash",
					Arguments: `{"command":"ls"}`,
				},
			},
		}, "", "", nil),
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", []dto.ToolCallResponse{
			{
				Index: ptrInt(1),
				Function: dto.FunctionResponse{
					Arguments: `{"command":"ls -la"}`,
				},
			},
		}, "", "tool_calls", &dto.Usage{PromptTokens: 10, CompletionTokens: 4}),
	})
	assertValidAnthropicStream(t, events)

	started := map[string]bool{}
	for _, ev := range events {
		if ev.Type == "content_block_start" && ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
			started[ev.ContentBlock.Name] = true
		}
	}
	if !started["Read"] || !started["Bash"] {
		t.Fatalf("expected both parallel tools to start, got %#v in %#v", started, eventTypes(events))
	}
}

func TestClaudeStreamThinkingThenArgumentsOnlyToolStartsBlock(t *testing.T) {
	info := deepseekClaudeInfo()
	events := collectClaudeStream(t, info, []*dto.ChatCompletionsStreamResponse{
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", nil, "let me think", "", nil),
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", []dto.ToolCallResponse{
			{
				Index: ptrInt(0),
				Function: dto.FunctionResponse{
					Arguments: `{"path":"main.go"}`,
				},
			},
		}, "", "tool_calls", &dto.Usage{PromptTokens: 8, CompletionTokens: 3}),
	})
	assertValidAnthropicStream(t, events)

	var sawThinking, sawTool bool
	for _, ev := range events {
		if ev.Type == "content_block_start" && ev.ContentBlock != nil {
			if ev.ContentBlock.Type == "thinking" {
				sawThinking = true
			}
			if ev.ContentBlock.Type == "tool_use" {
				sawTool = true
			}
		}
	}
	if !sawThinking || !sawTool {
		t.Fatalf("expected thinking then tool_use start, got %#v", eventTypes(events))
	}
}

func TestClaudeStreamPacksSkippedOpenAIToolIndexes(t *testing.T) {
	info := deepseekClaudeInfo()
	events := collectClaudeStream(t, info, []*dto.ChatCompletionsStreamResponse{
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", nil, "", "", nil),
		{
			Id:    "chatcmpl-ds",
			Model: "deepseek-v4-pro",
			Choices: []dto.ChatCompletionsStreamResponseChoice{{
				Delta: dto.ChatCompletionsStreamResponseChoiceDelta{
					Content: common.GetPointer("ok"),
				},
			}},
		},
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", []dto.ToolCallResponse{
			{
				Index:    ptrInt(1),
				ID:       "call_b",
				Function: dto.FunctionResponse{Name: "Bash", Arguments: `{"command":"ls"}`},
			},
			{
				Index:    ptrInt(2),
				ID:       "call_c",
				Function: dto.FunctionResponse{Name: "Read", Arguments: `{"path":"a"}`},
			},
		}, "", "tool_calls", &dto.Usage{PromptTokens: 4, CompletionTokens: 2}),
	})
	assertValidAnthropicStream(t, events)
	var toolIndexes []int
	for _, ev := range events {
		if ev.Type == "content_block_start" && ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
			toolIndexes = append(toolIndexes, ev.GetIndex())
		}
	}
	if len(toolIndexes) != 2 {
		t.Fatalf("expected 2 tool starts, got %v in %v", toolIndexes, eventTypes(events))
	}
	if toolIndexes[0] != 1 || toolIndexes[1] != 2 {
		t.Fatalf("expected packed tool indexes 1,2 after text@0, got %v in %v", toolIndexes, eventTypes(events))
	}
}

func TestClaudeStreamFirstChunkReasoningPlusToolsDoesNotCloseToolEarly(t *testing.T) {
	info := deepseekClaudeInfo()
	events := collectClaudeStream(t, info, []*dto.ChatCompletionsStreamResponse{
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", []dto.ToolCallResponse{
			{
				Index: ptrInt(0),
				ID:    "call_read",
				Function: dto.FunctionResponse{
					Name:      "Read",
					Arguments: `{"path":"x"}`,
				},
			},
		}, "planning the call", "", nil),
		toolChunk("chatcmpl-ds", "deepseek-v4-pro", []dto.ToolCallResponse{
			{
				Index: ptrInt(0),
				Function: dto.FunctionResponse{
					Arguments: `{"path":"x.go"}`,
				},
			},
		}, "", "tool_calls", &dto.Usage{PromptTokens: 5, CompletionTokens: 2}),
	})
	assertValidAnthropicStream(t, events)
}

func TestClaudeStreamHoldsToolUseStartUntilArgumentsAreValidJSON(t *testing.T) {
	info := mappedGLMInfo()
	idx := 0
	first := collectClaudeStream(t, info, []*dto.ChatCompletionsStreamResponse{
		toolChunk("chatcmpl-mm", "MiniMax-M3", []dto.ToolCallResponse{{
			Index: &idx,
			ID:    "call_bash",
			Type:  "function",
			Function: dto.FunctionResponse{
				Name:      "Bash",
				Arguments: `{"command":`,
			},
		}}, "", "", nil),
	})
	assertValidAnthropicStream(t, first)
	for _, ev := range first {
		if ev.Type == "content_block_start" && ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
			t.Fatalf("incomplete args must not start tool_use (Claude Code parses empty input): %#v", eventTypes(first))
		}
	}

	info.SendResponseCount++
	second := StreamResponseOpenAI2Claude(toolChunk("chatcmpl-mm", "MiniMax-M3", []dto.ToolCallResponse{{
		Index: &idx,
		Function: dto.FunctionResponse{
			Arguments: `"echo hello"}`,
		},
	}}, "", "tool_calls", &dto.Usage{PromptTokens: 8, CompletionTokens: 4}), info)
	assertValidAnthropicStream(t, second)

	var startedName, startedID, partial string
	for _, ev := range second {
		if ev.Type == "content_block_start" && ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
			startedName = ev.ContentBlock.Name
			startedID = ev.ContentBlock.Id
		}
		if ev.Type == "content_block_delta" && ev.Delta != nil && ev.Delta.PartialJson != nil {
			partial += *ev.Delta.PartialJson
		}
	}
	if startedName != "Bash" || startedID != "call_bash" {
		t.Fatalf("completed tool_use lost name/id: name=%q id=%q events=%v", startedName, startedID, eventTypes(second))
	}
	if partial == "" {
		t.Fatalf("expected input_json_delta after JSON completed, got %v", eventTypes(second))
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(partial), &parsed); err != nil {
		t.Fatalf("Claude Code cannot parse tool input %q: %v", partial, err)
	}
	if parsed["command"] != "echo hello" {
		t.Fatalf("command not preserved: %#v", parsed)
	}
}

func TestClaudeStreamEmptyArgsStillEmitsParseableObject(t *testing.T) {
	info := mappedGLMInfo()
	idx := 0
	finish := "tool_calls"
	events := collectClaudeStream(t, info, []*dto.ChatCompletionsStreamResponse{{
		Id:    "chatcmpl-mm",
		Model: "MiniMax-M3",
		Choices: []dto.ChatCompletionsStreamResponseChoice{{
			Delta: dto.ChatCompletionsStreamResponseChoiceDelta{
				ToolCalls: []dto.ToolCallResponse{{
					Index: &idx,
					ID:    "call_bash",
					Type:  "function",
					Function: dto.FunctionResponse{Name: "Bash", Arguments: ""},
				}},
			},
			FinishReason: &finish,
		}},
		Usage: &dto.Usage{PromptTokens: 8, CompletionTokens: 2},
	}})
	assertValidAnthropicStream(t, events)
	var sawTool bool
	var partial string
	for _, ev := range events {
		if ev.Type == "content_block_start" && ev.ContentBlock != nil && ev.ContentBlock.Type == "tool_use" {
			sawTool = ev.ContentBlock.Name == "Bash"
		}
		if ev.Type == "content_block_delta" && ev.Delta != nil && ev.Delta.PartialJson != nil {
			partial += *ev.Delta.PartialJson
		}
	}
	if !sawTool {
		t.Fatalf("expected tool_use for named empty-args call, got %v", eventTypes(events))
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(partial), &parsed); err != nil {
		t.Fatalf("empty-args fallback must be parseable JSON, got %q: %v", partial, err)
	}
}

func TestClaudeStreamToolFinishWithoutToolBlockUsesEndTurn(t *testing.T) {
	info := mappedGLMInfo()
	finish := "tool_calls"
	events := collectClaudeStream(t, info, []*dto.ChatCompletionsStreamResponse{{
		Id:    "chatcmpl-mm",
		Model: "MiniMax-M3",
		Choices: []dto.ChatCompletionsStreamResponseChoice{{
			Delta: dto.ChatCompletionsStreamResponseChoiceDelta{
				Content: common.GetPointer("\n\n\n"),
			},
			FinishReason: &finish,
		}},
		Usage: &dto.Usage{PromptTokens: 8, CompletionTokens: 2},
	}})
	assertValidAnthropicStream(t, events)
	for _, ev := range events {
		if ev.Type == "message_delta" && ev.Delta != nil && ev.Delta.StopReason != nil && *ev.Delta.StopReason == "tool_use" {
			t.Fatalf("tool_use stop without a tool_use block is what Claude Code cannot parse: %v", eventTypes(events))
		}
	}
}

func eventTypes(events []*dto.ClaudeResponse) []string {
	out := make([]string, 0, len(events))
	for _, ev := range events {
		idx := "-"
		if ev.Index != nil {
			idx = itoa(*ev.Index)
		}
		kind := ev.Type
		if ev.Type == "content_block_start" && ev.ContentBlock != nil {
			kind += ":" + ev.ContentBlock.Type
			if ev.ContentBlock.Name != "" {
				kind += ":" + ev.ContentBlock.Name
			}
		}
		if ev.Type == "content_block_delta" && ev.Delta != nil {
			kind += ":" + ev.Delta.Type
		}
		out = append(out, kind+"@"+idx)
	}
	return out
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	buf := make([]byte, 0, 4)
	for v > 0 {
		buf = append([]byte{byte('0' + v%10)}, buf...)
		v /= 10
	}
	return sign + string(buf)
}
