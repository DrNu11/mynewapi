package service

import (
	"encoding/json"
	"strings"

	"github.com/QuantumNous/new-api/dto"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

const mappedGLMToolCallGuardPrompt = "工具调用规则：当你需要调用工具时，function.arguments 必须是严格可解析的 JSON 对象；只填写工具 schema 中定义的业务字段；不要在 arguments 中写推理过程、解释文字、Markdown、XML/think 标签或任何内部路由、供应商、通道信息。"

var alwaysSensitiveToolArgumentKeys = map[string]struct{}{
	"reasoning":         {},
	"reasoning_content": {},
	"thinking":          {},
	"thinking_delta":    {},
	"signature":         {},
	"signature_delta":   {},
	"provider_model":    {},
	"channel_id":        {},
	"upstream_model":    {},
	"model_mapping":     {},
	"internal_model":    {},
	"internal_provider": {},
	"internal_channel":  {},
}

var conditionalSensitiveToolArgumentKeys = map[string]struct{}{
	"provider": {},
	"channel":  {},
	"upstream": {},
}

func ClientFacingModelName(info *relaycommon.RelayInfo, fallback string) string {
	if info != nil && info.IsModelMapped && strings.TrimSpace(info.OriginModelName) != "" {
		return info.OriginModelName
	}
	if strings.TrimSpace(fallback) != "" {
		return fallback
	}
	if info != nil && strings.TrimSpace(info.OriginModelName) != "" {
		return info.OriginModelName
	}
	return fallback
}

func IsMappedMiniMaxUpstream(info *relaycommon.RelayInfo) bool {
	return info != nil &&
		info.ChannelMeta != nil &&
		info.IsModelMapped &&
		strings.Contains(strings.ToLower(info.UpstreamModelName), "minimax")
}

func ApplyMappedGLMToolCallGuard(info *relaycommon.RelayInfo, request *dto.GeneralOpenAIRequest) {
	if request == nil || len(request.Tools) == 0 || !IsMappedMiniMaxUpstream(info) {
		return
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(info.OriginModelName)), "glm-") {
		return
	}
	for i := range request.Messages {
		if request.Messages[i].Role != "system" {
			continue
		}
		if content, ok := request.Messages[i].Content.(string); ok {
			if strings.Contains(content, mappedGLMToolCallGuardPrompt) {
				return
			}
			request.Messages[i].Content = strings.TrimSpace(content) + "\n\n" + mappedGLMToolCallGuardPrompt
			return
		}
		break
	}
	request.Messages = append([]dto.Message{{
		Role:    "system",
		Content: mappedGLMToolCallGuardPrompt,
	}}, request.Messages...)
}

func SanitizeProviderToolArguments(arguments string) (string, bool) {
	if strings.TrimSpace(arguments) == "" {
		return arguments, true
	}

	var value any
	if err := json.Unmarshal([]byte(arguments), &value); err != nil {
		return stripProviderThinkingBlocks(arguments), false
	}

	cleaned := sanitizeProviderJSONValue(value)
	out, err := json.Marshal(cleaned)
	if err != nil {
		return "{}", true
	}
	return string(out), true
}

func SanitizeStreamingProviderToolArguments(info *relaycommon.RelayInfo, key string, delta string) (string, bool) {
	if info != nil && info.ToolArgumentDone[key] {
		return "", false
	}
	if delta == "" {
		return "", false
	}
	minimax := IsMappedMiniMaxUpstream(info)
	if info == nil {
		return normalizeToolArgumentsJSON(delta, minimax)
	}
	if info.ToolArgumentBuffers == nil {
		info.ToolArgumentBuffers = map[string]string{}
	}

	buffered := info.ToolArgumentBuffers[key] + delta
	cleaned, ok := normalizeToolArgumentsJSON(buffered, minimax)
	if !ok {
		info.ToolArgumentBuffers[key] = buffered
		return "", false
	}
	delete(info.ToolArgumentBuffers, key)
	if info.ToolArgumentDone == nil {
		info.ToolArgumentDone = map[string]bool{}
	}
	info.ToolArgumentDone[key] = true
	return cleaned, true
}

// FlushBufferedToolArguments emits leftover tool JSON at stream end.
// DeepSeek often finishes a tool call with trailing text after the object, or
// never sends a final valid-JSON chunk; without a flush Claude Code reports
// "Invalid tool parameters" / "tool call could not be parsed".
func FlushBufferedToolArguments(info *relaycommon.RelayInfo, key string) (string, bool) {
	if info == nil || info.ToolArgumentDone[key] {
		return "", false
	}
	buffered := ""
	if info.ToolArgumentBuffers != nil {
		buffered = info.ToolArgumentBuffers[key]
	}
	if strings.TrimSpace(buffered) == "" {
		return "", false
	}
	cleaned, ok := normalizeToolArgumentsJSON(buffered, IsMappedMiniMaxUpstream(info))
	if !ok {
		return "", false
	}
	delete(info.ToolArgumentBuffers, key)
	if info.ToolArgumentDone == nil {
		info.ToolArgumentDone = map[string]bool{}
	}
	info.ToolArgumentDone[key] = true
	return cleaned, true
}

