package reasoning

import (
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestModelFamilyDiscoveryKeepsExplicitAndOpaqueNames(t *testing.T) {
	names := []string{"gpt-6-astra-pro-high", "gpt-5.1-codex-max", "gpt-6-future", "custom-high"}
	assert.Equal(t, names, ExpandOpenAIReasoningModels(names))
	settings := model_setting.GetGlobalSettings()
	original := append([]string(nil), settings.ThinkingModelBlacklist...)
	t.Cleanup(func() { settings.ThinkingModelBlacklist = original })
	settings.ThinkingModelBlacklist = append(original, "gpt-6-astra")
	assert.Equal(t, []string{"gpt-6-astra"}, ExpandOpenAIReasoningModels([]string{"gpt-6-astra", "gpt-6-astra-*"}))
}

func TestGPT6StandardModelsExpandOnlySupportedAliases(t *testing.T) {
	for _, base := range []string{"gpt-6-sol", "gpt-6-luna", "gpt-6.1", "gpt-6.1-sol", "gpt-6.1-luna", "gpt-6.1-terra"} {
		t.Run(base, func(t *testing.T) {
			variants := ExpandOpenAIReasoningModels([]string{base})
			require.Len(t, variants, 21)
			assert.Equal(t, base, variants[0])
			for _, effort := range []string{"none", "low", "medium", "high", "xhigh", "max"} {
				assert.Contains(t, variants, base+"-"+effort)
				assert.Contains(t, variants, base+"-pro-"+effort)
			}
			assert.NotContains(t, variants, base+"-minimal")
			assert.NotContains(t, variants, base+"-ultra")
			assert.Equal(t, variants[1:], ExpandOpenAIReasoningModels([]string{base + "-*"}))
		})
	}
	assert.Equal(t, []string{"gpt-6-terra"}, ExpandOpenAIReasoningModels([]string{"gpt-6-terra"}))
	for _, opaque := range []string{"gpt-6.1-preview", "gpt-6.1-20260923", "gpt-6.1-ultra"} {
		assert.Equal(t, []string{opaque}, ExpandOpenAIReasoningModels([]string{opaque}))
	}
}

func TestExpandEffortSuffixFamilies(t *testing.T) {
	tests := []struct {
		base string
		want []string
	}{
		{base: "claude-fable-5", want: []string{"claude-fable-5", "claude-fable-5-low", "claude-fable-5-medium", "claude-fable-5-high", "claude-fable-5-xhigh", "claude-fable-5-max"}},
		{base: "claude-opus-5", want: []string{"claude-opus-5", "claude-opus-5-low", "claude-opus-5-medium", "claude-opus-5-high", "claude-opus-5-xhigh", "claude-opus-5-max"}},
		{base: "claude-opus-5-5", want: []string{"claude-opus-5-5", "claude-opus-5-5-low", "claude-opus-5-5-medium", "claude-opus-5-5-high", "claude-opus-5-5-xhigh", "claude-opus-5-5-max"}},
		{base: "claude-sonnet-5-5", want: []string{"claude-sonnet-5-5", "claude-sonnet-5-5-low", "claude-sonnet-5-5-medium", "claude-sonnet-5-5-high", "claude-sonnet-5-5-xhigh", "claude-sonnet-5-5-max"}},
		{base: "claude-opus-5-6", want: []string{"claude-opus-5-6", "claude-opus-5-6-low", "claude-opus-5-6-medium", "claude-opus-5-6-high", "claude-opus-5-6-xhigh", "claude-opus-5-6-max"}},
		{base: "claude-sonnet-5-6", want: []string{"claude-sonnet-5-6", "claude-sonnet-5-6-low", "claude-sonnet-5-6-medium", "claude-sonnet-5-6-high", "claude-sonnet-5-6-xhigh", "claude-sonnet-5-6-max"}},
		{base: "gemini-3.8-flash", want: []string{"gemini-3.8-flash", "gemini-3.8-flash-low", "gemini-3.8-flash-medium", "gemini-3.8-flash-high"}},
		{base: "gemini-4-argon", want: []string{"gemini-4-argon", "gemini-4-argon-low", "gemini-4-argon-medium", "gemini-4-argon-high"}},
		{base: "gemini-4-argon-preview", want: []string{"gemini-4-argon-preview"}},
		{base: "gemini-4-carbon", want: []string{"gemini-4-carbon", "gemini-4-carbon-low", "gemini-4-carbon-medium", "gemini-4-carbon-high"}},
		{base: "gemini-4-hydrogen", want: []string{"gemini-4-hydrogen", "gemini-4-hydrogen-low", "gemini-4-hydrogen-medium", "gemini-4-hydrogen-high", "gemini-4-hydrogen-xhigh"}},
		{base: "gemini-4-future", want: []string{"gemini-4-future"}},
		{base: "glm-5.3-flash", want: []string{"glm-5.3-flash", "glm-5.3-flash-low", "glm-5.3-flash-high", "glm-5.3-flash-max"}},
		{base: "deepseek-v4-pro", want: []string{"deepseek-v4-pro", "deepseek-v4-pro-none", "deepseek-v4-pro-low", "deepseek-v4-pro-high", "deepseek-v4-pro-max"}},
		{base: "kimi-k3", want: []string{"kimi-k3", "kimi-k3-none", "kimi-k3-low", "kimi-k3-high", "kimi-k3-max"}},
		{base: "kimi-k3.1-pro", want: []string{"kimi-k3.1-pro", "kimi-k3.1-pro-low", "kimi-k3.1-pro-high", "kimi-k3.1-pro-max"}},
		{base: "kimi-k3.1-pro-highspeed", want: []string{"kimi-k3.1-pro-highspeed", "kimi-k3.1-pro-highspeed-low", "kimi-k3.1-pro-highspeed-high", "kimi-k3.1-pro-highspeed-max"}},
		{base: "kimi-k3.1-pro-none", want: []string{"kimi-k3.1-pro-none"}},
		{base: "kimi-k3.1-pro-preview", want: []string{"kimi-k3.1-pro-preview"}},
		{base: "grok-4.0", want: []string{"grok-4.0", "grok-4.0-low", "grok-4.0-medium", "grok-4.0-high"}},
		{base: "grok-4.5", want: []string{"grok-4.5", "grok-4.5-low", "grok-4.5-medium", "grok-4.5-high"}},
		{base: "grok-4.6", want: []string{"grok-4.6", "grok-4.6-low", "grok-4.6-medium", "grok-4.6-high", "grok-4.6-xhigh"}},
		{base: "grok-4.7", want: []string{"grok-4.7", "grok-4.7-low", "grok-4.7-medium", "grok-4.7-high", "grok-4.7-xhigh"}},
		{base: "grok-4.9", want: []string{"grok-4.9", "grok-4.9-low", "grok-4.9-medium", "grok-4.9-high", "grok-4.9-xhigh"}},
		{base: "gpt-6-terra", want: []string{"gpt-6-terra"}},
		{base: "claude-sonnet-5-20260630", want: []string{"claude-sonnet-5-20260630"}},
		{base: "vendor/claude-sonnet-5-20260630", want: []string{"vendor/claude-sonnet-5-20260630"}},
		// Names outside the published vocabulary expand to themselves.
		{base: "glm-5.2", want: []string{"glm-5.2"}},
		{base: "glm-5.2-max-extra", want: []string{"glm-5.2-max-extra"}},
		{base: "kimi-k2-thinking", want: []string{"kimi-k2-thinking"}},
		{base: "kimi-k2.5", want: []string{"kimi-k2.5"}},
		{base: "deepseek-chat", want: []string{"deepseek-chat"}},
		{base: "grok-4.7-preview", want: []string{"grok-4.7-preview"}},
		{base: "grok-4.7-latest", want: []string{"grok-4.7-latest"}},
		{base: "grok-4.7-20260922", want: []string{"grok-4.7-20260922"}},
		{base: "grok-4.7-search", want: []string{"grok-4.7-search"}},
		{base: "grok-4.7-reasoning", want: []string{"grok-4.7-reasoning"}},
		{base: "grok-4.7-multi-agent", want: []string{"grok-4.7-multi-agent"}},
		{base: "qwen3.8-max", want: []string{"qwen3.8-max", "qwen3.8-max-none", "qwen3.8-max-low", "qwen3.8-max-medium", "qwen3.8-max-xhigh"}},
		{base: "qwen4-max", want: []string{"qwen4-max", "qwen4-max-none", "qwen4-max-low", "qwen4-max-high", "qwen4-max-xhigh"}},
		{base: "qwen4-max-preview", want: []string{"qwen4-max-preview"}},
		// An explicit @ modifier names one configuration, not a family.
		{base: "kimi-k3@thinking:on", want: []string{"kimi-k3@thinking:on"}},
	}

	for _, tt := range tests {
		t.Run(tt.base, func(t *testing.T) {
			assert.Equal(t, tt.want, ExpandOpenAIReasoningModels([]string{tt.base}))
		})
	}
}

func TestExpandEffortSuffixFamiliesRespectsBlacklistAndDeduplicates(t *testing.T) {
	settings := model_setting.GetGlobalSettings()
	original := append([]string(nil), settings.ThinkingModelBlacklist...)
	t.Cleanup(func() { settings.ThinkingModelBlacklist = original })
	settings.ThinkingModelBlacklist = append(original, "deepseek-v4-pro")

	assert.Equal(t, []string{"deepseek-v4-pro"}, ExpandOpenAIReasoningModels([]string{"deepseek-v4-pro"}))

	// Registering the base and every variant by hand yields the same set as
	// registering the base alone, with no duplicates.
	manual := []string{"kimi-k3", "kimi-k3-none", "kimi-k3-low", "kimi-k3-high", "kimi-k3-max"}
	assert.Equal(t, manual, ExpandOpenAIReasoningModels(manual))
	assert.Equal(t, manual, ExpandOpenAIReasoningModels([]string{"kimi-k3"}))
}

// Every expanded variant folds back onto the base it came from. The reverse is
// deliberately not asserted: a base has many variants.
//
// GLM is absent on purpose. Its collapse lives in FormatMatchingModelName, not
// in the suffix normalizer, so EffortSuffixBaseModelName("glm-5.3-low") is ""
// while RoutingMatchModelName still resolves it to glm-5.3. The routing-level
// invariant that covers every family, GLM included, is asserted in
// controller/model_family_test.go where ModelMatchCandidates is importable.
func TestExpandedVariantsFoldBackToTheirBase(t *testing.T) {
	claudeSettings := model_setting.GetClaudeSettings()
	geminiSettings := model_setting.GetGeminiSettings()
	oldClaude, oldGemini := claudeSettings.ThinkingAdapterEnabled, geminiSettings.ThinkingAdapterEnabled
	claudeSettings.ThinkingAdapterEnabled, geminiSettings.ThinkingAdapterEnabled = false, false
	t.Cleanup(func() {
		claudeSettings.ThinkingAdapterEnabled, geminiSettings.ThinkingAdapterEnabled = oldClaude, oldGemini
	})

	for _, base := range []string{
		"claude-fable-5", "claude-fable-5-1", "claude-opus-5", "claude-opus-5-5", "claude-sonnet-5",
		"claude-opus-5-6", "claude-sonnet-5-6",
		"gemini-3.5-flash", "gemini-3.8-flash", "gemini-3.1-pro-preview", "gemini-4-argon",
		"deepseek-flash", "deepseek-v4-pro", "kimi-k3", "kimi-k3.1-pro", "kimi-k3.1-pro-highspeed", "grok-4.0", "grok-4.5", "grok-4.6", "grok-4.7", "x-ai/grok-4.7",
	} {
		t.Run(base, func(t *testing.T) {
			variants := ExpandOpenAIReasoningModels([]string{base})
			require.Greater(t, len(variants), 1)
			for _, variant := range variants[1:] {
				assert.Equal(t, base, EffortSuffixBaseModelName(variant), variant)
				assert.Equal(t, base, BaseModelName(variant), variant)
			}
		})
	}
	assert.Equal(t, []string{
		"gemini-3.8-flash@effort:high@thinking:on",
		"gemini-3.8-flash@thinking:on",
	}, CanonicalBillingModelNames("gemini-3.8-flash-high"))
	assert.Empty(t, CanonicalBillingModelNames("gemini-3.8-flash-thinking"))
}
