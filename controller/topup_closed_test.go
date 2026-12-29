package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestTopUpClosedBlocksNewOrdersButKeepsEpayCallback(t *testing.T) {
	setting := operation_setting.GetPaymentSetting()
	originalSetting := *setting
	originalAddress, originalID, originalKey := operation_setting.PayAddress, operation_setting.EpayId, operation_setting.EpayKey
	originalMethods := operation_setting.PayMethods
	t.Cleanup(func() {
		*setting = originalSetting
		operation_setting.PayAddress, operation_setting.EpayId, operation_setting.EpayKey = originalAddress, originalID, originalKey
		operation_setting.PayMethods = originalMethods
	})
	setting.ComplianceConfirmed = true
	setting.ComplianceTermsVersion = operation_setting.CurrentComplianceTermsVersion
	setting.EpaySignType = operation_setting.EpaySignTypeMD5
	operation_setting.PayAddress = "https://pay.example.com"
	operation_setting.EpayId = "epay_id"
	operation_setting.EpayKey = "epay_key"
	operation_setting.PayMethods = []map[string]string{{"type": "alipay"}}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/pay", RequireTopUpOpen(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	pay := func() int {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/pay", nil))
		return recorder.Code
	}

	setting.TopUpClosed = false
	require.Equal(t, http.StatusNoContent, pay())

	setting.TopUpClosed = true
	require.Equal(t, http.StatusForbidden, pay())
	require.True(t, isEpayWebhookEnabled())
}
