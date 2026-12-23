package controller

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

type cardActivationRequest struct {
	CardCode string `json:"card_code"`
}

type cardActivationUpstreamResponse struct {
	Success          bool                   `json:"success"`
	AlreadyActivated bool                   `json:"already_activated"`
	Code             string                 `json:"code"`
	Message          string                 `json:"message"`
	Data             map[string]interface{} `json:"data"`
}

// ActivateCard 代理 card 项目的内部激活接口。
// 前端(卡密激活页) → 本接口(需登录) → card /api/internal/card-activation(Bearer) → 复用 redeem。
// 成功后把 data(含 api_key / base_url / category / plan 等)原样透传给前端展示。
func ActivateCard(c *gin.Context) {
	var req cardActivationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorMsg(c, "参数错误")
		return
	}
	req.CardCode = strings.TrimSpace(req.CardCode)
	if req.CardCode == "" {
		common.ApiErrorMsg(c, "请输入卡密")
		return
	}

	resp, err := activateCardUpstream(req.CardCode, c.ClientIP())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if !resp.Success {
		common.ApiErrorMsg(c, normalizeCardActivationMessage(resp.Code, resp.Message))
		return
	}

	common.ApiSuccess(c, gin.H{
		"already_activated": resp.AlreadyActivated,
		"data":              resp.Data,
	})
}

func activateCardUpstream(cardCode string, clientIP string) (*cardActivationUpstreamResponse, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("NASSA_CARDS_INTERNAL_URL")), "/")
	secret := strings.TrimSpace(os.Getenv("NASSA_INTERNAL_API_SECRET"))
	if baseURL == "" || secret == "" {
		return nil, errors.New("卡密激活服务未配置")
	}
	body, err := common.Marshal(map[string]string{
		"card_code": cardCode,
		"client_ip": clientIP,
	})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, baseURL+"/api/internal/card-activation", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+secret)

	client := service.GetHttpClient()
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, errors.New("卡密激活服务暂不可用")
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, errors.New("卡密激活服务响应读取失败")
	}
	var out cardActivationUpstreamResponse
	if err := common.Unmarshal(respBody, &out); err != nil {
		return nil, errors.New("卡密激活服务响应格式错误")
	}
	return &out, nil
}

func normalizeCardActivationMessage(code string, message string) string {
	switch code {
	case "not_found":
		return "卡密不存在"
	case "invalid_card_code":
		return "卡密格式错误"
	case "unauthorized", "internal_secret_missing":
		return "卡密激活服务未配置"
	}
	if strings.TrimSpace(message) == "" {
		return "激活失败,请稍后重试"
	}
	return message
}
