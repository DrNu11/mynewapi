package model

import (
	"fmt"
	"net"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// MaxSuccessfulRegistersPerIP 同一 IP 成功注册达到这个数量后封禁该 IP 下账号并拒绝再注册。
const MaxSuccessfulRegistersPerIP = 10

// BlockedRegisterIP 被连续注册滥用后拉黑的 IP。
type BlockedRegisterIP struct {
	IP        string `json:"ip" gorm:"primaryKey;type:varchar(64)"`
	Reason    string `json:"reason" gorm:"type:varchar(255)"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime"`
}

func (BlockedRegisterIP) TableName() string {
	return "blocked_register_ips"
}

func NormalizeRegisterIP(ip string) string {
	ip = strings.TrimSpace(ip)
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	return ip
}

func isCountableRegisterIP(ip string) bool {
	ip = NormalizeRegisterIP(ip)
	if ip == "" || ip == "127.0.0.1" || ip == "::1" || ip == "localhost" {
		return false
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	return !parsed.IsLoopback() && !parsed.IsUnspecified()
}

func CountUsersByRegisterIP(ip string) (int64, error) {
	ip = NormalizeRegisterIP(ip)
	if !isCountableRegisterIP(ip) {
		return 0, nil
	}
	var n int64
	err := DB.Model(&User{}).Where("register_ip = ?", ip).Count(&n).Error
	return n, err
}

func IsRegisterIPBlocked(ip string) (bool, error) {
	ip = NormalizeRegisterIP(ip)
	if !isCountableRegisterIP(ip) {
		return false, nil
	}
	var blocked BlockedRegisterIP
	err := DB.Where("ip = ?", ip).First(&blocked).Error
	if err == nil {
		return true, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return false, err
	}
	n, err := CountUsersByRegisterIP(ip)
	if err != nil {
		return false, err
	}
	return n >= MaxSuccessfulRegistersPerIP, nil
}

func BlockRegisterIP(ip, reason string) error {
	ip = NormalizeRegisterIP(ip)
	if !isCountableRegisterIP(ip) {
		return nil
	}
	row := BlockedRegisterIP{IP: ip, Reason: reason, CreatedAt: common.GetTimestamp()}
	return DB.Where("ip = ?", ip).FirstOrCreate(&row).Error
}

func BanUsersByRegisterIP(ip, reason string) (int64, error) {
	ip = NormalizeRegisterIP(ip)
	if !isCountableRegisterIP(ip) {
		return 0, nil
	}
	var users []User
	if err := DB.Select("id", "remark").Where("register_ip = ? AND status = ?", ip, common.UserStatusEnabled).Find(&users).Error; err != nil {
		return 0, err
	}
	if len(users) == 0 {
		return 0, nil
	}
	ids := make([]int, 0, len(users))
	if reason == "" {
		reason = "banned same-ip register flood"
	}
	for _, u := range users {
		ids = append(ids, u.Id)
		remark := strings.TrimSpace(u.Remark + " | " + reason)
		if err := DB.Model(&User{}).Where("id = ?", u.Id).Updates(map[string]any{
			"status": common.UserStatusDisabled,
			"remark": remark,
		}).Error; err != nil {
			return 0, err
		}
	}
	if err := DB.Model(&Token{}).Where("user_id IN ? AND status = ?", ids, common.TokenStatusEnabled).
		Update("status", common.TokenStatusDisabled).Error; err != nil {
		return 0, err
	}
	for _, id := range ids {
		_ = InvalidateUserCache(id)
	}
	var tokens []Token
	if err := DB.Select("key").Where("user_id IN ?", ids).Find(&tokens).Error; err == nil {
		for _, token := range tokens {
			_ = cacheDeleteToken(token.Key)
		}
	}
	return int64(len(ids)), nil
}

func EnforceRegisterIPLimit(ip string) error {
	ip = NormalizeRegisterIP(ip)
	if !isCountableRegisterIP(ip) {
		return nil
	}
	n, err := CountUsersByRegisterIP(ip)
	if err != nil {
		return err
	}
	if n < MaxSuccessfulRegistersPerIP {
		return nil
	}
	reason := fmt.Sprintf("banned same-ip register flood (%d)", n)
	if err := BlockRegisterIP(ip, reason); err != nil {
		return err
	}
	_, err = BanUsersByRegisterIP(ip, reason)
	return err
}
