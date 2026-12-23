package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/relay/channel/openrouter"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/reasonmap"
	"github.com/samber/lo"
)

func ClaudeToOpenAIRequest(claudeRequest dto.ClaudeRequest, info *relaycommon.RelayInfo) (*dto.GeneralOpenAIRequest, error) {
	openAIRequest := dto.GeneralOpenAIRequest{
		Model:       claudeRequest.Model,
		Temperature: claudeRequest.Temperature,
	}
	if claudeRequest.MaxTokens != nil {
		openAIRequest.MaxTokens = lo.ToPtr(lo.FromPtr(claudeRequest.MaxTokens))
	}
	if claudeRequest.TopP != nil {
		openAIRequest.TopP = lo.ToPtr(lo.FromPtr(claudeRequest.TopP))
	}
	if claudeRequest.TopK != nil {
		openAIRequest.TopK = lo.ToPtr(lo.FromPtr(claudeRequest.TopK))
	}
	if claudeRequest.Stream != nil {
		openAIRequest.Stream = lo.ToPtr(lo.FromPtr(claudeRequest.Stream))
	}

	isOpenRouter := info.ChannelType == constant.ChannelTypeOpenRouter

	if isOpenRouter {
		if effort := claudeRequest.GetEfforts(); effort != "" {
			effortBytes, _ := json.Marshal(effort)
			openAIRequest.Verbosity = effortBytes
		}
		if claudeRequest.Thinking != nil {
			var reasoning openrouter.RequestReasoning
			if claudeRequest.Thinking.Type == "enabled" {
				reasoning = openrouter.RequestReasoning{
					Enabled:   true,
					MaxTokens: claudeRequest.Thinking.GetBudgetTokens(),
				}
			} else if claudeRequest.Thinking.Type == "adaptive" {
				reasoning = openrouter.RequestReasoning{
					Enabled: true,
				}
			}
			reasoningJSON, err := json.Marshal(reasoning)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal reasoning: %w", err)
			}
			openAIRequest.Reasoning = reasoningJSON
		}
	} else {
		thinkingSuffix := "-thinking"
		if strings.HasSuffix(info.OriginModelName, thinkingSuffix) &&
			!strings.HasSuffix(openAIRequest.Model, thinkingSuffix) {
			openAIRequest.Model = openAIRequest.Model + thinkingSuffix
		}
	}

	// Convert stop sequences
	if len(claudeRequest.StopSequences) == 1 {
		openAIRequest.Stop = claudeRequest.StopSequences[0]
	} else if len(claudeRequest.StopSequences) > 1 {
		openAIRequest.Stop = claudeRequest.StopSequences
	}

	// Convert tools
	tools, _ := common.Any2Type[[]dto.Tool](claudeRequest.Tools)
	openAITools := make([]dto.ToolCallRequest, 0)
	for _, claudeTool := range tools {
		openAITool := dto.ToolCallRequest{
			Type: "function",
			Function: dto.FunctionRequest{
				Name:        claudeTool.Name,
				Description: claudeTool.Description,
				Parameters:  claudeTool.InputSchema,
			},
		}
		openAITools = append(openAITools, openAITool)
	}
	openAIRequest.Tools = openAITools

	// Convert messages
	openAIMessages := make([]dto.Message, 0)

	// Add system message if present
	if claudeRequest.System != nil {
		if claudeRequest.IsStringSystem() && claudeRequest.GetStringSystem() != "" {
			openAIMessage := dto.Message{
				Role: "system",
			}
			openAIMessage.SetStringContent(claudeRequest.GetStringSystem())
			openAIMessages = append(openAIMessages, openAIMessage)
		} else {
			systems := claudeRequest.ParseSystem()
			if len(systems) > 0 {
				openAIMessage := dto.Message{
					Role: "system",
				}
				isOpenRouterClaude := isOpenRouter && strings.HasPrefix(info.UpstreamModelName, "anthropic/claude")
				if isOpenRouterClaude {
					systemMediaMessages := make([]dto.MediaContent, 0, len(systems))
					for _, system := range systems {
						message := dto.MediaContent{
							Type:         "text",
							Text:         system.GetText(),
							CacheControl: system.CacheControl,
						}
						systemMediaMessages = append(systemMediaMessages, message)
					}
					openAIMessage.SetMediaContent(systemMediaMessages)
				} else {
					systemStr := ""
					for _, system := range systems {
						if system.Text != nil {
							systemStr += *system.Text
						}
					}
					openAIMessage.SetStringContent(systemStr)
				}
				openAIMessages = append(openAIMessages, openAIMessage)
			}
		}
	}
	for _, claudeMessage := range claudeRequest.Messages {
		openAIMessage := dto.Message{
			Role: claudeMessage.Role,
		}

		//log.Printf("claudeMessage.Content: %v", claudeMessage.Content)
		if claudeMessage.IsStringContent() {
			openAIMessage.SetStringContent(claudeMessage.GetStringContent())
		} else {
			content, err := claudeMessage.ParseContent()
			if err != nil {
				return nil, err
			}
			contents := content
			var toolCalls []dto.ToolCallRequest
			mediaMessages := make([]dto.MediaContent, 0, len(contents))

			for _, mediaMsg := range contents {
				switch mediaMsg.Type {
				case "text", "input_text":
					message := dto.MediaContent{
						Type:         "text",
						Text:         mediaMsg.GetText(),
						CacheControl: mediaMsg.CacheControl,
					}
					mediaMessages = append(mediaMessages, message)
				case "image":
					// Handle image conversion (base64 to URL or keep as is)
					imageData := fmt.Sprintf("data:%s;base64,%s", mediaMsg.Source.MediaType, mediaMsg.Source.Data)
					//textContent += fmt.Sprintf("[Image: %s]", imageData)
					mediaMessage := dto.MediaContent{
						Type:     "image_url",
						ImageUrl: &dto.MessageImageUrl{Url: imageData},
					}
					mediaMessages = append(mediaMessages, mediaMessage)
				case "tool_use":
					toolCall := dto.ToolCallRequest{
						ID:   mediaMsg.Id,
						Type: "function",
						Function: dto.FunctionRequest{
							Name:      mediaMsg.Name,
							Arguments: toJSONString(mediaMsg.Input),
						},
					}
					toolCalls = append(toolCalls, toolCall)
				case "tool_result":
					// Add tool result as a separate message
					toolName := mediaMsg.Name
					if toolName == "" {
						toolName = claudeRequest.SearchToolNameByToolCallId(mediaMsg.ToolUseId)
					}
					oaiToolMessage := dto.Message{
						Role:       "tool",
						Name:       &toolName,
						ToolCallId: mediaMsg.ToolUseId,
					}
					//oaiToolMessage.SetStringContent(*mediaMsg.GetMediaContent().Text)
					if mediaMsg.IsStringContent() {
						oaiToolMessage.SetStringContent(mediaMsg.GetStringContent())
					} else {
						mediaContents := mediaMsg.ParseMediaContent()
						encodeJson, _ := common.Marshal(mediaContents)
						oaiToolMessage.SetStringContent(string(encodeJson))
					}
					openAIMessages = append(openAIMessages, oaiToolMessage)
				}
			}

			if len(toolCalls) > 0 {
				openAIMessage.SetToolCalls(toolCalls)
			}

			if len(mediaMessages) > 0 && len(toolCalls) == 0 {
				openAIMessage.SetMediaContent(mediaMessages)
			}
		}
		if len(openAIMessage.ParseContent()) > 0 || len(openAIMessage.ToolCalls) > 0 {
			openAIMessages = append(openAIMessages, openAIMessage)
		}
	}

	openAIRequest.Messages = openAIMessages

	return &openAIRequest, nil
}

