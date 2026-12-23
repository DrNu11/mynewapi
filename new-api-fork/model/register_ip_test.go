package model

import (
	"fmt"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/require"
)

func TestRegisterIPLimitBlocksTenthAccountAndBansTheRest(t *testing.T) {
	ip := "203.0.113.10"
	DB.Where("register_ip = ?", ip).Delete(&User{})
	DB.Where("ip = ?", ip).Delete(&BlockedRegisterIP{})

	for i := 0; i < MaxSuccessfulRegistersPerIP-1; i++ {
		user := User{
			Username:   fmt.Sprintf("ipuser%02d", i),
			Password:   "password1",
			AffCode:    fmt.Sprintf("ip%02d", i),
			Role:       common.RoleCommonUser,
			Status:     common.UserStatusEnabled,
			RegisterIp: ip,
		}
		require.NoError(t, DB.Create(&user).Error)
	}

	blocked, err := IsRegisterIPBlocked(ip)
	require.NoError(t, err)
	require.False(t, blocked)

	tenth := User{
		Username:   "ipusertenth",
		Password:   "password1",
		AffCode:    "iptenth",
		Role:       common.RoleCommonUser,
		Status:     common.UserStatusEnabled,
		RegisterIp: ip,
	}
	require.NoError(t, DB.Create(&tenth).Error)
	require.NoError(t, EnforceRegisterIPLimit(ip))

	blocked, err = IsRegisterIPBlocked(ip)
	require.NoError(t, err)
	require.True(t, blocked)

	var enabled int64
	require.NoError(t, DB.Model(&User{}).Where("register_ip = ? AND status = ?", ip, common.UserStatusEnabled).Count(&enabled).Error)
	require.Equal(t, int64(0), enabled)

	var banned BlockedRegisterIP
	require.NoError(t, DB.Where("ip = ?", ip).First(&banned).Error)
	require.Equal(t, ip, banned.IP)
}

func TestLoopbackRegisterIPIsNotCounted(t *testing.T) {
	blocked, err := IsRegisterIPBlocked("127.0.0.1")
	require.NoError(t, err)
	require.False(t, blocked)
	n, err := CountUsersByRegisterIP("127.0.0.1")
	require.NoError(t, err)
	require.Equal(t, int64(0), n)
}
