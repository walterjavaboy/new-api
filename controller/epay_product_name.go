package controller

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

func epayTopUpProductName(amount int64) string {
	if common.SystemName != "Wisglow Token" {
		return fmt.Sprintf("TUC%d", amount)
	}
	switch operation_setting.GetQuotaDisplayType() {
	case operation_setting.QuotaDisplayTypeCNY:
		return fmt.Sprintf("Wisglow Token AI 模型调用服务充值 %d 元", amount)
	case operation_setting.QuotaDisplayTypeTokens:
		return fmt.Sprintf("Wisglow Token AI 模型调用服务充值 %d Token", amount)
	default:
		return fmt.Sprintf("Wisglow Token AI 模型调用服务充值 %d", amount)
	}
}

func epaySubscriptionProductName(title string) string {
	if common.SystemName == "Wisglow Token" {
		return "Wisglow Token AI 模型调用服务订阅 " + strings.TrimSpace(title)
	}
	return fmt.Sprintf("SUB:%s", title)
}
