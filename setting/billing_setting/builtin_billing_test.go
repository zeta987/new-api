package billing_setting_test

import (
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/relayconvert"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeminiNanoBanana3BuiltinBilling(t *testing.T) {
	const modelName = "gemini-nano-banana-3"
	require.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(modelName))
	expression, ok := billing_setting.GetBillingExpr(modelName)
	require.True(t, ok)
	usage := relayconvert.UsageFromGeminiMetadata(&dto.GeminiUsageMetadata{
		PromptTokenCount:     1000,
		CandidatesTokenCount: 11440,
		ThoughtsTokenCount:   20,
		CandidatesTokensDetails: []dto.GeminiPromptTokensDetails{
			{Modality: "TEXT", TokenCount: 100},
			{Modality: "IMAGE", TokenCount: 11340},
		},
	}, 0)
	params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expression))
	result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
		ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
	}, params)
	require.NoError(t, err)
	assert.Equal(t, 171300, result.ActualQuotaAfterGroup)
}

func TestGPT6AstraBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
	assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("gpt-6-astra"))
	expression, ok := billing_setting.GetBillingExpr("gpt-6-astra")
	require.True(t, ok)
	for _, alias := range []string{"gpt-6-astra-low", "gpt-6-astra-pro-max", "gpt-6-astra-*"} {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(alias))
		actual, found := billing_setting.GetBillingExpr(alias)
		require.True(t, found)
		assert.Equal(t, expression, actual)
	}

	for _, tc := range []struct {
		name                                       string
		input, output, cached, written, written12h int
		request                                    string
		quota                                      int
	}{
		{"standard", 1000, 100, 0, 0, 0, `{}`, 7500},
		{"client flex cannot discount standard pricing", 1000, 100, 0, 0, 0, `{"service_tier":"flex"}`, 7500},
		{"cache at context boundary", 272000, 1000, 200000, 20000, 0, `{}`, 510000},
		{"whole request above boundary", 272001, 1000, 200000, 20000, 0, `{}`, 1007510},
		// The prompt caching guide example: 4000 of the 7000 writes are 12h.
		{"12h cache writes", 12000, 0, 4000, 7000, 4000, `{}`, 75750},
		{"12h cache writes above boundary", 300000, 0, 200000, 20000, 10000, `{}`, 1375000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usage := &dto.Usage{
				PromptTokens: tc.input, CompletionTokens: tc.output,
				PromptTokensDetails: dto.InputTokenDetails{CachedTokens: tc.cached, CacheWriteTokens: tc.written,
					CacheWriteTokensDetails: &dto.CacheWriteTokenDetails{TTL30mTokens: tc.written - tc.written12h, TTL12hTokens: tc.written12h}},
			}
			params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expression))
			result, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString: expression, GroupRatio: 1, QuotaPerUnit: 500000,
			}, params, billingexpr.RequestInput{Body: []byte(tc.request)})
			require.NoError(t, err)
			assert.Equal(t, tc.quota, result.ActualQuotaAfterGroup)
		})
	}

	t.Run("admin options expose defaults without persisting them", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		controller.GetOptions(ctx)
		var response struct {
			Success bool
			Data    []model.Option
		}
		require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
		require.True(t, response.Success)
		found := map[string]string{}
		for _, option := range response.Data {
			if _, ok := common.OptionMap[option.Key]; ok {
				assert.NotContains(t, found, option.Key)
				var values map[string]string
				require.NoError(t, common.UnmarshalJsonStr(option.Value, &values))
				found[option.Key] = values["gpt-6-astra"]
				assert.Equal(t, `{}`, common.OptionMap[option.Key])
			}
		}
		assert.Equal(t, map[string]string{"billing_setting.billing_mode": "tiered_expr", "billing_setting.billing_expr": expression}, found)
	})

	for _, tc := range []struct {
		name, mode, expr, ratios, prices, wantMode string
	}{
		{"custom expression overrides legacy price", "tiered_expr", "p * 7", `{"gpt-6-astra":8}`, `{}`, "tiered_expr"},
		{"explicit ratio mode", "ratio", "", `{}`, `{}`, "ratio"},
		{"existing free token price", "", "", `{"gpt-6-astra":0}`, `{}`, "ratio"},
		{"existing per-call price", "", "", `{}`, `{"gpt-6-astra":0.1}`, "ratio"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
			if tc.mode != "" {
				settings.BillingMode["gpt-6-astra"] = tc.mode
			}
			if tc.expr != "" {
				settings.BillingExpr["gpt-6-astra"] = tc.expr
			}
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(tc.ratios))
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(tc.prices))
			assert.Equal(t, tc.wantMode, billing_setting.GetBillingMode("gpt-6-astra"))
			actual, ok := billing_setting.GetBillingExpr("gpt-6-astra")
			assert.Equal(t, tc.expr, actual)
			assert.Equal(t, tc.expr != "", ok)
		})
	}
	t.Run("explicit alias and wildcard prices override built-in", func(t *testing.T) {
		*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
		for _, priceKey := range []string{"gpt-6-astra-pro-max", "gpt-6-astra-*"} {
			prices, err := common.Marshal(map[string]float64{priceKey: 0})
			require.NoError(t, err)
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(prices)))
			assert.Equal(t, billing_setting.BillingModeRatio, billing_setting.GetBillingMode("gpt-6-astra-pro-max"))
			_, found := billing_setting.GetBillingExpr("gpt-6-astra-pro-max")
			assert.False(t, found)
		}
	})
}

func TestNewOfficialModelsBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		*settings = saved
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	shortContext := dto.Usage{
		PromptTokens: 272000, CompletionTokens: 1000,
		PromptTokensDetails: dto.InputTokenDetails{
			CachedTokens: 200000, CacheWriteTokens: 20000,
			CacheWriteTokensDetails: &dto.CacheWriteTokenDetails{TTL30mTokens: 10000, TTL12hTokens: 10000},
		},
	}
	longContext := shortContext
	longContext.PromptTokens++

	for _, tc := range []struct {
		name         string
		model, alias string
		usage        dto.Usage
		claude       bool
		wantQuota    int
	}{
		{"6.3 Astra at context boundary", "gpt-6.3-astra", "gpt-6.3-astra-standard-max", shortContext, false, 418000},
		{"6.3 Astra above context boundary", "gpt-6.3-astra", "gpt-6.3-astra-*", longContext, false, 826008},
		{"6.2 Astra at context boundary", "gpt-6.2-astra", "gpt-6.2-astra-pro-max", shortContext, false, 418000},
		{"6.2 Astra above context boundary", "gpt-6.2-astra", "gpt-6.2-astra-*", longContext, false, 826008},
		{"6.2 Sol at context boundary", "gpt-6.2-sol", "gpt-6.2-sol-standard-low", shortContext, false, 104500},
		{"6.2 Sol above context boundary", "gpt-6.2-sol", "gpt-6.2-sol-max", longContext, false, 206502},
		{"sol cache rates", "gpt-6-sol", "gpt-6-sol-pro-max", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200, CacheWriteTokens: 100}}, false, 1345},
		{"sol context boundary", "gpt-6-sol", "gpt-6-sol-high", dto.Usage{PromptTokens: 272000, CompletionTokens: 1000}, false, 277000},
		{"sol long context", "gpt-6-sol", "gpt-6-sol-high", dto.Usage{PromptTokens: 272001, CompletionTokens: 1000}, false, 551502},
		{"luna cache rates", "gpt-6-luna", "gpt-6-luna-none", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200, CacheWriteTokens: 100}}, false, 67},
		{"luna context boundary", "gpt-6-luna", "gpt-6-luna-high", dto.Usage{PromptTokens: 272000, CompletionTokens: 1000}, false, 13850},
		{"luna long context", "gpt-6-luna", "gpt-6-luna-high", dto.Usage{PromptTokens: 272001, CompletionTokens: 1000}, false, 27575},
		{"terra cache rates", "gpt-6.1-terra", "gpt-6.1-terra-pro-max", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200, CacheWriteTokens: 200}}, false, 680},
		{"terra 12h cache writes", "gpt-6.1-terra", "gpt-6.1-terra-none", dto.Usage{PromptTokens: 12000, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 4000, CacheWriteTokens: 7000, CacheWriteTokensDetails: &dto.CacheWriteTokenDetails{TTL30mTokens: 3000, TTL12hTokens: 4000}}}, false, 7475},
		{"terra context boundary", "gpt-6.1-terra", "gpt-6.1-terra-high", dto.Usage{PromptTokens: 272000, CompletionTokens: 1000}, false, 138500},
		{"terra long context", "gpt-6.1-terra", "gpt-6.1-terra-high", dto.Usage{PromptTokens: 272001, CompletionTokens: 1000}, false, 275751},
		{"GLM 5.4 base input", "glm-5.4", "glm-5.4", dto.Usage{PromptTokens: 1000}, false, 700},
		{"GLM 5.4 low with cached input", "glm-5.4", "glm-5.4-low", dto.Usage{PromptTokens: 1000, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}}, false, 586},
		{"GLM 5.4 high output", "glm-5.4", "glm-5.4-high", dto.Usage{CompletionTokens: 1000}, false, 2200},
		{"GLM 5.4 max long context", "glm-5.4", "glm-5.4-max", dto.Usage{PromptTokens: 900000, CompletionTokens: 1000, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200000}}, false, 518200},
		{"opus 5.6 cache rates", "claude-opus-5-6", "claude-opus-5-6-max", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 3470},
		{"opus 5.6 1M context", "claude-opus-5-6", "claude-opus-5-6", dto.Usage{PromptTokens: 1000000, UsageSemantic: "anthropic"}, true, 2000000},
		{"sonnet 5.6 cache rates", "claude-sonnet-5-6", "claude-sonnet-5-6-high", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 1735},
		{"sonnet 5.6 1M context", "claude-sonnet-5-6", "claude-sonnet-5-6", dto.Usage{PromptTokens: 1000000, UsageSemantic: "anthropic"}, true, 1000000},
		{"opus cache rates", "claude-opus-5-5", "claude-opus-5-5-max", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 3470},
		{"opus long context standard rates", "claude-opus-5-5", "claude-opus-5-5-high", dto.Usage{PromptTokens: 300000, CompletionTokens: 1000, UsageSemantic: "anthropic"}, true, 610000},
		{"sonnet 5.5 cache rates", "claude-sonnet-5-5", "claude-sonnet-5-5-high", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 1735},
		{"fable 5.2 cache rates", "claude-fable-5-2", "claude-fable-5-2-max", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 6920},
		{"mythos 5.2 cache rates", "claude-mythos-5-2", "claude-mythos-5-2-high", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 6920},
		{"fable 5.1 cache rates", "claude-fable-5-1", "claude-fable-5-1-max", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 8650},
		{"mythos 5.1 cache rates", "claude-mythos-5-1", "claude-mythos-5-1-high", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 8650},
		{"sonnet 5 dated alias", "claude-sonnet-5", "claude-sonnet-5-20260630-xhigh", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 1745},
		{"fable 5 cache rates", "claude-fable-5", "claude-fable-5-high", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 8725},
		{"mythos 5 cache rates", "claude-mythos-5", "claude-mythos-5", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, true, 8725},
		{"haiku cache rates", "claude-haiku-5-5", "claude-haiku-5-5-low", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200}, ClaudeCacheCreation5mTokens: 400, ClaudeCacheCreation1hTokens: 100}, true, 111},
		{"haiku context boundary counts cache", "claude-haiku-5-5", "claude-haiku-5-5-high", dto.Usage{PromptTokens: 60000, CompletionTokens: 1000, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 40000}}, true, 3450},
		{"haiku long context counts cache", "claude-haiku-5-5", "claude-haiku-5-5-high", dto.Usage{PromptTokens: 60000, CompletionTokens: 1000, UsageSemantic: "anthropic", PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 40002}}, true, 17250},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(tc.alias))
			expression, ok := billing_setting.GetBillingExpr(tc.alias)
			require.True(t, ok)
			params := service.BuildTieredTokenParams(&tc.usage, tc.claude, billingexpr.UsedVars(expression))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, result.ActualQuotaAfterGroup)
		})
	}

	// A default legacy ratio row would take precedence over these built-in prices.
	defaultRatios, err := common.Marshal(ratio_setting.GetDefaultModelRatioMap())
	require.NoError(t, err)
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(defaultRatios)))
	for _, alias := range []string{"gpt-6.2-astra", "gpt-6.2-sol", "claude-sonnet-5", "claude-sonnet-5-high", "claude-fable-5", "claude-fable-5-max", "claude-mythos-5", "claude-mythos-5-1", "glm-5.4", "glm-5.4-max"} {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(alias), alias)
	}
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{"glm-5.4-high":0}`))
	assert.Equal(t, billing_setting.BillingModeRatio, billing_setting.GetBillingMode("glm-5.4-high"))
	assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("glm-5.4-low"))
}

func TestQwen4MaxBuiltinBilling(t *testing.T) {
	for _, tc := range []struct {
		name, model, usageJSON string
		wantQuota              int
	}{
		{"uncached long prompt", "qwen4-max", `{"prompt_tokens":800000,"completion_tokens":2000}`, 604500},
		{"chat cache split", "qwen4-max-high", `{"prompt_tokens":10000,"completion_tokens":2000,"prompt_tokens_details":{"cached_tokens":2000,"cache_write_tokens":2000,"cache_creation_input_tokens":2000,"cache_creation":{"ephemeral_5m_input_tokens":1000,"ephemeral_1h_input_tokens":1000}}}`, 11513},
		{"responses cache split", "qwen4-max-max", `{"input_tokens":10000,"output_tokens":2000,"input_tokens_details":{"cached_tokens":2000,"cache_write_tokens":2000,"cache_write_tokens_details":{"ttl_5m_tokens":1000,"ttl_1h_tokens":1000}}}`, 11513},
		{"inconsistent cache split", "qwen4-max-low", `{"prompt_tokens":10000,"completion_tokens":2000,"prompt_tokens_details":{"cache_write_tokens":1000,"cache_creation":{"ephemeral_1h_input_tokens":9000}}}`, 12750},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw dto.Usage
			require.NoError(t, common.UnmarshalJsonStr(tc.usageJSON, &raw))
			var usage dto.Usage
			if raw.InputTokens != 0 {
				service.ApplyResponsesUsage(&usage, &raw)
			} else {
				dto.MergeUsageNonZero(&usage, &raw)
			}
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(tc.model))
			expression, ok := billing_setting.GetBillingExpr(tc.model)
			require.True(t, ok)
			params := service.BuildTieredTokenParams(&usage, false, billingexpr.UsedVars(expression))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, result.ActualQuotaAfterGroup)
		})
	}
}

func TestGeminiArgonBuiltinBillingAndOverrides(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		*settings = saved
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
	wantExpression := `tier("standard", p * 4 + c * 20 + cr * 0.2)`
	hydrogenExpression := `tier("standard", p * 1.5 + c * 7.5 + cr * 0.075)`
	neonExpression := `tier("standard", p * 3 + c * 15 + cr * 0.15)`
	for _, tc := range []struct {
		name       string
		expression string
		quota      int
	}{
		{"gemini-4-argon", wantExpression, 2620},
		{"gemini-4-argon-low", wantExpression, 2620},
		{"gemini-4-argon-medium", wantExpression, 2620},
		{"gemini-4-argon-high", wantExpression, 2620},
		{"gemini-4-carbon", wantExpression, 2620},
		{"gemini-4-carbon-low", wantExpression, 2620},
		{"gemini-4-carbon-medium", wantExpression, 2620},
		{"gemini-4-carbon-high", wantExpression, 2620},
		// 800*1.5 + 100*7.5 + 200*0.075 = 1965 USD per 1M tokens -> 982.5 quota.
		{"gemini-4-hydrogen", hydrogenExpression, 983},
		{"gemini-4-hydrogen-high", hydrogenExpression, 983},
		{"gemini-4-hydrogen-xhigh", hydrogenExpression, 983},
		{"gemini-helium", hydrogenExpression, 983},
		{"gemini-helium-minimal", hydrogenExpression, 983},
		{"gemini-helium-low", hydrogenExpression, 983},
		{"gemini-helium-medium", hydrogenExpression, 983},
		{"gemini-helium-high", hydrogenExpression, 983},
		{"gemini-helium-xhigh", hydrogenExpression, 983},
		{"gemini-4-neon", neonExpression, 1965},
		{"gemini-4-neon-low", neonExpression, 1965},
		{"gemini-4-neon-medium", neonExpression, 1965},
		{"gemini-4-neon-high", neonExpression, 1965},
		{"gemini-4-neon-xhigh", neonExpression, 1965},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(tc.name))
			expression, ok := billing_setting.GetBillingExpr(tc.name)
			require.True(t, ok)
			assert.Equal(t, tc.expression, expression)
			usage := &dto.Usage{PromptTokens: 1000, CompletionTokens: 100, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200, AudioTokens: 300}}
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
			}, service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expression)))
			require.NoError(t, err)
			assert.Equal(t, tc.quota, result.ActualQuotaAfterGroup)
		})
	}
	assert.Equal(t, wantExpression, billing_setting.GetBuiltinBillingExprCopy()["gemini-4-argon"])
	assert.Equal(t, wantExpression, billing_setting.GetBillingExprCopy()["gemini-4-argon"])
	assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingModeCopy()["gemini-4-argon"])

	for _, priceKey := range []string{"gemini-4-argon", "gemini-4-argon-high", "gemini-4-argon-*"} {
		encoded, err := common.Marshal(map[string]float64{priceKey: 0})
		require.NoError(t, err)
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(encoded)))
		assert.Equal(t, billing_setting.BillingModeRatio, billing_setting.GetBillingMode("gemini-4-argon-high"))
		_, ok := billing_setting.GetBillingExpr("gemini-4-argon-high")
		assert.False(t, ok)
	}
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{"gemini-4-argon":0.01}`))
	assert.Equal(t, billing_setting.BillingModeRatio, billing_setting.GetBillingMode("gemini-4-argon-low"))
	settings.BillingMode["gemini-4-argon"] = billing_setting.BillingModeTieredExpr
	settings.BillingExpr["gemini-4-argon"] = `tier("custom", p * 7)`
	expression, ok := billing_setting.GetBillingExpr("gemini-4-argon-medium")
	require.True(t, ok)
	assert.Equal(t, `tier("custom", p * 7)`, expression)
}

