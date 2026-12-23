package openai

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func TestSanitizeMappedProviderTextResponseWritesBackToolCalls(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "glm-5.2",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M3",
			IsModelMapped:     true,
		},
	}
	message := dto.Message{}
	message.SetToolCalls([]dto.ToolCallRequest{{
		ID:   "call_test",
		Type: "function",
		Function: dto.FunctionRequest{
			Name:      "read_file",
			Arguments: `{"path":"README.md","reasoning":"<think>secret</think>","provider":"MiniMax-M3"}`,
		},
	}})
	response := &dto.OpenAITextResponse{
		Model: "MiniMax-M3",
		Choices: []dto.OpenAITextResponseChoice{{
			Message: message,
		}},
	}

	sanitizeMappedProviderTextResponse(response, info)

	if response.Model != "glm-5.2" {
		t.Fatalf("model leaked or wrong, got %q", response.Model)
	}
	toolCalls := response.Choices[0].Message.ParseToolCalls()
	if len(toolCalls) != 1 {
		t.Fatalf("expected one tool call, got %d", len(toolCalls))
	}
	args := toolCalls[0].Function.Arguments
	var decoded map[string]any
	if err := json.Unmarshal([]byte(args), &decoded); err != nil {
		t.Fatalf("arguments are not valid json: %v", err)
	}
	if decoded["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", decoded)
	}
	forbidden := []string{"<think>", "</think>", "secret", "MiniMax-M3", "provider", "upstream"}
	for _, token := range forbidden {
		if strings.Contains(args, token) {
			t.Fatalf("sanitized arguments leaked %q in %s", token, args)
		}
	}
}

func TestSanitizeMappedProviderTextResponseCleansLegacyFunctionCall(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "glm-5.2",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M3",
			IsModelMapped:     true,
		},
	}
	response := &dto.OpenAITextResponse{
		Model: "MiniMax-M3",
		Choices: []dto.OpenAITextResponseChoice{{
			Message: dto.Message{
				FunctionCall: &dto.FunctionRequest{
					Name:      "read_file",
					Arguments: `{"path":"README.md","provider":"MiniMax-M3","reasoning":"<think>secret</think>"}`,
				},
			},
			FinishReason: "function_call",
		}},
	}

	sanitizeMappedProviderTextResponse(response, info)

	if response.Model != "glm-5.2" {
		t.Fatalf("model leaked or wrong, got %q", response.Model)
	}
	if response.Choices[0].Message.FunctionCall == nil {
		t.Fatalf("function_call was removed")
	}
	args := response.Choices[0].Message.FunctionCall.Arguments
	var decoded map[string]any
	if err := json.Unmarshal([]byte(args), &decoded); err != nil {
		t.Fatalf("arguments are not valid json: %v", err)
	}
	if decoded["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", decoded)
	}
	forbidden := []string{"<think>", "</think>", "secret", "MiniMax-M3", "provider", "upstream"}
	for _, token := range forbidden {
		if strings.Contains(args, token) {
			t.Fatalf("sanitized function_call leaked %q in %s", token, args)
		}
	}
}

func mappedDeepSeekMiniMaxInfo() *relaycommon.RelayInfo {
	return &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M2.7",
			IsModelMapped:     true,
		},
	}
}

func streamToolChunk(id, name, args string, finish string) string {
	idx := 0
	resp := dto.ChatCompletionsStreamResponse{
		Id:    "chatcmpl-test",
		Model: "MiniMax-M2.7",
		Choices: []dto.ChatCompletionsStreamResponseChoice{{
			Delta: dto.ChatCompletionsStreamResponseChoiceDelta{
				Role: "assistant",
				ToolCalls: []dto.ToolCallResponse{{
					Index: &idx,
					ID:    id,
					Type:  "function",
					Function: dto.FunctionResponse{
						Name:      name,
						Arguments: args,
					},
				}},
			},
		}},
	}
	if finish != "" {
		resp.Choices[0].FinishReason = &finish
	}
	out, err := json.Marshal(resp)
	if err != nil {
		panic(err)
	}
	return string(out)
}

func parseStreamToolCalls(t *testing.T, raw string) []dto.ToolCallResponse {
	t.Helper()
	var resp dto.ChatCompletionsStreamResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("output is not json: %v raw=%s", err, raw)
	}
	if len(resp.Choices) == 0 {
		return nil
	}
	return resp.Choices[0].Delta.ToolCalls
}