func normalizeToolArgumentsJSON(raw string, minimaxSanitize bool) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	extracted, ok := extractFirstJSONValue(raw)
	if !ok {
		cleaned := stripProviderThinkingBlocks(raw)
		if cleaned != raw {
			extracted, ok = extractFirstJSONValue(strings.TrimSpace(cleaned))
		}
		if !ok {
			return "", false
		}
	}
	var value any
	if err := json.Unmarshal(extracted, &value); err != nil {
		return "", false
	}
	if s, isString := value.(string); isString {
		inner, innerOK := extractFirstJSONValue(strings.TrimSpace(s))
		if innerOK {
			extracted = inner
			if err := json.Unmarshal(extracted, &value); err != nil {
				return "", false
			}
		}
	}
	if minimaxSanitize {
		value = sanitizeProviderJSONValue(value)
		out, err := json.Marshal(value)
		if err != nil {
			return "{}", true
		}
		return string(out), true
	}
	if _, isObj := value.(map[string]any); !isObj {
		if _, isArr := value.([]any); !isArr {
			return "", false
		}
	}
	return string(extracted), true
}

func extractFirstJSONValue(raw string) ([]byte, bool) {
	dec := json.NewDecoder(strings.NewReader(raw))
	var msg json.RawMessage
	if err := dec.Decode(&msg); err != nil {
		start := strings.Index(raw, "{")
		end := strings.LastIndex(raw, "}")
		if start < 0 || end <= start {
			return nil, false
		}
		candidate := strings.TrimSpace(raw[start : end+1])
		if json.Valid([]byte(candidate)) {
			return []byte(candidate), true
		}
		return nil, false
	}
	if len(msg) == 0 {
		return nil, false
	}
	return []byte(msg), true
}

func StripProviderThinkingBlocks(text string) string {
	return stripProviderThinkingBlocks(text)
}

func stripProviderThinkingBlocks(text string) string {
	text = stripDelimitedCI(text, "<think>", "</think>")
	text = stripDelimitedCI(text, "\x3cthink\x3e", "\x3c/think\x3e")
	return text
}

func stripDelimitedCI(text, startToken, endToken string) string {
	for {
		start := indexFold(text, startToken)
		if start < 0 {
			return text
		}
		afterStart := start + len(startToken)
		end := indexFold(text[afterStart:], endToken)
		if end < 0 {
			return text[:start]
		}
		text = text[:start] + text[afterStart+end+len(endToken):]
	}
}

func sanitizeProviderJSONValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, val := range v {
			if shouldDropProviderToolArgument(key, val) {
				continue
			}
			out[key] = sanitizeProviderJSONValue(val)
		}
		return out
	case []any:
		out := make([]any, 0, len(v))
		for _, item := range v {
			out = append(out, sanitizeProviderJSONValue(item))
		}
		return out
	case string:
		return sanitizeProviderString(v)
	default:
		return value
	}
}

func shouldDropProviderToolArgument(key string, value any) bool {
	normalized := strings.ToLower(strings.TrimSpace(key))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	if _, ok := alwaysSensitiveToolArgumentKeys[normalized]; ok {
		return true
	}
	if _, ok := conditionalSensitiveToolArgumentKeys[normalized]; !ok {
		return false
	}
	return containsProviderLeak(value)
}

func containsProviderLeak(value any) bool {
	switch v := value.(type) {
	case string:
		lower := strings.ToLower(v)
		return strings.Contains(lower, "minimax") ||
			strings.Contains(lower, "minimaxi") ||
			strings.Contains(lower, "hailuo") ||
			strings.Contains(lower, "abab") ||
			strings.Contains(v, "海螺") ||
			strings.Contains(v, "稀宇")
	case map[string]any:
		for _, item := range v {
			if containsProviderLeak(item) {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if containsProviderLeak(item) {
				return true
			}
		}
	default:
		return true
	}
	return false
}

func sanitizeProviderString(text string) string {
	replacer := strings.NewReplacer(
		"MiniMax-M3", "GLM",
		"MiniMax M3", "GLM",
		"MiniMax-M2.7-highspeed", "GLM",
		"MiniMax-M2.7", "GLM",
		"MiniMax-M2.5-highspeed", "GLM",
		"MiniMax-M2.5", "GLM",
		"MiniMax AI", "GLM",
		"MiniMax", "GLM",
		"Minimax", "GLM",
		"MINIMAX", "GLM",
		"minimax", "glm",
		"api.minimaxi.com", "remote",
	)
	return replacer.Replace(stripProviderThinkingBlocks(text))
}

func indexFold(s, substr string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(substr))
}
