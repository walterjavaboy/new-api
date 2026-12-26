package controller

import (
	"bytes"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEpayCallbacksVerifyMerchantAndAmount(t *testing.T) {
	for _, paymentMethod := range []string{"alipay", "wxpay"} {
		testEpayCallbacks(t, paymentMethod)
	}
}

func testEpayCallbacks(t *testing.T, paymentMethod string) {
	otherMethod := "wxpay"
	if paymentMethod == "wxpay" {
		otherMethod = "alipay"
	}
	for _, mode := range []string{epay.SignTypeMD5, epay.SignTypeRSA} {
		for _, endpoint := range []struct {
			path    string
			handler gin.HandlerFunc
		}{
			{"/api/user/epay/notify", EpayNotify},
			{"/api/subscription/epay/notify", SubscriptionEpayNotify},
			{"/api/subscription/epay/return", SubscriptionEpayReturn},
		} {
			t.Run(paymentMethod+"/"+mode+endpoint.path, func(t *testing.T) {
				setupEpayCallbackTest(t)
				originalLogDB := model.LOG_DB
				t.Cleanup(func() { model.LOG_DB = originalLogDB })
				db := setupModelListControllerTestDB(t)
				require.NoError(t, db.AutoMigrate(&model.TopUp{}, &model.SubscriptionPlan{}, &model.SubscriptionOrder{}, &model.UserSubscription{}, &model.Log{}))

				paymentSetting := operation_setting.GetPaymentSetting()
				paymentSetting.EpaySignType = mode
				operation_setting.EpayKey = "test-key"
				config := epay.Config{PartnerID: "epay_id", Key: "test-key"}
				if mode == epay.SignTypeRSA {
					merchantPrivate, merchantPublic := newEpayRSAKeyPairForTest(t)
					platformPrivate, platformPublic := newEpayRSAKeyPairForTest(t)
					paymentSetting.EpayMerchantPrivateKey = merchantPrivate
					paymentSetting.EpayPlatformPublicKey = platformPublic
					config = epay.Config{
						PartnerID: "epay_id", SignType: epay.SignTypeRSA,
						MerchantPrivateKey: platformPrivate, PlatformPublicKey: merchantPublic,
					}
				}

				user := model.User{Id: 1, Username: "epay-security-user", Status: common.UserStatusEnabled}
				require.NoError(t, db.Create(&user).Error)
				subscription := endpoint.path != "/api/user/epay/notify"
				tradeNo := "epay-security-order"
				if subscription {
					plan := model.SubscriptionPlan{
						Id: 1, Title: "Plan", PriceAmount: 9.996, Currency: "CNY",
						DurationUnit: model.SubscriptionDurationMonth, DurationValue: 1,
						Enabled: true, TotalAmount: 1000,
					}
					require.NoError(t, db.Create(&plan).Error)
					require.NoError(t, db.Create(&model.SubscriptionOrder{
						UserId: 1, PlanId: 1, Money: 9.996, TradeNo: tradeNo,
						PaymentMethod: paymentMethod, PaymentProvider: model.PaymentProviderEpay,
						Status: common.TopUpStatusPending,
					}).Error)
				} else {
					require.NoError(t, db.Create(&model.TopUp{
						UserId: 1, Amount: 2, Money: 9.996, TradeNo: tradeNo,
						PaymentMethod: paymentMethod, PaymentProvider: model.PaymentProviderEpay,
						Status: common.TopUpStatusPending,
					}).Error)
				}

				var logs bytes.Buffer
				oldOut, oldErr := gin.DefaultWriter, gin.DefaultErrorWriter
				gin.DefaultWriter, gin.DefaultErrorWriter = &logs, &logs
				t.Cleanup(func() {
					gin.DefaultWriter, gin.DefaultErrorWriter = oldOut, oldErr
				})
				router := gin.New()
				middleware.SetUpLogger(router)
				router.Any(endpoint.path, endpoint.handler)

				var signatures []string
				send := func(method string, changes map[string]string) {
					fields := map[string]string{
						"type": paymentMethod, "money": "10.00", "name": "private-payment-product",
						"out_trade_no": tradeNo, "trade_status": epay.StatusTradeSuccess,
					}
					maps.Copy(fields, changes)
					signer := config
					if pid, ok := changes["pid"]; ok {
						signer.PartnerID = pid
					}
					platform, err := epay.NewClient(&signer, "https://pay.example.com")
					require.NoError(t, err)
					signed, err := platform.SignParams(fields)
					require.NoError(t, err)
					signatures = append(signatures, signed["sign"])
					values := url.Values{}
					for key, value := range signed {
						values.Set(key, value)
					}
					req := httptest.NewRequest(method, endpoint.path+"?"+values.Encode(), nil)
					if method == http.MethodPost {
						req = httptest.NewRequest(http.MethodPost, endpoint.path, strings.NewReader(values.Encode()))
						req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					}
					rec := httptest.NewRecorder()
					router.ServeHTTP(rec, req)
					if endpoint.path == "/api/subscription/epay/return" {
						want := "https://dashboard.example.com/wallet?pay=success"
						if len(changes) > 0 {
							want = "https://dashboard.example.com/wallet?pay=fail"
						}
						assert.Equal(t, http.StatusFound, rec.Code)
						assert.Equal(t, want, rec.Header().Get("Location"))
					} else {
						want := "success"
						if len(changes) > 0 {
							want = "fail"
						}
						assert.Equal(t, want, rec.Body.String())
					}
				}

				state := func() (string, int, int64) {
					var current model.User
					require.NoError(t, db.First(&current, 1).Error)
					var count int64
					require.NoError(t, db.Model(&model.UserSubscription{}).Count(&count).Error)
					if subscription {
						var order model.SubscriptionOrder
						require.NoError(t, db.Where("trade_no = ?", tradeNo).First(&order).Error)
						return order.Status, current.Quota, count
					}
					var order model.TopUp
					require.NoError(t, db.Where("trade_no = ?", tradeNo).First(&order).Error)
					return order.Status, current.Quota, count
				}

				invalid := []map[string]string{
					{"money": "0.01"}, {"money": "10.01"}, {"money": ""},
					{"money": "-10.00"}, {"money": "10.000"}, {"money": "NaN"},
				}
				invalid = append(invalid, map[string]string{"type": otherMethod}, map[string]string{"type": ""})
				invalid = append(invalid, map[string]string{"pid": "other"}, map[string]string{"pid": ""})
				for _, method := range []string{http.MethodGet, http.MethodPost} {
					for _, changes := range invalid {
						send(method, changes)
						status, quota, count := state()
						assert.Equal(t, common.TopUpStatusPending, status)
						assert.Zero(t, quota)
						assert.Zero(t, count)
					}
				}

				send(http.MethodPost, nil)
				status, quota, count := state()
				assert.Equal(t, common.TopUpStatusSuccess, status)
				if subscription {
					assert.EqualValues(t, 1, count)
					assert.Zero(t, quota)
				} else {
					assert.Equal(t, int(2*common.QuotaPerUnit), quota)
				}
				send(http.MethodGet, nil)
				send(http.MethodGet, map[string]string{"money": "0.01"})
				send(http.MethodPost, map[string]string{"type": otherMethod})
				_, repeatedQuota, repeatedCount := state()
				assert.Equal(t, quota, repeatedQuota)
				assert.Equal(t, count, repeatedCount)

				output := logs.String()
				assert.Contains(t, output, endpoint.path)
				assert.NotContains(t, output, "private-payment-product")
				for _, signature := range signatures {
					assert.NotContains(t, output, signature)
					assert.NotContains(t, output, url.QueryEscape(signature))
				}
			})
		}
	}
}
