package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func setupHCaptchaTestRouter(t *testing.T, verifyHandler http.HandlerFunc) (*gin.Engine, func()) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	srv := httptest.NewServer(verifyHandler)
	oldEndpoint := hcaptchaVerifyEndpoint
	oldEnabled := common.HCaptchaCheckEnabled
	oldSiteKey := common.HCaptchaSiteKey
	oldSecretKey := common.HCaptchaSecretKey
	oldEmailVer := common.EmailVerificationEnabled

	hcaptchaVerifyEndpoint = srv.URL
	common.HCaptchaCheckEnabled = true
	common.HCaptchaSiteKey = "e74cf42a-4b0e-4558-af4e-7ab46304c712"
	common.HCaptchaSecretKey = "ES_test_secret"
	common.EmailVerificationEnabled = true

	r := gin.New()
	store := cookie.NewStore([]byte("test-secret-key"))
	r.Use(sessions.Sessions("session", store))

	r.GET("/api/verification", HCaptchaVerificationEmailCheck(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "sent"})
	})
	r.POST("/api/user/register", HCaptchaRegisterCheck(), func(c *gin.Context) {
		body, _ := io.ReadAll(c.Request.Body)
		c.JSON(http.StatusOK, gin.H{"success": true, "body": string(body)})
	})
	r.POST("/api/user/checkin", HCaptchaCheckinCheck(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "checked_in"})
	})

	cleanup := func() {
		srv.Close()
		hcaptchaVerifyEndpoint = oldEndpoint
		common.HCaptchaCheckEnabled = oldEnabled
		common.HCaptchaSiteKey = oldSiteKey
		common.HCaptchaSecretKey = oldSecretKey
		common.EmailVerificationEnabled = oldEmailVer
	}
	return r, cleanup
}

func TestHCaptchaRegisterAndVerificationFlow(t *testing.T) {
	verifyCalls := 0
	r, cleanup := setupHCaptchaTestRouter(t, func(w http.ResponseWriter, req *http.Request) {
		verifyCalls++
		_ = req.ParseForm()
		if req.FormValue("secret") != "ES_test_secret" || req.FormValue("sitekey") != "e74cf42a-4b0e-4558-af4e-7ab46304c712" {
			t.Errorf("unexpected secret/sitekey in siteverify form")
		}
		if req.FormValue("response") == "good-token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error-codes": []string{"invalid-input-response"}})
	})
	defer cleanup()

	// 1. /api/verification without token -> rejected
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/verification?email=alice@example.com", nil)
	r.ServeHTTP(w, req)
	var res map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if res["success"] != false {
		t.Fatalf("expected verification without token to fail, got %v", res)
	}

	// 2. /api/verification with valid token -> succeeds & stores session email pass
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/verification?email=alice@example.com&hcaptcha=good-token", nil)
	r.ServeHTTP(w, req)
	res = map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if res["success"] != true {
		t.Fatalf("expected verification with valid token to succeed, got %v", res)
	}
	cookies := w.Result().Cookies()

	// 3. /api/user/register with same email and session cookie -> succeeds without double siteverify AND body preserved
	w = httptest.NewRecorder()
	body := `{"username":"alice","email":"alice@example.com","password":"password123"}`
	req = httptest.NewRequest(http.MethodPost, "/api/user/register?hcaptcha=good-token", bytes.NewBufferString(body))
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	r.ServeHTTP(w, req)
	res = map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if res["success"] != true || res["body"] != body {
		t.Fatalf("expected register with verified email session to succeed and preserve body, got %v", res)
	}
	if verifyCalls != 1 {
		t.Fatalf("expected 1 siteverify call (no double-verify of single-use token), got %d", verifyCalls)
	}

	// 4. /api/user/register with DIFFERENT email and bad/no token -> rejected
	w = httptest.NewRecorder()
	otherBody := `{"username":"bob","email":"bob@example.com","password":"password123"}`
	req = httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewBufferString(otherBody))
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	r.ServeHTTP(w, req)
	res = map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if res["success"] != false {
		t.Fatalf("expected register with different email without token to fail, got %v", res)
	}
}

func TestHCaptchaCheckinAlwaysRequiresFreshToken(t *testing.T) {
	r, cleanup := setupHCaptchaTestRouter(t, func(w http.ResponseWriter, req *http.Request) {
		_ = req.ParseForm()
		_ = json.NewEncoder(w).Encode(map[string]any{"success": req.FormValue("response") == "fresh-checkin-token"})
	})
	defer cleanup()

	// Missing token -> rejected
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/user/checkin", nil)
	r.ServeHTTP(w, req)
	var res map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if res["success"] != false {
		t.Fatalf("expected checkin without token to fail, got %v", res)
	}

	// Bad token -> rejected
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/user/checkin?hcaptcha=bad", nil)
	r.ServeHTTP(w, req)
	res = map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if res["success"] != false {
		t.Fatalf("expected checkin with bad token to fail, got %v", res)
	}

	// Valid token -> succeeds
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/user/checkin?hcaptcha=fresh-checkin-token", nil)
	r.ServeHTTP(w, req)
	res = map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &res)
	if res["success"] != true {
		t.Fatalf("expected checkin with valid token to succeed, got %v", res)
	}
}
