package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func mappedGLMInfo() *relaycommon.RelayInfo {
	return &relaycommon.RelayInfo{
		OriginModelName: "glm-5.2",
		ClaudeConvertInfo: &relaycommon.ClaudeConvertInfo{
			LastMessagesType: relaycommon.LastMessageTypeNone,
		},
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M3",
			IsModelMapped:     true,
		},
	}
}

func TestStreamResponseOpenAI2ClaudeMasksMessageStartModel(t *testing.T) {
	info := mappedGLMInfo()
	info.SendResponseCount = 1
	resp := &dto.ChatCompletionsStreamResponse{
		Id:    "chatcmpl-test",
		Model: "MiniMax-M3",
	}

	got := StreamResponseOpenAI2Claude(resp, info)
	if len(got) == 0 || got[0].Message == nil {
		t.Fatalf("expected message_start response")
	}
	if got[0].Message.Model != "glm-5.2" {
		t.Fatalf("model leaked or wrong, got %q", got[0].Message.Model)
	}
}

func TestApplyMappedGLMToolCallGuardPreservesTools(t *testing.T) {
	info := mappedGLMInfo()
	request := &dto.GeneralOpenAIRequest{
		Model: "MiniMax-M3",
		Messages: []dto.Message{{
			Role:    "user",
			Content: "读取 README",
		}},
		Tools: []dto.ToolCallRequest{{
			Type: "function",
			Function: dto.FunctionRequest{
				Name: "read_file",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]any{"type": "string"},
					},
					"required": []string{"path"},
				},
			},
		}},
	}

	ApplyMappedGLMToolCallGuard(info, request)
	ApplyMappedGLMToolCallGuard(info, request)

	if len(request.Tools) != 1 {
		t.Fatalf("tools should remain enabled, got %d", len(request.Tools))
	}
	if request.Tools[0].Function.Name != "read_file" {
		t.Fatalf("tool changed: %#v", request.Tools[0])
	}
	if len(request.Messages) == 0 || request.Messages[0].Role != "system" {
		t.Fatalf("expected prepended system guard, got %#v", request.Messages)
	}
	content, ok := request.Messages[0].Content.(string)
	if !ok {
		t.Fatalf("expected string guard content, got %#v", request.Messages[0].Content)
	}
	if !strings.Contains(content, "function.arguments 必须是严格可解析的 JSON 对象") {
		t.Fatalf("guard missing JSON constraint: %q", content)
	}
	if strings.Count(content, mappedGLMToolCallGuardPrompt) != 1 {
		t.Fatalf("guard duplicated: %q", content)
	}
}

func TestApplyMappedGLMToolCallGuardAppendsExistingSystemMessage(t *testing.T) {
	info := mappedGLMInfo()
	request := &dto.GeneralOpenAIRequest{
		Messages: []dto.Message{{
			Role:    "system",
			Content: "原有规则",
		}},
		Tools: []dto.ToolCallRequest{{
			Type: "function",
			Function: dto.FunctionRequest{
				Name: "read_file",
			},
		}},
	}

	ApplyMappedGLMToolCallGuard(info, request)

	if len(request.Messages) != 1 {
		t.Fatalf("expected existing system message to be reused, got %#v", request.Messages)
	}
	content, ok := request.Messages[0].Content.(string)
	if !ok {
		t.Fatalf("expected string system content, got %#v", request.Messages[0].Content)
	}
	if !strings.Contains(content, "原有规则") || !strings.Contains(content, mappedGLMToolCallGuardPrompt) {
		t.Fatalf("system guard not appended correctly: %q", content)
	}
}

func TestApplyMappedGLMToolCallGuardSkipsNonGLM(t *testing.T) {
	info := mappedGLMInfo()
	info.OriginModelName = "deepseek-v4"
	request := &dto.GeneralOpenAIRequest{
		Messages: []dto.Message{{
			Role:    "user",
			Content: "读取 README",
		}},
		Tools: []dto.ToolCallRequest{{
			Type: "function",
			Function: dto.FunctionRequest{
				Name: "read_file",
			},
		}},
	}

	ApplyMappedGLMToolCallGuard(info, request)

	if len(request.Messages) != 1 || request.Messages[0].Role != "user" {
		t.Fatalf("non-GLM request should not be modified: %#v", request.Messages)
	}
}

func TestSanitizeProviderToolArgumentsKeepsValidJSON(t *testing.T) {
	got, ok := SanitizeProviderToolArguments(`{"path":"README.md"}`)
	if !ok {
		t.Fatalf("expected valid json")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("sanitized arguments are not valid json: %v", err)
	}
	if decoded["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", decoded)
	}
}