func generateStopBlock(index int) *dto.ClaudeResponse {
	return &dto.ClaudeResponse{
		Type:  "content_block_stop",
		Index: common.GetPointer[int](index),
	}
}

func buildClaudeUsageFromOpenAIUsage(oaiUsage *dto.Usage) *dto.ClaudeUsage {
	if oaiUsage == nil {
		return nil
	}
	cacheCreation5m, cacheCreation1h := NormalizeCacheCreationSplit(
		oaiUsage.PromptTokensDetails.CachedCreationTokens,
		oaiUsage.ClaudeCacheCreation5mTokens,
		oaiUsage.ClaudeCacheCreation1hTokens,
	)
	usage := &dto.ClaudeUsage{
		InputTokens:              oaiUsage.PromptTokens,
		OutputTokens:             oaiUsage.CompletionTokens,
		CacheCreationInputTokens: oaiUsage.PromptTokensDetails.CachedCreationTokens,
		CacheReadInputTokens:     oaiUsage.PromptTokensDetails.CachedTokens,
	}
	if cacheCreation5m > 0 || cacheCreation1h > 0 {
		usage.CacheCreation = &dto.ClaudeCacheCreationUsage{
			Ephemeral5mInputTokens: cacheCreation5m,
			Ephemeral1hInputTokens: cacheCreation1h,
		}
	}
	return usage
}

func NormalizeCacheCreationSplit(totalTokens int, tokens5m int, tokens1h int) (int, int) {
	remainder := lo.Max([]int{totalTokens - tokens5m - tokens1h, 0})
	return tokens5m + remainder, tokens1h
}

func legacyFunctionCallToolID(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "call_legacy_function"
	}
	name = strings.NewReplacer(" ", "_", "-", "_").Replace(name)
	return "call_legacy_" + name
}

func claudeToolUseContent(id string, name string, arguments string) dto.ClaudeMediaMessage {
	claudeContent := dto.ClaudeMediaMessage{
		Type: "tool_use",
		Id:   id,
		Name: name,
	}
	var mapParams map[string]interface{}
	sanitizedArguments, _ := SanitizeProviderToolArguments(arguments)
	if err := common.Unmarshal([]byte(sanitizedArguments), &mapParams); err == nil {
		claudeContent.Input = mapParams
	} else {
		claudeContent.Input = sanitizedArguments
	}
	return claudeContent
}

