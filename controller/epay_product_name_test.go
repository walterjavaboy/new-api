package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/require"
)

func TestEpayProductNames(t *testing.T) {
	previous := common.SystemName
	t.Cleanup(func() { common.SystemName = previous })

	common.SystemName = "New API"
	require.Equal(t, "TUC10", epayTopUpProductName(10))
	require.Equal(t, "SUB:月度套餐", epaySubscriptionProductName("月度套餐"))

	common.SystemName = "Wisglow Token"
	settings := operation_setting.GetGeneralSetting()
	previousDisplay := settings.QuotaDisplayType
	t.Cleanup(func() { settings.QuotaDisplayType = previousDisplay })
	settings.QuotaDisplayType = operation_setting.QuotaDisplayTypeCNY
	require.Equal(t, "Wisglow Token AI 模型调用服务充值 10 元", epayTopUpProductName(10))
	require.Equal(t, "Wisglow Token AI 模型调用服务订阅 月度套餐", epaySubscriptionProductName(" 月度套餐 "))
}