func TestKimiK31BuiltinBillingAndOverrides(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		*settings = saved
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})

	for _, modelCase := range []struct {
		model, expression                 string
		mixedQuota, writeQuota, longQuota int
	}{
		{"kimi-k3.1-pro", `tier("standard", p * 2 + c * 10 + cr * 0.2 + cc * 2 + cc1h * 4)`, 1720, 1720, 300500},
		{"kimi-k3.1-pro-highspeed", `tier("standard", p * 4 + c * 20 + cr * 0.2 + cc * 4 + cc1h * 8)`, 3420, 3420, 601000},
	} {
		t.Run(modelCase.model, func(t *testing.T) {
			*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
			for _, alias := range []string{modelCase.model, modelCase.model + "-low", modelCase.model + "-high", modelCase.model + "-max"} {
				assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(alias), alias)
				expression, ok := billing_setting.GetBillingExpr(alias)
				require.True(t, ok, alias)
				assert.Equal(t, modelCase.expression, expression, alias)
			}
			for _, usageCase := range []struct {
				name  string
				usage dto.Usage
				quota int
			}{
				{"openai 5m and 1h writes", dto.Usage{PromptTokens: 1350, CompletionTokens: 100, UsageSemantic: "openai",
					PromptTokensDetails:         dto.InputTokenDetails{CachedTokens: 200, CacheWriteTokens: 150},
					ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, modelCase.mixedQuota},
				{"anthropic 5m and 1h writes", dto.Usage{PromptTokens: 1000, CompletionTokens: 100, UsageSemantic: "anthropic",
					PromptTokensDetails:         dto.InputTokenDetails{CachedTokens: 200, CacheWriteTokens: 150},
					ClaudeCacheCreation5mTokens: 100, ClaudeCacheCreation1hTokens: 50}, modelCase.mixedQuota},
				{"openai 1h writes", dto.Usage{PromptTokens: 1300, CompletionTokens: 100, UsageSemantic: "openai",
					PromptTokensDetails:         dto.InputTokenDetails{CachedTokens: 200, CacheWriteTokens: 100},
					ClaudeCacheCreation1hTokens: 100}, modelCase.writeQuota},
				{"long context keeps standard price", dto.Usage{PromptTokens: 300000, CompletionTokens: 100}, modelCase.longQuota},
			} {
				t.Run(usageCase.name, func(t *testing.T) {
					params := service.BuildTieredTokenParams(&usageCase.usage, usageCase.usage.UsageSemantic == "anthropic", billingexpr.UsedVars(modelCase.expression))
					result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
						ExprString: modelCase.expression, ExprHash: billingexpr.ExprHashString(modelCase.expression), GroupRatio: 1, QuotaPerUnit: 500000,
					}, params)
					require.NoError(t, err)
					assert.Equal(t, "standard", result.MatchedTier)
					assert.Equal(t, usageCase.quota, result.ActualQuotaAfterGroup)
				})
			}

			alias := modelCase.model + "-max"
			for _, priceKey := range []string{modelCase.model, alias, modelCase.model + "-*"} {
				encoded, err := common.Marshal(map[string]float64{priceKey: 0})
				require.NoError(t, err)
				require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(encoded)))
				assert.Equal(t, billing_setting.BillingModeRatio, billing_setting.GetBillingMode(alias), priceKey)
				_, ok := billing_setting.GetBillingExpr(alias)
				assert.False(t, ok, priceKey)
			}
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
			encoded, err := common.Marshal(map[string]float64{modelCase.model: 0.01})
			require.NoError(t, err)
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(string(encoded)))
			assert.Equal(t, billing_setting.BillingModeRatio, billing_setting.GetBillingMode(alias))
			settings.BillingMode[modelCase.model] = billing_setting.BillingModeTieredExpr
			settings.BillingExpr[modelCase.model] = `tier("custom", p * 7)`
			expression, ok := billing_setting.GetBillingExpr(alias)
			require.True(t, ok)
			assert.Equal(t, `tier("custom", p * 7)`, expression)
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
			settings.BillingMode[modelCase.model] = billing_setting.BillingModeRatio
			delete(settings.BillingExpr, modelCase.model)
			assert.Equal(t, billing_setting.BillingModeRatio, billing_setting.GetBillingMode(alias))
			_, ok = billing_setting.GetBillingExpr(alias)
			assert.False(t, ok)
		})
	}
}