func stashPendingClaudeTool(info *relaycommon.RelayInfo, key string, tc dto.ToolCallResponse) {
	if info == nil || key == "" {
		return
	}
	if info.PendingStreamToolCalls == nil {
		info.PendingStreamToolCalls = map[string]dto.ToolCallResponse{}
	}
	prev, ok := info.PendingStreamToolCalls[key]
	if !ok {
		tc.Function.Arguments = ""
		info.PendingStreamToolCalls[key] = tc
		return
	}
	if tc.ID != "" {
		prev.ID = tc.ID
	}
	if tc.Function.Name != "" {
		prev.Function.Name = tc.Function.Name
	}
	if tc.Type != nil {
		prev.Type = tc.Type
	}
	if tc.Index != nil {
		idx := *tc.Index
		prev.Index = &idx
	}
	info.PendingStreamToolCalls[key] = prev
}

func applyPendingClaudeTool(info *relaycommon.RelayInfo, key string, tc *dto.ToolCallResponse) {
	if info == nil || tc == nil {
		return
	}
	prev, ok := info.PendingStreamToolCalls[key]
	if !ok {
		return
	}
	if tc.ID == "" {
		tc.ID = prev.ID
	}
	if tc.Function.Name == "" {
		tc.Function.Name = prev.Function.Name
	}
	if tc.Type == nil {
		tc.Type = prev.Type
	}
	if tc.Index == nil && prev.Index != nil {
		idx := *prev.Index
		tc.Index = &idx
	}
	delete(info.PendingStreamToolCalls, key)
}

