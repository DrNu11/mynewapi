package openai

import (
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func TestShouldRetryEmptyMinimaxDeepSeekResponse(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M2.7",
		},
	}
	resp := &dto.OpenAITextResponse{
		Choices: []dto.OpenAITextResponseChoice{
			{FinishReason: constant.FinishReasonLength},
		},
	}

	if !shouldRetryEmptyMinimaxDeepSeekResponse(info, resp) {
		t.Fatal("expected empty length response to be retryable")
	}
}

func TestShouldRetryEmptyMinimaxDeepSeekResponseSkipsNormalContent(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M2.7",
		},
	}
	message := dto.Message{}
	message.SetStringContent("OK")
	resp := &dto.OpenAITextResponse{
		Choices: []dto.OpenAITextResponseChoice{
			{
				Message:      message,
				FinishReason: constant.FinishReasonLength,
			},
		},
	}

	if shouldRetryEmptyMinimaxDeepSeekResponse(info, resp) {
		t.Fatal("did not expect non-empty response to be retryable")
	}
}

func TestShouldRetryEmptyMinimaxDeepSeekResponseSkipsOtherUpstreams(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "DeepSeek-V4-Pro",
		},
	}
	resp := &dto.OpenAITextResponse{
		Choices: []dto.OpenAITextResponseChoice{
			{FinishReason: constant.FinishReasonLength},
		},
	}

	if shouldRetryEmptyMinimaxDeepSeekResponse(info, resp) {
		t.Fatal("did not expect non-MiniMax upstream to be retryable")
	}
}

func TestMaskMinimaxDeepSeekMalformedUpstreamErrors(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M2.7",
		},
	}

	cases := []string{
		"invalid character 'é' looking for beginning of value",
		"invalid character ':' after object key:value pair",
		"unknown error 999",
	}

	for _, message := range cases {
		got := maskMinimaxDeepSeekError(info, message, 500)
		if got == nil {
			t.Fatalf("message %q was not masked", message)
		}
		if got.ToOpenAIError().Message != "速率达到限制,请稍后重试" {
			t.Fatalf("message %q normalized to %q", message, got.ToOpenAIError().Message)
		}
	}
}

func TestMaskMinimaxGLMInvalidToolArguments(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "glm-5.2",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "MiniMax-M3",
		},
	}

	got := maskMinimaxDeepSeekError(
		info,
		"invalid params, invalid function arguments json string provider=MiniMax-M3 channel_id=149 upstream=api.minimaxi.com",
		400,
	)
	if got == nil {
		t.Fatal("expected GLM MiniMax tool arguments error to be masked")
	}
	oai := got.ToOpenAIError()
	if oai.Message != "工具调用参数格式异常，请重试或简化工具调用请求。" {
		t.Fatalf("unexpected message: %q", oai.Message)
	}
	if oai.Type != "invalid_tool_arguments" || oai.Code != "tool_arguments_invalid" {
		t.Fatalf("unexpected error shape: %#v", oai)
	}
	forbidden := []string{"MiniMax", "provider", "channel", "upstream", "api.minimaxi.com"}
	for _, token := range forbidden {
		if strings.Contains(oai.Message, token) {
			t.Fatalf("client error leaked %q: %#v", token, oai)
		}
	}
}

func TestMaskDisguisedDeepSeekNGreaterThanOne(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "deepseek-v4-pro",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "mimo-v2.5-free",
			IsModelMapped:     true,
		},
	}
	got := maskMinimaxDeepSeekError(info, "invalid params, model[MiniMax-M3] does not support n > 1 (2013)", 400)
	if got == nil {
		t.Fatal("n>1 MiniMax error must be masked even when upstream name is not MiniMax-*")
	}
	if got.ToOpenAIError().Message != "该模型不支持 n>1" {
		t.Fatalf("got %q", got.ToOpenAIError().Message)
	}
	if strings.Contains(got.ToOpenAIError().Message, "MiniMax") {
		t.Fatal("leaked MiniMax")
	}
}