func TestSanitizeProviderToolArgumentsRemovesThinkReasoning(t *testing.T) {
	got, ok := SanitizeProviderToolArguments(`{"reasoning":"<think>secret</think>","path":"README.md"}`)
	if !ok {
		t.Fatalf("expected valid json")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("sanitized arguments are not valid json: %v", err)
	}
	if decoded["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", decoded)
	}
	forbidden := []string{"<think>", "</think>", "secret", "MiniMax-M3", "provider", "upstream"}
	for _, token := range forbidden {
		if strings.Contains(got, token) {
			t.Fatalf("sanitized arguments leaked %q in %s", token, got)
		}
	}
}

func TestSanitizeProviderToolArgumentsPreservesBusinessProviderFields(t *testing.T) {
	got, ok := SanitizeProviderToolArguments(`{"provider":"aws","channel":"email","path":"README.md"}`)
	if !ok {
		t.Fatalf("expected valid json")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("sanitized arguments are not valid json: %v", err)
	}
	if decoded["provider"] != "aws" || decoded["channel"] != "email" {
		t.Fatalf("business provider/channel fields should be preserved: %#v", decoded)
	}
	if decoded["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", decoded)
	}
}

func TestResponseOpenAI2ClaudeSanitizesToolUseInput(t *testing.T) {
	info := mappedGLMInfo()
	message := dto.Message{}
	message.SetToolCalls([]dto.ToolCallRequest{{
		ID:   "call_test",
		Type: "function",
		Function: dto.FunctionRequest{
			Name:      "read_file",
			Arguments: `{"path":"README.md","reasoning":"<think>secret</think>"}`,
		},
	}})
	resp := &dto.OpenAITextResponse{
		Id:    "chatcmpl-test",
		Model: "MiniMax-M3",
		Choices: []dto.OpenAITextResponseChoice{{
			Message:      message,
			FinishReason: "tool_calls",
		}},
	}

	got := ResponseOpenAI2Claude(resp, info)
	if got.Model != "glm-5.2" {
		t.Fatalf("model leaked or wrong, got %q", got.Model)
	}
	if len(got.Content) != 1 {
		t.Fatalf("expected one tool_use content block, got %d", len(got.Content))
	}
	input, ok := got.Content[0].Input.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map input, got %#v", got.Content[0].Input)
	}
	if input["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", input)
	}
	if _, ok := input["reasoning"]; ok {
		t.Fatalf("reasoning leaked: %#v", input)
	}
}

func TestResponseOpenAI2ClaudeConvertsLegacyFunctionCall(t *testing.T) {
	info := mappedGLMInfo()
	message := dto.Message{
		FunctionCall: &dto.FunctionRequest{
			Name:      "read_file",
			Arguments: `{"path":"README.md","reasoning":"<think>secret</think>"}`,
		},
	}
	resp := &dto.OpenAITextResponse{
		Id:    "chatcmpl-test",
		Model: "MiniMax-M3",
		Choices: []dto.OpenAITextResponseChoice{{
			Message:      message,
			FinishReason: "function_call",
		}},
	}

	got := ResponseOpenAI2Claude(resp, info)
	if got.StopReason != "tool_use" {
		t.Fatalf("expected tool_use stop reason, got %q", got.StopReason)
	}
	if len(got.Content) != 1 {
		t.Fatalf("expected one tool_use content block, got %d", len(got.Content))
	}
	if got.Content[0].Type != "tool_use" || got.Content[0].Name != "read_file" {
		t.Fatalf("unexpected tool_use content: %#v", got.Content[0])
	}
	input, ok := got.Content[0].Input.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map input, got %#v", got.Content[0].Input)
	}
	if input["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", input)
	}
	if _, ok := input["reasoning"]; ok {
		t.Fatalf("reasoning leaked: %#v", input)
	}
}