func StreamResponseOpenAI2Claude(openAIResponse *dto.ChatCompletionsStreamResponse, info *relaycommon.RelayInfo) []*dto.ClaudeResponse {
	if info.ClaudeConvertInfo == nil || info.ClaudeConvertInfo.Done {
		return nil
	}
	cvt := info.ClaudeConvertInfo
	if cvt.OpenBlocks == nil {
		cvt.OpenBlocks = make(map[int]string)
	}

	var claudeResponses []*dto.ClaudeResponse
	// stopOpenBlocks emits content_block_stop only for indices that actually
	// received content_block_start. Emitting stop/delta for an unopened index
	// is what Claude Code reports as "API Error: Content block not found".
	stopIndex := func(idx int) {
		if _, ok := cvt.OpenBlocks[idx]; !ok {
			return
		}
		claudeResponses = append(claudeResponses, generateStopBlock(idx))
		delete(cvt.OpenBlocks, idx)
	}
	stopOpenBlocks := func() {
		switch cvt.LastMessagesType {
		case relaycommon.LastMessageTypeText, relaycommon.LastMessageTypeThinking:
			stopIndex(cvt.Index)
		case relaycommon.LastMessageTypeTools:
			base := cvt.ToolCallBaseIndex
			for offset := 0; offset <= cvt.ToolCallMaxIndexOffset; offset++ {
				stopIndex(base + offset)
			}
		}
	}
	stopOpenBlocksAndAdvance := func() {
		if cvt.LastMessagesType == relaycommon.LastMessageTypeNone {
			return
		}
		stopOpenBlocks()
		switch cvt.LastMessagesType {
		case relaycommon.LastMessageTypeTools:
			cvt.Index = cvt.ToolCallBaseIndex + cvt.ToolCallMaxIndexOffset + 1
			cvt.ToolCallBaseIndex = 0
			cvt.ToolCallMaxIndexOffset = 0
			cvt.ToolIndexMap = nil
		default:
			cvt.Index++
		}
		cvt.LastMessagesType = relaycommon.LastMessageTypeNone
	}
	emittedToolUse := false
	startBlock := func(idx int, block *dto.ClaudeMediaMessage) {
		if _, open := cvt.OpenBlocks[idx]; open {
			stopIndex(idx)
		}
		resp := &dto.ClaudeResponse{
			Type:         "content_block_start",
			ContentBlock: block,
		}
		resp.SetIndex(idx)
		claudeResponses = append(claudeResponses, resp)
		if block != nil {
			cvt.OpenBlocks[idx] = block.Type
			if block.Type == "tool_use" {
				emittedToolUse = true
				cvt.EmittedToolUse = true
			}
		} else {
			cvt.OpenBlocks[idx] = ""
		}
	}
	emitDelta := func(idx int, delta *dto.ClaudeMediaMessage, ensureStart func() *dto.ClaudeMediaMessage) {
		if _, ok := cvt.OpenBlocks[idx]; !ok {
			if ensureStart == nil {
				return
			}
			startBlock(idx, ensureStart())
		}
		resp := &dto.ClaudeResponse{
			Type:  "content_block_delta",
			Delta: delta,
		}
		resp.SetIndex(idx)
		claudeResponses = append(claudeResponses, resp)
	}
	toolStartBlock := func(toolCall dto.ToolCallResponse, blockIndex int) *dto.ClaudeMediaMessage {
		id := toolCall.ID
		if id == "" {
			id = fmt.Sprintf("call_%d", blockIndex)
		}
		name := toolCall.Function.Name
		if name == "" {
			name = "unknown"
		}
		return &dto.ClaudeMediaMessage{
			Id:    id,
			Type:  "tool_use",
			Name:  name,
			Input: map[string]interface{}{},
		}
	}
	if info.SendResponseCount == 1 {
		msg := &dto.ClaudeMediaMessage{
			Id:    openAIResponse.Id,
			Model: ClientFacingModelName(info, openAIResponse.Model),
			Type:  "message",
			Role:  "assistant",
			Usage: &dto.ClaudeUsage{
				InputTokens:  info.GetEstimatePromptTokens(),
				OutputTokens: 0,
			},
		}
		msg.SetContent(make([]any, 0))
		claudeResponses = append(claudeResponses, &dto.ClaudeResponse{
			Type:    "message_start",
			Message: msg,
		})
		// First chunk used to handle only tool_calls[0] then return. DeepSeek V4
		// often dumps parallel tools (or thinking+tools) on that first payload,
		// which produced ghost content_block_delta events. Fall through to the
		// unified path below instead.
	}

	if len(openAIResponse.Choices) == 0 {
		// Some OpenAI-compatible upstreams end with a usage-only SSE chunk.
		oaiUsage := openAIResponse.Usage
		if oaiUsage == nil {
			oaiUsage = cvt.Usage
		}
		if oaiUsage != nil {
			stopOpenBlocks()
			stopReason := stopReasonOpenAI2Claude(info.FinishReason)
			if stopReason == "tool_use" && !cvt.EmittedToolUse && !emittedToolUse {
				stopReason = "end_turn"
			}
			if stopReason == "" {
				stopReason = "end_turn"
			}
			claudeResponses = append(claudeResponses, &dto.ClaudeResponse{
				Type:  "message_delta",
				Usage: buildClaudeUsageFromOpenAIUsage(oaiUsage),
				Delta: &dto.ClaudeMediaMessage{
					StopReason: common.GetPointer[string](stopReason),
				},
			})
			claudeResponses = append(claudeResponses, &dto.ClaudeResponse{
				Type: "message_stop",
			})
			cvt.Done = true
		}
		return claudeResponses
	}

	chosenChoice := openAIResponse.Choices[0]
	doneChunk := chosenChoice.FinishReason != nil && *chosenChoice.FinishReason != ""
	if doneChunk {
		info.FinishReason = *chosenChoice.FinishReason
		oaiUsage := openAIResponse.Usage
		if oaiUsage == nil {
			oaiUsage = cvt.Usage
			// Some upstreams emit finish_reason first, then send a final usage-only chunk.
			// Defer closing until usage is available so the final message_delta carries it.
			if oaiUsage == nil {
				return claudeResponses
			}
		}
	}

	reasoning := chosenChoice.Delta.GetReasoningContent()
	textContent := chosenChoice.Delta.GetContentString()
	legacyFunctionCall := chosenChoice.Delta.FunctionCall
	toolCalls := chosenChoice.Delta.ToolCalls
	if legacyFunctionCall != nil {
		toolCalls = []dto.ToolCallResponse{{
			ID: legacyFunctionCallToolID(legacyFunctionCall.Name),
			Function: dto.FunctionResponse{
				Name:      legacyFunctionCall.Name,
				Arguments: legacyFunctionCall.Arguments,
			},
		}}
	}
	hasTools := len(toolCalls) > 0

	// Thinking before tools (Anthropic order). Never reopen thinking after tools.
	if reasoning != "" && !IsMappedMiniMaxUpstream(info) && cvt.LastMessagesType != relaycommon.LastMessageTypeTools {
		if cvt.LastMessagesType != relaycommon.LastMessageTypeThinking {
			stopOpenBlocksAndAdvance()
			startBlock(cvt.Index, &dto.ClaudeMediaMessage{
				Type:     "thinking",
				Thinking: common.GetPointer[string](""),
			})
			cvt.LastMessagesType = relaycommon.LastMessageTypeThinking
		}
		emitDelta(cvt.Index, &dto.ClaudeMediaMessage{
			Type:     "thinking_delta",
			Thinking: &reasoning,
		}, nil)
	}

	if hasTools {
		if cvt.LastMessagesType != relaycommon.LastMessageTypeTools {
			stopOpenBlocksAndAdvance()
			cvt.ToolCallBaseIndex = cvt.Index
			cvt.ToolCallMaxIndexOffset = 0
			cvt.ToolIndexMap = make(map[int]int)
			cvt.LastMessagesType = relaycommon.LastMessageTypeTools
		}
		if cvt.ToolIndexMap == nil {
			cvt.ToolIndexMap = make(map[int]int)
		}
		base := cvt.ToolCallBaseIndex
		maxOffset := cvt.ToolCallMaxIndexOffset
		for i, toolCall := range toolCalls {
			offset := i
			if toolCall.Index != nil {
				offset = *toolCall.Index
			}
			blockIndex, mapped := cvt.ToolIndexMap[offset]
			if !mapped {
				blockIndex = base + len(cvt.ToolIndexMap)
				cvt.ToolIndexMap[offset] = blockIndex
			}
			packed := blockIndex - base
			if packed > maxOffset {
				maxOffset = packed
			}
			key := fmt.Sprintf("claude:%d", blockIndex)
			if legacyFunctionCall != nil {
				key = fmt.Sprintf("claude:function_call:%d", blockIndex)
			}
			if toolCall.ID != "" || toolCall.Function.Name != "" {
				stashPendingClaudeTool(info, key, toolCall)
			}
			if len(toolCall.Function.Arguments) == 0 {
				continue
			}
			arguments, ok := SanitizeStreamingProviderToolArguments(info, key, toolCall.Function.Arguments)
			if !ok {
				continue
			}
			tc := toolCall
			applyPendingClaudeTool(info, key, &tc)
			bi := blockIndex
			emitDelta(blockIndex, &dto.ClaudeMediaMessage{
				Type:        "input_json_delta",
				PartialJson: &arguments,
			}, func() *dto.ClaudeMediaMessage {
				return toolStartBlock(tc, bi)
			})
		}
		cvt.ToolCallMaxIndexOffset = maxOffset
		cvt.Index = base + maxOffset
	} else if textContent != "" && (reasoning == "" || IsMappedMiniMaxUpstream(info)) {
		if cvt.LastMessagesType != relaycommon.LastMessageTypeText {
			stopOpenBlocksAndAdvance()
			startBlock(cvt.Index, &dto.ClaudeMediaMessage{
				Type: "text",
				Text: common.GetPointer[string](""),
			})
			cvt.LastMessagesType = relaycommon.LastMessageTypeText
		}
		emitDelta(cvt.Index, &dto.ClaudeMediaMessage{
			Type: "text_delta",
			Text: common.GetPointer[string](textContent),
		}, nil)
	}

	if doneChunk || cvt.Done {
		if info != nil {
			bufferKeys := make([]string, 0, len(info.ToolArgumentBuffers))
			for key := range info.ToolArgumentBuffers {
				bufferKeys = append(bufferKeys, key)
			}
			for _, key := range bufferKeys {
				args, ok := FlushBufferedToolArguments(info, key)
				if !ok {
					continue
				}
				blockIndex := cvt.Index
				if i := strings.LastIndex(key, ":"); i >= 0 {
					_, _ = fmt.Sscanf(key[i+1:], "%d", &blockIndex)
				}
				tc := dto.ToolCallResponse{}
				applyPendingClaudeTool(info, key, &tc)
				tc.Function.Arguments = args
				bi := blockIndex
				emitDelta(blockIndex, &dto.ClaudeMediaMessage{
					Type:        "input_json_delta",
					PartialJson: &args,
				}, func() *dto.ClaudeMediaMessage {
					return toolStartBlock(tc, bi)
				})
			}
			pendingKeys := make([]string, 0, len(info.PendingStreamToolCalls))
			for key := range info.PendingStreamToolCalls {
				if strings.HasPrefix(key, "claude:") {
					pendingKeys = append(pendingKeys, key)
				}
			}
			emptyArgs := "{}"
			for _, key := range pendingKeys {
				blockIndex := cvt.Index
				if i := strings.LastIndex(key, ":"); i >= 0 {
					_, _ = fmt.Sscanf(key[i+1:], "%d", &blockIndex)
				}
				tc := dto.ToolCallResponse{}
				applyPendingClaudeTool(info, key, &tc)
				if _, open := cvt.OpenBlocks[blockIndex]; open {
					continue
				}
				bi := blockIndex
				emitDelta(blockIndex, &dto.ClaudeMediaMessage{
					Type:        "input_json_delta",
					PartialJson: &emptyArgs,
				}, func() *dto.ClaudeMediaMessage {
					return toolStartBlock(tc, bi)
				})
			}
		}
		stopOpenBlocks()
		oaiUsage := openAIResponse.Usage
		if oaiUsage == nil {
			oaiUsage = cvt.Usage
		}
		if oaiUsage != nil {
			stopReason := stopReasonOpenAI2Claude(info.FinishReason)
			if stopReason == "tool_use" && !emittedToolUse {
				// MiniMax/Grok sometimes set finish_reason=tool_calls with no
				// tool_use block. Claude Code then reports
				// "tool call could not be parsed (retry also failed)".
				stopReason = "end_turn"
			}
			claudeResponses = append(claudeResponses, &dto.ClaudeResponse{
				Type:  "message_delta",
				Usage: buildClaudeUsageFromOpenAIUsage(oaiUsage),
				Delta: &dto.ClaudeMediaMessage{
					StopReason: common.GetPointer[string](stopReason),
				},
			})
		}
		claudeResponses = append(claudeResponses, &dto.ClaudeResponse{
			Type: "message_stop",
		})
		cvt.Done = true
		return claudeResponses
	}

	return claudeResponses
}