func TestImageModelBuiltinPricesAndOverrides(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		*settings = saved
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	for _, name := range []string{"gpt-image-2", "gpt-image-2.5-sunburst", "gpt-image-2.5-flare", "gpt-image-2.6-sunburst", "gpt-image-2.6-flare"} {
		t.Run(name, func(t *testing.T) {
			*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
			expression, ok := billing_setting.GetBillingExpr(name)
			require.True(t, ok)
			usage := &dto.Usage{PromptTokens: 1000, CompletionTokens: 100, PromptTokensDetails: dto.InputTokenDetails{
				CachedTokens: 300, ImageTokens: 600, CachedTokensDetails: &dto.CachedTokenDetails{ImageTokens: common.GetPointer(200)},
			}}
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000},
				service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expression)))
			require.NoError(t, err)
			assert.Equal(t, 4113, result.ActualQuotaAfterGroup)
			encoded, err := common.Marshal(map[string]float64{name: 0})
			require.NoError(t, err)
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(encoded)))
			assert.Equal(t, "ratio", billing_setting.GetBillingMode(name))
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(string(encoded)))
			assert.Equal(t, "ratio", billing_setting.GetBillingMode(name))
			settings.BillingMode[name] = "tiered_expr"
			settings.BillingExpr[name] = `tier("custom", p * 7)`
			actual, ok := billing_setting.GetBillingExpr(name)
			require.True(t, ok)
			assert.Equal(t, settings.BillingExpr[name], actual)
		})
	}
}