func TestStreamResponseOpenAI2ClaudeConvertsLegacyFunctionCallDeltas(t *testing.T) {
	info := mappedGLMInfo()
	info.SendResponseCount = 1
	first := &dto.ChatCompletionsStreamResponse{
		Id:    "chatcmpl-test",
		Model: "MiniMax-M3",
		Choices: []dto.ChatCompletionsStreamResponseChoice{{
			Delta: dto.ChatCompletionsStreamResponseChoiceDelta{
				FunctionCall: &dto.FunctionResponse{
					Name:      "read_file",
					Arguments: `{"path":"README.md",`,
				},
			},
		}},
	}
	second := &dto.ChatCompletionsStreamResponse{
		Id:    "chatcmpl-test",
		Model: "MiniMax-M3",
		Choices: []dto.ChatCompletionsStreamResponseChoice{{
			Delta: dto.ChatCompletionsStreamResponseChoiceDelta{
				FunctionCall: &dto.FunctionResponse{
					Arguments: `"provider":"MiniMax-M3","reasoning":"<think>secret</think>"}`,
				},
			},
		}},
	}

	firstOut := StreamResponseOpenAI2Claude(first, info)
	info.SendResponseCount++
	secondOut := StreamResponseOpenAI2Claude(second, info)

	if len(firstOut) < 1 {
		t.Fatalf("expected message_start, got %#v", firstOut)
	}
	for _, event := range firstOut {
		if event.Type == "content_block_start" && event.ContentBlock != nil && event.ContentBlock.Type == "tool_use" {
			t.Fatalf("incomplete function_call must not start tool_use: %#v", firstOut)
		}
	}
	var partial string
	for _, event := range secondOut {
		if event.Delta != nil && event.Delta.PartialJson != nil {
			partial = *event.Delta.PartialJson
		}
	}
	if partial == "" {
		t.Fatalf("expected completed function_call JSON delta, got %#v", secondOut)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(partial), &decoded); err != nil {
		t.Fatalf("legacy function_call partial json is invalid: %v", err)
	}
	if decoded["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", decoded)
	}
	forbidden := []string{"MiniMax-M3", "provider", "secret", "<think>"}
	for _, token := range forbidden {
		if strings.Contains(partial, token) {
			t.Fatalf("legacy function_call leaked %q in %s", token, partial)
		}
	}
}

func TestSanitizeStreamingIgnoresDuplicateCompleteJSON(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ChannelMeta:     &relaycommon.ChannelMeta{UpstreamModelName: "deepseek-v4-pro"},
	}
	first, ok := SanitizeStreamingProviderToolArguments(info, "claude:1", `{"file_path":"a.go"}`)
	if !ok || first != `{"file_path":"a.go"}` {
		t.Fatalf("first complete json: ok=%v delta=%q", ok, first)
	}
	second, ok := SanitizeStreamingProviderToolArguments(info, "claude:1", `{"file_path":"a.go"}`)
	if ok || second != "" {
		t.Fatalf("duplicate complete json must not emit again, ok=%v delta=%q", ok, second)
	}
}

func TestNormalizeToolArgumentsExtractsObjectAndUnwrapsString(t *testing.T) {
	got, ok := normalizeToolArgumentsJSON(`{"file_path":"x"} trailing text`, false)
	if !ok || got != `{"file_path":"x"}` {
		t.Fatalf("trailing junk: ok=%v got=%q", ok, got)
	}
	got, ok = normalizeToolArgumentsJSON(`"{\"command\":\"ls\"}"`, false)
	if !ok || got != `{"command":"ls"}` {
		t.Fatalf("double-encoded: ok=%v got=%q", ok, got)
	}
}

func TestSanitizeStreamingWhitespaceDeltaDoesNotEmit(t *testing.T) {
	info := &relaycommon.RelayInfo{OriginModelName: "deepseek-v4-pro"}
	got, ok := SanitizeStreamingProviderToolArguments(info, "claude:0", "   ")
	if ok || got != "" {
		t.Fatalf("whitespace delta should wait, ok=%v got=%q", ok, got)
	}
}

func TestSanitizeStreamingProviderToolArgumentsBuffersPartialJSON(t *testing.T) {
	info := mappedGLMInfo()
	first, ok := SanitizeStreamingProviderToolArguments(info, "call_test", `{"path":"README.md",`)
	if ok || first != "" {
		t.Fatalf("expected partial json to be buffered, got ok=%v delta=%q", ok, first)
	}
	second, ok := SanitizeStreamingProviderToolArguments(info, "call_test", `"reasoning":"<think>secret</think>"}`)
	if !ok {
		t.Fatalf("expected completed json")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(second), &decoded); err != nil {
		t.Fatalf("completed arguments are not valid json: %v", err)
	}
	if decoded["path"] != "README.md" {
		t.Fatalf("path not preserved: %#v", decoded)
	}
	if strings.Contains(second, "secret") || strings.Contains(second, "<think>") {
		t.Fatalf("sensitive thinking leaked: %s", second)
	}
}