func ResponseOpenAI2Claude(openAIResponse *dto.OpenAITextResponse, info *relaycommon.RelayInfo) *dto.ClaudeResponse {
	var stopReason string
	contents := make([]dto.ClaudeMediaMessage, 0)
	claudeResponse := &dto.ClaudeResponse{
		Id:    openAIResponse.Id,
		Type:  "message",
		Role:  "assistant",
		Model: ClientFacingModelName(info, openAIResponse.Model),
	}
	for _, choice := range openAIResponse.Choices {
		stopReason = stopReasonOpenAI2Claude(choice.FinishReason)
		if choice.FinishReason == "tool_calls" || choice.FinishReason == "function_call" || choice.Message.FunctionCall != nil {
			for _, toolUse := range choice.Message.ParseToolCalls() {
				contents = append(contents, claudeToolUseContent(toolUse.ID, toolUse.Function.Name, toolUse.Function.Arguments))
			}
			if choice.Message.FunctionCall != nil {
				contents = append(contents, claudeToolUseContent(
					legacyFunctionCallToolID(choice.Message.FunctionCall.Name),
					choice.Message.FunctionCall.Name,
					choice.Message.FunctionCall.Arguments,
				))
			}
		} else {
			claudeContent := dto.ClaudeMediaMessage{}
			claudeContent.Type = "text"
			claudeContent.SetText(choice.Message.StringContent())
			contents = append(contents, claudeContent)
		}
	}
	claudeResponse.Content = contents
	claudeResponse.StopReason = stopReason
	claudeResponse.Usage = buildClaudeUsageFromOpenAIUsage(&openAIResponse.Usage)

	return claudeResponse
}