// DeepSeek prices are peak/off-peak expressions in USD per 1M tokens; peak is
// twice off-peak. The same usage settles to the same quota from a Chat,
// Responses or Anthropic response, and the Search/Fetch routing names cost
// $0.75 per 1,000 requests with no token price. Which tier runs depends on the clock; both are pinned here.
func TestDeepSeekBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		*settings = saved
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	// 1000 cache-miss + 2000 cache-hit input tokens and 500 output tokens.
	chat := &dto.Usage{PromptTokens: 3000, CompletionTokens: 500, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 2000}}
	responses := &dto.Usage{}
	service.ApplyResponsesUsage(responses, &dto.Usage{InputTokens: 3000, OutputTokens: 500, InputTokensDetails: &dto.InputTokenDetails{CachedTokens: 2000}})
	anthropic := &dto.Usage{PromptTokens: 1000, CompletionTokens: 500, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 2000}, UsageSemantic: "anthropic"}
	quota := func(t *testing.T, expression string, usage *dto.Usage) billingexpr.TieredResult {
		t.Helper()
		params := service.BuildTieredTokenParams(usage, usage.UsageSemantic == "anthropic", billingexpr.UsedVars(expression))
		result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
			ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
		}, params)
		require.NoError(t, err)
		return result
	}
	for model, want := range map[string]map[string]int{
		// flash: 1000*0.15 + 2000*0.003 + 500*0.6 = $0.000456 off-peak.
		"deepseek-flash":               {"off_peak": 228, "peak": 456},
		"deepseek-v4-flash":            {"off_peak": 228, "peak": 456},
		"deepseek-v4-flash-vision-exp": {"off_peak": 228, "peak": 456},
		// pro: 1000*0.66 + 2000*0.022 + 500*1.98 = $0.001694 off-peak.
		"deepseek-v4-pro": {"off_peak": 847, "peak": 1694},
	} {
		t.Run(model, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(model))
			expression, ok := billing_setting.GetBillingExpr(model)
			require.True(t, ok)
			for _, tc := range []struct {
				at, tier string
			}{
				{"2027-01-01T10:00:00+08:00", "off_peak"}, // Friday, New Year
				{"2027-01-02T10:00:00+08:00", "off_peak"},
				{"2027-01-04T10:00:00+08:00", "peak"},
				{"2027-01-31T10:00:00+08:00", "off_peak"}, // Sunday makeup workday
				{"2027-02-10T15:00:00+08:00", "off_peak"}, // Spring Festival break
				{"2027-02-15T14:00:00+08:00", "peak"},
				{"2027-02-15T18:00:00+08:00", "off_peak"},
			} {
				at, err := time.Parse(time.RFC3339, tc.at)
				require.NoError(t, err)
				synctest.Test(t, func(t *testing.T) {
					time.Sleep(time.Until(at))
					for name, usage := range map[string]*dto.Usage{"chat": chat, "responses": responses, "anthropic": anthropic} {
						result := quota(t, expression, usage)
						assert.Equal(t, tc.tier, result.MatchedTier, "%s at %s", name, tc.at)
						assert.Equal(t, want[tc.tier], result.ActualQuotaAfterGroup, "%s at %s", name, tc.at)
					}
				})
			}
		})
	}
	for _, model := range []string{"deepseek-search", "deepseek-fetch"} {
		expression, ok := billing_setting.GetBillingExpr(model)
		require.True(t, ok, model)
		result := quota(t, expression, &dto.Usage{})
		assert.Equal(t, billingexpr.BillingUnitRequest, result.BillingUnit, model)
		assert.Equal(t, 375, result.ActualQuotaAfterGroup, model)
	}
}