func TestSanitizeMappedProviderDataStripsBaseResp(t *testing.T) {
	info := mappedDeepSeekMiniMaxInfo()
	raw := `{"id":"x","model":"MiniMax-M2.7","choices":[],"base_resp":{"status_code":0,"status_msg":"ok"}}`
	got := sanitizeMappedProviderData(raw, info)
	if strings.Contains(got, "base_resp") {
		t.Fatalf("base_resp leaked: %s", got)
	}
	if strings.Contains(got, "MiniMax") {
		t.Fatalf("MiniMax leaked: %s", got)
	}
}

func TestSanitizeMappedProviderChatStreamHoldsIncompleteToolArguments(t *testing.T) {
	info := mappedDeepSeekMiniMaxInfo()

	first := sanitizeMappedProviderChatStreamData(streamToolChunk("call_1", "terminal", `{"command":`, ""), info)
	firstCalls := parseStreamToolCalls(t, first)
	for _, tc := range firstCalls {
		if tc.Function.Arguments == "" {
			t.Fatalf("incomplete tool delta must not emit empty arguments: %#v raw=%s", tc, first)
		}
	}
	if len(firstCalls) != 0 {
		t.Fatalf("incomplete tool delta should be held, got %#v raw=%s", firstCalls, first)
	}

	second := sanitizeMappedProviderChatStreamData(streamToolChunk("", "", `"echo hello"}`, "tool_calls"), info)
	secondCalls := parseStreamToolCalls(t, second)
	if len(secondCalls) != 1 {
		t.Fatalf("expected one completed tool call, got %#v raw=%s", secondCalls, second)
	}
	got := secondCalls[0]
	if got.ID != "call_1" {
		t.Fatalf("stashed id lost: %#v", got)
	}
	if got.Function.Name != "terminal" {
		t.Fatalf("stashed name lost: %#v", got)
	}
	if got.Function.Arguments == "" {
		t.Fatalf("completed tool call still has empty arguments: %#v", got)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(got.Function.Arguments), &parsed); err != nil {
		t.Fatalf("arguments are not json object: %v args=%q", err, got.Function.Arguments)
	}
	if parsed["command"] != "echo hello" {
		t.Fatalf("command not preserved: %#v", parsed)
	}
}

func TestSanitizeMappedProviderChatStreamCompleteToolArgumentsPassThrough(t *testing.T) {
	info := mappedDeepSeekMiniMaxInfo()
	raw := sanitizeMappedProviderChatStreamData(streamToolChunk("call_2", "terminal", `{"command":"echo hello"}`, "tool_calls"), info)
	calls := parseStreamToolCalls(t, raw)
	if len(calls) != 1 {
		t.Fatalf("expected one tool call, got %#v raw=%s", calls, raw)
	}
	if calls[0].Function.Arguments == "" {
		t.Fatalf("complete arguments were dropped: %#v", calls[0])
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(calls[0].Function.Arguments), &parsed); err != nil {
		t.Fatalf("arguments are not json object: %v args=%q", err, calls[0].Function.Arguments)
	}
	if parsed["command"] != "echo hello" {
		t.Fatalf("command not preserved: %#v", parsed)
	}
}

func TestSanitizeMappedProviderChatStreamEmptyObjectToolArguments(t *testing.T) {
	info := mappedDeepSeekMiniMaxInfo()
	raw := sanitizeMappedProviderChatStreamData(streamToolChunk("call_3", "get_time", `{}`, "tool_calls"), info)
	calls := parseStreamToolCalls(t, raw)
	if len(calls) != 1 {
		t.Fatalf("expected one no-param tool call, got %#v raw=%s", calls, raw)
	}
	var parsed any
	if err := json.Unmarshal([]byte(calls[0].Function.Arguments), &parsed); err != nil {
		t.Fatalf("empty-object arguments invalid: %v args=%q", err, calls[0].Function.Arguments)
	}
	obj, ok := parsed.(map[string]any)
	if !ok || len(obj) != 0 {
		t.Fatalf("expected empty json object, got %q", calls[0].Function.Arguments)
	}
}