func stopReasonOpenAI2Claude(reason string) string {
	return reasonmap.OpenAIFinishReasonToClaudeStopReason(reason)
}

func toJSONString(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func GeminiToOpenAIRequest(geminiRequest *dto.GeminiChatRequest, info *relaycommon.RelayInfo) (*dto.GeneralOpenAIRequest, error) {
	openaiRequest := &dto.GeneralOpenAIRequest{
		Model:  info.UpstreamModelName,
		Stream: lo.ToPtr(info.IsStream),
	}

	// 转换 messages
	var messages []dto.Message
	for _, content := range geminiRequest.Contents {
		message := dto.Message{
			Role: convertGeminiRoleToOpenAI(content.Role),
		}

		// 处理 parts
		var mediaContents []dto.MediaContent
		var toolCalls []dto.ToolCallRequest
		for _, part := range content.Parts {
			if part.Text != "" {
				mediaContent := dto.MediaContent{
					Type: "text",
					Text: part.Text,
				}
				mediaContents = append(mediaContents, mediaContent)
			} else if part.InlineData != nil {
				mediaContent := dto.MediaContent{
					Type: "image_url",
					ImageUrl: &dto.MessageImageUrl{
						Url:      fmt.Sprintf("data:%s;base64,%s", part.InlineData.MimeType, part.InlineData.Data),
						Detail:   "auto",
						MimeType: part.InlineData.MimeType,
					},
				}
				mediaContents = append(mediaContents, mediaContent)
			} else if part.FileData != nil {
				mediaContent := dto.MediaContent{
					Type: "image_url",
					ImageUrl: &dto.MessageImageUrl{
						Url:      part.FileData.FileUri,
						Detail:   "auto",
						MimeType: part.FileData.MimeType,
					},
				}
				mediaContents = append(mediaContents, mediaContent)
			} else if part.FunctionCall != nil {
				// 处理 Gemini 的工具调用
				toolCall := dto.ToolCallRequest{
					ID:   fmt.Sprintf("call_%d", len(toolCalls)+1), // 生成唯一ID
					Type: "function",
					Function: dto.FunctionRequest{
						Name:      part.FunctionCall.FunctionName,
						Arguments: toJSONString(part.FunctionCall.Arguments),
					},
				}
				toolCalls = append(toolCalls, toolCall)
			} else if part.FunctionResponse != nil {
				// 处理 Gemini 的工具响应，创建单独的 tool 消息
				toolMessage := dto.Message{
					Role:       "tool",
					ToolCallId: fmt.Sprintf("call_%d", len(toolCalls)), // 使用对应的调用ID
				}
				toolMessage.SetStringContent(toJSONString(part.FunctionResponse.Response))
				messages = append(messages, toolMessage)
			}
		}

		// 设置消息内容
		if len(toolCalls) > 0 {
			// 如果有工具调用，设置工具调用
			message.SetToolCalls(toolCalls)
		} else if len(mediaContents) == 1 && mediaContents[0].Type == "text" {
			// 如果只有一个文本内容，直接设置字符串
			message.Content = mediaContents[0].Text
		} else if len(mediaContents) > 0 {
			// 如果有多个内容或包含媒体，设置为数组
			message.SetMediaContent(mediaContents)
		}

		// 只有当消息有内容或工具调用时才添加
		if len(message.ParseContent()) > 0 || len(message.ToolCalls) > 0 {
			messages = append(messages, message)
		}
	}

	openaiRequest.Messages = messages

	if geminiRequest.GenerationConfig.Temperature != nil {
		openaiRequest.Temperature = geminiRequest.GenerationConfig.Temperature
	}
	if geminiRequest.GenerationConfig.TopP != nil && *geminiRequest.GenerationConfig.TopP > 0 {
		openaiRequest.TopP = lo.ToPtr(*geminiRequest.GenerationConfig.TopP)
	}
	if geminiRequest.GenerationConfig.TopK != nil && *geminiRequest.GenerationConfig.TopK > 0 {
		openaiRequest.TopK = lo.ToPtr(int(*geminiRequest.GenerationConfig.TopK))
	}
	if geminiRequest.GenerationConfig.MaxOutputTokens != nil && *geminiRequest.GenerationConfig.MaxOutputTokens > 0 {
		openaiRequest.MaxTokens = lo.ToPtr(*geminiRequest.GenerationConfig.MaxOutputTokens)
	}
	// gemini stop sequences 最多 5 个，openai stop 最多 4 个
	if len(geminiRequest.GenerationConfig.StopSequences) > 0 {
		openaiRequest.Stop = geminiRequest.GenerationConfig.StopSequences[:4]
	}
	if geminiRequest.GenerationConfig.CandidateCount != nil && *geminiRequest.GenerationConfig.CandidateCount > 0 {
		openaiRequest.N = lo.ToPtr(*geminiRequest.GenerationConfig.CandidateCount)
	}

	// 转换工具调用
	if len(geminiRequest.GetTools()) > 0 {
		var tools []dto.ToolCallRequest
		for _, tool := range geminiRequest.GetTools() {
			if tool.FunctionDeclarations != nil {
				functionDeclarations, err := common.Any2Type[[]dto.FunctionRequest](tool.FunctionDeclarations)
				if err != nil {
					common.SysError(fmt.Sprintf("failed to parse gemini function declarations: %v (type=%T)", err, tool.FunctionDeclarations))
					continue
				}
				for _, function := range functionDeclarations {
					openAITool := dto.ToolCallRequest{
						Type: "function",
						Function: dto.FunctionRequest{
							Name:        function.Name,
							Description: function.Description,
							Parameters:  function.Parameters,
						},
					}
					tools = append(tools, openAITool)
				}
			}
		}
		if len(tools) > 0 {
			openaiRequest.Tools = tools
		}
	}

	// gemini system instructions
	if geminiRequest.SystemInstructions != nil {
		// 将系统指令作为第一条消息插入
		systemMessage := dto.Message{
			Role:    "system",
			Content: extractTextFromGeminiParts(geminiRequest.SystemInstructions.Parts),
		}
		openaiRequest.Messages = append([]dto.Message{systemMessage}, openaiRequest.Messages...)
	}

	return openaiRequest, nil
}

func convertGeminiRoleToOpenAI(geminiRole string) string {
	switch geminiRole {
	case "user":
		return "user"
	case "model":
		return "assistant"
	case "function":
		return "function"
	default:
		return "user"
	}
}

func extractTextFromGeminiParts(parts []dto.GeminiPart) string {
	var texts []string
	for _, part := range parts {
		if part.Text != "" {
			texts = append(texts, part.Text)
		}
	}
	return strings.Join(texts, "\n")
}

// ResponseOpenAI2Gemini 将 OpenAI 响应转换为 Gemini 格式
func ResponseOpenAI2Gemini(openAIResponse *dto.OpenAITextResponse, info *relaycommon.RelayInfo) *dto.GeminiChatResponse {
	geminiResponse := &dto.GeminiChatResponse{
		Candidates: make([]dto.GeminiChatCandidate, 0, len(openAIResponse.Choices)),
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:     openAIResponse.PromptTokens,
			CandidatesTokenCount: openAIResponse.CompletionTokens,
			TotalTokenCount:      openAIResponse.PromptTokens + openAIResponse.CompletionTokens,
		},
	}

	for _, choice := range openAIResponse.Choices {
		candidate := dto.GeminiChatCandidate{
			Index:         int64(choice.Index),
			SafetyRatings: []dto.GeminiChatSafetyRating{},
		}

		// 设置结束原因
		var finishReason string
		switch choice.FinishReason {
		case "stop":
			finishReason = "STOP"
		case "length":
			finishReason = "MAX_TOKENS"
		case "content_filter":
			finishReason = "SAFETY"
		case "tool_calls":
			finishReason = "STOP"
		default:
			finishReason = "STOP"
		}
		candidate.FinishReason = &finishReason

		// 转换消息内容
		content := dto.GeminiChatContent{
			Role:  "model",
			Parts: make([]dto.GeminiPart, 0),
		}

		// 处理工具调用
		toolCalls := choice.Message.ParseToolCalls()
		if len(toolCalls) > 0 {
			for _, toolCall := range toolCalls {
				// 解析参数
				var args map[string]interface{}
				if toolCall.Function.Arguments != "" {
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
						args = map[string]interface{}{"arguments": toolCall.Function.Arguments}
					}
				} else {
					args = make(map[string]interface{})
				}

				part := dto.GeminiPart{
					FunctionCall: &dto.FunctionCall{
						FunctionName: toolCall.Function.Name,
						Arguments:    args,
					},
				}
				content.Parts = append(content.Parts, part)
			}
		} else {
			// 处理文本内容
			textContent := choice.Message.StringContent()
			if textContent != "" {
				part := dto.GeminiPart{
					Text: textContent,
				}
				content.Parts = append(content.Parts, part)
			}
		}

		candidate.Content = content
		geminiResponse.Candidates = append(geminiResponse.Candidates, candidate)
	}

	return geminiResponse
}

