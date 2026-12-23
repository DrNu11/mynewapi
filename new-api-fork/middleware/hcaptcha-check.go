package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

const (
	hcaptchaSessionEmailKey = "hcaptcha_register_email"
	hcaptchaSessionAtKey    = "hcaptcha_register_at"
	hcaptchaRegisterTTLSec  = 600 // 10 minutes
)

var (
	hcaptchaVerifyEndpoint = "https://api.hcaptcha.com/siteverify"
	hcaptchaHTTPClient     = &http.Client{Timeout: 10 * time.Second}
)

type hcaptchaVerifyResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"`
}

func extractHCaptchaToken(c *gin.Context) string {
	token := strings.TrimSpace(c.Query("hcaptcha"))
	if token == "" {
		token = strings.TrimSpace(c.GetHeader("X-HCaptcha-Token"))
	}
	return token
}

func verifyHCaptchaToken(token string, remoteIP string) (bool, []string, error) {
	if strings.TrimSpace(common.HCaptchaSecretKey) == "" {
		return false, nil, errors.New("hCaptcha Secret Key 未配置")
	}
	form := url.Values{
		"secret":   {strings.TrimSpace(common.HCaptchaSecretKey)},
		"response": {token},
		"remoteip": {remoteIP},
	}
	if siteKey := strings.TrimSpace(common.HCaptchaSiteKey); siteKey != "" {
		form.Set("sitekey", siteKey)
	}
	rawRes, err := hcaptchaHTTPClient.PostForm(hcaptchaVerifyEndpoint, form)
	if err != nil {
		return false, nil, err
	}
	defer rawRes.Body.Close()

	var res hcaptchaVerifyResponse
	if err := json.NewDecoder(rawRes.Body).Decode(&res); err != nil {
		return false, nil, err
	}
	return res.Success, res.ErrorCodes, nil
}

func abortHCaptcha(c *gin.Context, message string) {
	c.JSON(http.StatusOK, gin.H{
		"success": false,
		"message": message,
	})
	c.Abort()
}

func peekRegisterEmail(c *gin.Context) string {
	if c.Request == nil || c.Request.Body == nil {
		return ""
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil {
		return ""
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	var payload struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(payload.Email))
}

func hasValidRegisterHCaptchaSession(session sessions.Session, email string) bool {
	if email == "" {
		return false
	}
	verifiedEmail, ok := session.Get(hcaptchaSessionEmailKey).(string)
	if !ok || verifiedEmail == "" || verifiedEmail != email {
		return false
	}
	var verifiedAt int64
	switch v := session.Get(hcaptchaSessionAtKey).(type) {
	case int64:
		verifiedAt = v
	case int:
		verifiedAt = int64(v)
	case float64:
		verifiedAt = int64(v)
	default:
		return false
	}
	now := time.Now().Unix()
	return verifiedAt > 0 && now-verifiedAt >= 0 && now-verifiedAt <= hcaptchaRegisterTTLSec
}

// HCaptchaVerificationEmailCheck protects unauthenticated /api/verification (registration email code).
// Logged-in users binding their email in profile are allowed through without hCaptcha.
func HCaptchaVerificationEmailCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.HCaptchaCheckEnabled {
			c.Next()
			return
		}
		session := sessions.Default(c)
		if session.Get("id") != nil {
			c.Next()
			return
		}
		token := extractHCaptchaToken(c)
		if token == "" {
			abortHCaptcha(c, "请先完成 hCaptcha 人机验证")
			return
		}
		ok, codes, err := verifyHCaptchaToken(token, c.ClientIP())
		if err != nil {
			common.SysLog(fmt.Sprintf("hCaptcha verify error (verification): %v", err))
			abortHCaptcha(c, "hCaptcha 验证服务暂时不可用，请稍后重试")
			return
		}
		if !ok {
			common.SysLog(fmt.Sprintf("hCaptcha verify failed (verification): %v", codes))
			abortHCaptcha(c, "hCaptcha 人机验证失败，请刷新重试！")
			return
		}
		email := strings.ToLower(strings.TrimSpace(c.Query("email")))
		if email != "" {
			session.Set(hcaptchaSessionEmailKey, email)
			session.Set(hcaptchaSessionAtKey, time.Now().Unix())
			_ = session.Save()
		}
		c.Next()
	}
}

// HCaptchaRegisterCheck protects POST /api/user/register.
// If email verification is enabled and the user just passed hCaptcha on /api/verification
// for the exact same email within 10 minutes, allow registration without forcing a second solve.
func HCaptchaRegisterCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.HCaptchaCheckEnabled {
			c.Next()
			return
		}
		session := sessions.Default(c)
		if common.EmailVerificationEnabled {
			email := peekRegisterEmail(c)
			if hasValidRegisterHCaptchaSession(session, email) {
				c.Next()
				return
			}
		}
		token := extractHCaptchaToken(c)
		if token == "" {
			abortHCaptcha(c, "请先完成 hCaptcha 人机验证")
			return
		}
		ok, codes, err := verifyHCaptchaToken(token, c.ClientIP())
		if err != nil {
			common.SysLog(fmt.Sprintf("hCaptcha verify error (register): %v", err))
			abortHCaptcha(c, "hCaptcha 验证服务暂时不可用，请稍后重试")
			return
		}
		if !ok {
			common.SysLog(fmt.Sprintf("hCaptcha verify failed (register): %v", codes))
			abortHCaptcha(c, "hCaptcha 人机验证失败，请刷新重试！")
			return
		}
		c.Next()
	}
}

// HCaptchaCheckinCheck protects POST /api/user/checkin. Always requires a fresh hCaptcha token.
func HCaptchaCheckinCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.HCaptchaCheckEnabled {
			c.Next()
			return
		}
		token := extractHCaptchaToken(c)
		if token == "" {
			abortHCaptcha(c, "请先完成 hCaptcha 人机验证")
			return
		}
		ok, codes, err := verifyHCaptchaToken(token, c.ClientIP())
		if err != nil {
			common.SysLog(fmt.Sprintf("hCaptcha verify error (checkin): %v", err))
			abortHCaptcha(c, "hCaptcha 验证服务暂时不可用，请稍后重试")
			return
		}
		if !ok {
			common.SysLog(fmt.Sprintf("hCaptcha verify failed (checkin): %v", codes))
			abortHCaptcha(c, "hCaptcha 人机验证失败，请刷新重试！")
			return
		}
		c.Next()
	}
}