// StreamResponseOpenAI2Gemini 将 OpenAI 流式响应转换为 Gemini 格式
func StreamResponseOpenAI2Gemini(openAIResponse *dto.ChatCompletionsStreamResponse, info *relaycommon.RelayInfo) *dto.GeminiChatResponse {
	// 检查是否有实际内容或结束标志
	hasContent := false
	hasFinishReason := false
	for _, choice := range openAIResponse.Choices {
		if len(choice.Delta.GetContentString()) > 0 || (choice.Delta.ToolCalls != nil && len(choice.Delta.ToolCalls) > 0) {
			hasContent = true
		}
		if choice.FinishReason != nil {
			hasFinishReason = true
		}
	}

	// 如果没有实际内容且没有结束标志，跳过。主要针对 openai 流响应开头的空数据
	if !hasContent && !hasFinishReason {
		return nil
	}

	geminiResponse := &dto.GeminiChatResponse{
		Candidates: make([]dto.GeminiChatCandidate, 0, len(openAIResponse.Choices)),
		UsageMetadata: dto.GeminiUsageMetadata{
			PromptTokenCount:     info.GetEstimatePromptTokens(),
			CandidatesTokenCount: 0, // 流式响应中可能没有完整的 usage 信息
			TotalTokenCount:      info.GetEstimatePromptTokens(),
		},
	}

	if openAIResponse.Usage != nil {
		geminiResponse.UsageMetadata.PromptTokenCount = openAIResponse.Usage.PromptTokens
		geminiResponse.UsageMetadata.CandidatesTokenCount = openAIResponse.Usage.CompletionTokens
		geminiResponse.UsageMetadata.TotalTokenCount = openAIResponse.Usage.TotalTokens
	}

	for _, choice := range openAIResponse.Choices {
		candidate := dto.GeminiChatCandidate{
			Index:         int64(choice.Index),
			SafetyRatings: []dto.GeminiChatSafetyRating{},
		}

		// 设置结束原因
		if choice.FinishReason != nil {
			var finishReason string
			switch *choice.FinishReason {
			case "stop":
				finishReason = "STOP"
			case "length":
				finishReason = "MAX_TOKENS"
			case "content_filter":
				finishReason = "SAFETY"
			case "tool_calls":
				finishReason = "STOP"
			default:
				finishReason = "STOP"
			}
			candidate.FinishReason = &finishReason
		}

		// 转换消息内容
		content := dto.GeminiChatContent{
			Role:  "model",
			Parts: make([]dto.GeminiPart, 0),
		}

		// 处理工具调用
		if choice.Delta.ToolCalls != nil {
			for _, toolCall := range choice.Delta.ToolCalls {
				// 解析参数
				var args map[string]interface{}
				if toolCall.Function.Arguments != "" {
					if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
						args = map[string]interface{}{"arguments": toolCall.Function.Arguments}
					}
				} else {
					args = make(map[string]interface{})
				}

				part := dto.GeminiPart{
					FunctionCall: &dto.FunctionCall{
						FunctionName: toolCall.Function.Name,
						Arguments:    args,
					},
				}
				content.Parts = append(content.Parts, part)
			}
		} else {
			// 处理文本内容
			textContent := choice.Delta.GetContentString()
			if textContent != "" {
				part := dto.GeminiPart{
					Text: textContent,
				}
				content.Parts = append(content.Parts, part)
			}
		}

		candidate.Content = content
		geminiResponse.Candidates = append(geminiResponse.Candidates, candidate)
	}

	return geminiResponse
}
