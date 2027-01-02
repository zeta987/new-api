package reasoning

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeminiNanoBanana3ThinkingLevels(t *testing.T) {
	const model = "gemini-nano-banana-3"
	assert.Equal(t, EffortMedium, ResolveGeminiDefault(model, Intent{}).Effort)
	for _, tc := range []struct {
		effort Effort
		level  string
	}{
		{EffortMinimal, "minimal"},
		{EffortLow, "minimal"},
		{EffortMedium, "medium"},
		{EffortHigh, "high"},
	} {
		t.Run(string(tc.effort), func(t *testing.T) {
			rendered, err := RenderGemini(model, Intent{Effort: tc.effort}, nil, 0)
			require.NoError(t, err)
			require.NotNil(t, rendered.Config)
			assert.Equal(t, tc.level, rendered.Config.ThinkingLevel)
			assert.Nil(t, rendered.Config.ThinkingBudget)
		})
	}
}

func TestGeminiThinkingLevels(t *testing.T) {
	for _, tc := range []struct {
		family        string
		levels        []string
		defaultEffort Effort
	}{
		{"gemini-4-argon", []string{"low", "medium", "high"}, EffortMedium},
		{"gemini-4-carbon", []string{"low", "medium", "high"}, EffortMedium},
		{"gemini-4-hydrogen", []string{"low", "medium", "high", "xhigh"}, EffortHigh},
		{"gemini-4-neon", []string{"low", "medium", "high", "xhigh"}, EffortHigh},
		{"gemini-helium", []string{"minimal", "low", "medium", "high", "xhigh"}, EffortHigh},
	} {
		family := tc.family
		for _, level := range tc.levels {
			t.Run(family+"-"+level, func(t *testing.T) {
				base, intent, found, err := ParseGeminiModelSuffix(family+"-"+level, false)
				require.NoError(t, err)
				require.True(t, found)
				assert.Equal(t, family, base)
				rendered, err := RenderGemini(base, intent, nil, 0)
				require.NoError(t, err)
				require.NotNil(t, rendered.Config)
				assert.Equal(t, level, rendered.Config.ThinkingLevel)
				assert.Nil(t, rendered.Config.ThinkingBudget)
				assert.Equal(t, Effort(level), rendered.EffectiveEffort)
				assert.Empty(t, rendered.Diagnostics)

				generation := &dto.GeminiChatGenerationConfig{ThinkingConfig: &dto.GeminiThinkingConfig{ThinkingLevel: level}}
				effort, diagnostics, err := NormalizeGeminiThinkingConfig(base, generation)
				require.NoError(t, err)
				assert.Equal(t, level, generation.ThinkingConfig.ThinkingLevel)
				assert.Equal(t, Effort(level), effort)
				assert.Empty(t, diagnostics)
			})
		}

		rendered, err := RenderGemini(family, Intent{}, nil, 0)
		require.NoError(t, err)
		assert.Nil(t, rendered.Config)
		assert.Empty(t, rendered.EffectiveEffort)
		defaultIntent := ResolveGeminiDefault(family, Intent{})
		assert.Equal(t, ModeEnabled, defaultIntent.Mode)
		assert.Equal(t, tc.defaultEffort, defaultIntent.Effort, family)
	}

	for _, tc := range []struct {
		model string
		want  Effort
	}{
		{model: "gemini-4-argon-preview", want: EffortMedium},
		{model: "gemini-4-carbon", want: EffortMedium},
		// https://aistudio.google.com/docs/thinking: low, medium, high; default medium.
		{model: "gemini-3.8-flash", want: EffortMedium},
		{model: "gemini-4-argon-cyber-permissive", want: EffortHigh},
		{model: "gemini-4-argon-cyber-permissive-preview", want: EffortHigh},
		// https://aistudio.google.com/docs/thinking: low, medium, high, xhigh; default high.
		{model: "gemini-4-hydrogen", want: EffortHigh},
	} {
		t.Run(tc.model, func(t *testing.T) {
			defaultIntent := ResolveGeminiDefault(tc.model, Intent{})
			assert.Equal(t, ModeEnabled, defaultIntent.Mode)
			assert.Equal(t, tc.want, defaultIntent.Effort)

			rendered, err := RenderGemini(tc.model, Intent{Effort: EffortMinimal}, nil, 0)
			require.NoError(t, err)
			require.NotNil(t, rendered.Config)
			assert.Equal(t, "low", rendered.Config.ThinkingLevel)
			assert.Equal(t, EffortLow, rendered.EffectiveEffort)

			generation := &dto.GeminiChatGenerationConfig{ThinkingConfig: &dto.GeminiThinkingConfig{ThinkingLevel: "minimal"}}
			_, _, err = NormalizeGeminiThinkingConfig(tc.model, generation)
			require.NoError(t, err)
			assert.Equal(t, "low", generation.ThinkingConfig.ThinkingLevel)
		})
	}

	for _, tc := range []struct {
		model      string
		intent     Intent
		wantLevel  string
		wantAdjust bool
	}{
		{model: "gemini-4-hydrogen-xhigh", wantLevel: "xhigh"},
		{model: "gemini-4-hydrogen-medium", wantLevel: "medium"},
		{model: "gemini-4-hydrogen", intent: Intent{Effort: EffortMax}, wantLevel: "xhigh", wantAdjust: true},
		{model: "gemini-4-hydrogen", intent: Intent{Mode: ModeDisabled, Effort: EffortNone}, wantLevel: "low", wantAdjust: true},
		{model: "gemini-4-carbon", intent: Intent{Effort: EffortXHigh}, wantLevel: "high", wantAdjust: true},
		{model: "gemini-helium", intent: Intent{Effort: EffortMax}, wantLevel: "xhigh", wantAdjust: true},
		{model: "gemini-helium", intent: Intent{Mode: ModeDisabled, Effort: EffortNone}, wantLevel: "minimal", wantAdjust: true},
	} {
		t.Run(tc.model+"/"+tc.wantLevel, func(t *testing.T) {
			base, intent := tc.model, tc.intent
			if parsed, suffixIntent, found, err := ParseGeminiModelSuffix(tc.model, false); found {
				require.NoError(t, err)
				base, intent = parsed, suffixIntent
			}
			rendered, err := RenderGemini(base, intent, nil, 0)
			require.NoError(t, err)
			require.NotNil(t, rendered.Config)
			assert.Equal(t, tc.wantLevel, rendered.Config.ThinkingLevel)
			assert.Equal(t, Effort(tc.wantLevel), rendered.EffectiveEffort)
			assert.Equal(t, tc.wantAdjust, len(rendered.Diagnostics) > 0)
		})
	}
	generation := &dto.GeminiChatGenerationConfig{ThinkingConfig: &dto.GeminiThinkingConfig{ThinkingLevel: "xhigh"}}
	effort, diagnostics, err := NormalizeGeminiThinkingConfig("gemini-4-hydrogen", generation)
	require.NoError(t, err)
	assert.Equal(t, "xhigh", generation.ThinkingConfig.ThinkingLevel)
	assert.Equal(t, EffortXHigh, effort)
	assert.Empty(t, diagnostics)
	rendered, err := RenderGemini("gemini-4-hydrogen", Intent{}, nil, 0)
	require.NoError(t, err)
	assert.Nil(t, rendered.Config, "no client effort leaves the upstream default (high) in place")

	for _, model := range []string{"gemini-4-future", "gemini-helium-preview"} {
		rendered, err := RenderGemini(model, Intent{Effort: EffortMedium}, nil, 0)
		require.NoError(t, err)
		assert.Nil(t, rendered.Config)
		assert.Equal(t, []string{"gemini_unknown_capability"}, diagnosticCodes(rendered.Diagnostics))
		assert.True(t, ResolveGeminiDefault(model, Intent{}).IsEmpty())
	}
}

func TestRenderGeminiMapsAndClampsInsteadOfRejecting(t *testing.T) {
	t.Parallel()

	budget8192 := 8192
	budget100000 := 100000
	budget100 := 100

	tests := []struct {
		name         string
		model        string
		intent       Intent
		wantNil      bool
		wantLevel    string
		wantBudget   *int
		wantThoughts *bool
		wantEffort   Effort
		wantCodes    []string
	}{
		{
			name:       "minimal on argon uses lowest level",
			model:      "gemini-4-argon",
			intent:     Intent{Effort: EffortMinimal},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "disabled thinking on argon uses lowest level",
			model:      "gemini-4-argon",
			intent:     Intent{Mode: ModeDisabled, Effort: EffortNone},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_thinking_disable_unsupported"},
		},
		{
			name:       "max effort on argon uses highest level",
			model:      "gemini-4-argon",
			intent:     Intent{Effort: EffortMax},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "deprecated budget on argon becomes level",
			model:      "gemini-4-argon",
			intent:     Intent{BudgetTokens: &budget8192},
			wantLevel:  "medium",
			wantEffort: EffortMedium,
			wantCodes:  []string{"gemini_budget_to_level"},
		},
		{
			name:       "budget on gemini 3.1 pro becomes level",
			model:      "gemini-3.1-pro-preview",
			intent:     Intent{BudgetTokens: &budget8192},
			wantLevel:  "medium",
			wantEffort: EffortMedium,
			wantCodes:  []string{"gemini_budget_to_level"},
		},
		{
			name:       "medium on gemini 3 pro moves to high",
			model:      "gemini-3-pro-preview",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortMedium},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "xhigh on gemini 3 flash moves to high",
			model:      "gemini-3-flash-preview",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortXHigh},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "xhigh on gemini 4 hydrogen is kept",
			model:      "gemini-4-hydrogen",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortXHigh},
			wantLevel:  "xhigh",
			wantEffort: EffortXHigh,
		},
		{
			name:       "xhigh on gemini helium is kept",
			model:      "gemini-helium",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortXHigh},
			wantLevel:  "xhigh",
			wantEffort: EffortXHigh,
		},
		{
			name:       "minimal on gemini helium is kept",
			model:      "gemini-helium",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortMinimal},
			wantLevel:  "minimal",
			wantEffort: EffortMinimal,
		},
		{
			name:       "minimal on gemini 4 hydrogen moves to low",
			model:      "gemini-4-hydrogen",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortMinimal},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "max on gemini 4 argon moves to high",
			model:      "gemini-4-argon",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortMax},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "max on gemini 4 neon moves to xhigh",
			model:      "gemini-4-neon",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortMax},
			wantLevel:  "xhigh",
			wantEffort: EffortXHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "xhigh on gemini 4 carbon moves to high",
			model:      "gemini-4-carbon",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortXHigh},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "xhigh on gemini 4 argon moves to high",
			model:      "gemini-4-argon",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortXHigh},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "effort on gemini 2.5 flash becomes budget",
			model:      "gemini-2.5-flash",
			intent:     Intent{Mode: ModeEnabled, Effort: EffortHigh},
			wantBudget: intPtr(24576),
			wantEffort: EffortHigh,
		},
		{
			name:       "oversized budget on gemini 2.5 flash is clamped",
			model:      "gemini-2.5-flash",
			intent:     Intent{BudgetTokens: &budget100000},
			wantBudget: intPtr(24576),
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_budget_clamped"},
		},
		{
			name:       "undersized budget on gemini 2.5 flash lite is raised",
			model:      "gemini-2.5-flash-lite",
			intent:     Intent{BudgetTokens: &budget100},
			wantBudget: intPtr(512),
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_budget_clamped"},
		},
		{
			name:       "nothinking on gemini 3.1 pro uses lowest level",
			model:      "gemini-3.1-pro-preview",
			intent:     Intent{Mode: ModeDisabled, Effort: EffortNone, Source: SourceSuffix},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_thinking_disable_unsupported"},
		},
		{
			name:       "nothinking on gemini 2.5 pro uses minimum budget",
			model:      "gemini-2.5-pro",
			intent:     Intent{Mode: ModeDisabled, Effort: EffortNone, Source: SourceSuffix},
			wantBudget: intPtr(128),
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_thinking_disable_unsupported"},
		},
		{
			name:       "nothinking on gemini 2.5 flash disables",
			model:      "gemini-2.5-flash",
			intent:     Intent{Mode: ModeDisabled, Effort: EffortNone, Source: SourceSuffix},
			wantBudget: intPtr(0),
			wantEffort: EffortNone,
		},
		{
			name:      "unknown model gets no synthesized config",
			model:     "gemini-2.0-flash-thinking-exp",
			intent:    Intent{Mode: ModeEnabled, Source: SourceSuffix},
			wantNil:   true,
			wantCodes: []string{"gemini_unknown_capability"},
		},
		{
			name:      "image model drops thinking controls",
			model:     "gemini-2.5-flash-image",
			intent:    Intent{Mode: ModeEnabled, Source: SourceSuffix},
			wantNil:   true,
			wantCodes: []string{"gemini_thinking_unsupported"},
		},
		{
			name:         "gemini 3 pro image keeps include thoughts only",
			model:        "gemini-3-pro-image-preview",
			intent:       Intent{Mode: ModeEnabled, Effort: EffortLow, IncludeThoughts: boolPtr(true)},
			wantThoughts: boolPtr(true),
			wantEffort:   EffortHigh,
			wantCodes:    []string{"gemini_thinking_unsupported"},
		},
		{
			name:         "gemini 3 pro image keeps hidden thoughts",
			model:        "gemini-3-pro-image-preview",
			intent:       Intent{Mode: ModeEnabled, IncludeThoughts: boolPtr(false), Source: SourceSuffix},
			wantThoughts: boolPtr(false),
			wantEffort:   EffortHigh,
			wantCodes:    []string{"gemini_thinking_unsupported"},
		},
		{
			name:         "gemini 3 pro image keeps thought visibility without a mode",
			model:        "gemini-3-pro-image-preview",
			intent:       Intent{IncludeThoughts: boolPtr(true)},
			wantThoughts: boolPtr(true),
			wantEffort:   EffortHigh,
		},
		{
			name:       "thinking suffix on gemini 3 pro image synthesizes no config",
			model:      "gemini-3-pro-image-preview",
			intent:     Intent{Mode: ModeEnabled, Source: SourceSuffix},
			wantNil:    true,
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_thinking_unsupported"},
		},
		{
			name:       "nothinking suffix on gemini 3 pro image is dropped",
			model:      "gemini-3-pro-image-preview",
			intent:     Intent{Mode: ModeDisabled, Source: SourceSuffix},
			wantNil:    true,
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_thinking_unsupported"},
		},
		{
			name:       "adaptive mode on gemini 3 pro image is dropped",
			model:      "gemini-3-pro-image-preview",
			intent:     Intent{Mode: ModeAdaptive},
			wantNil:    true,
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_thinking_unsupported"},
		},
		{
			name:       "dynamic budget on gemini 3 pro image is dropped",
			model:      "gemini-3-pro-image-preview",
			intent:     Intent{BudgetTokens: intPtr(-1)},
			wantNil:    true,
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_thinking_unsupported"},
		},
		{
			name:       "zero budget on gemini 3 pro image is dropped",
			model:      "gemini-3-pro-image-preview",
			intent:     Intent{BudgetTokens: intPtr(0)},
			wantNil:    true,
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_thinking_unsupported"},
		},
		{
			name:       "explicit budget on gemini 3 pro image is dropped",
			model:      "gemini-3-pro-image-preview",
			intent:     Intent{BudgetTokens: intPtr(1024)},
			wantNil:    true,
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_thinking_unsupported"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := RenderGemini(tt.model, tt.intent, nil, 0)
			require.NoError(t, err)
			assert.Equal(t, tt.wantEffort, got.EffectiveEffort)
			assert.Equal(t, tt.wantCodes, diagnosticCodes(got.Diagnostics))
			if tt.wantNil {
				assert.Nil(t, got.Config)
				return
			}
			require.NotNil(t, got.Config)
			assert.Equal(t, tt.wantLevel, got.Config.ThinkingLevel)
			if tt.wantBudget == nil {
				assert.Nil(t, got.Config.ThinkingBudget)
			} else {
				require.NotNil(t, got.Config.ThinkingBudget)
				assert.Equal(t, *tt.wantBudget, *got.Config.ThinkingBudget)
			}
			if tt.wantThoughts == nil {
				assert.Nil(t, got.Config.IncludeThoughts)
			} else {
				require.NotNil(t, got.Config.IncludeThoughts)
				assert.Equal(t, *tt.wantThoughts, *got.Config.IncludeThoughts)
			}
		})
	}
}

func TestNormalizeGeminiThinkingConfigRewritesNativeConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		model        string
		config       dto.GeminiThinkingConfig
		wantErr      error
		wantNil      bool
		wantLevel    string
		wantBudget   *int
		wantThoughts *bool
		wantEffort   Effort
		wantCodes    []string
	}{
		{
			name:       "deprecated native budget on argon becomes level",
			model:      "gemini-4-argon",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(8192)},
			wantLevel:  "medium",
			wantEffort: EffortMedium,
			wantCodes:  []string{"gemini_budget_to_level"},
		},
		{
			name:       "zero native budget on argon uses lowest level",
			model:      "gemini-4-argon",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(0)},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_thinking_disable_unsupported"},
		},
		{
			name:       "native level on argon wins over deprecated budget",
			model:      "gemini-4-argon",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(8192), ThinkingLevel: "high"},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_budget_level_conflict"},
		},
		{
			name:       "budget on gemini 3.1 pro becomes level",
			model:      "gemini-3.1-pro-preview",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(8192)},
			wantLevel:  "medium",
			wantEffort: EffortMedium,
			wantCodes:  []string{"gemini_budget_to_level"},
		},
		{
			name:       "dynamic budget on gemini 3 becomes high",
			model:      "gemini-3-flash-preview",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(-1)},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_budget_to_level"},
		},
		{
			name:       "level on gemini 2.5 flash becomes budget",
			model:      "gemini-2.5-flash",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "high"},
			wantBudget: intPtr(24576),
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_to_budget"},
		},
		{
			name:       "medium on gemini 3 pro moves to high",
			model:      "gemini-3-pro-preview",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "medium"},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "minimal on gemini 3.1 pro moves to low",
			model:      "gemini-3.1-pro-preview",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "minimal"},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "supported level is kept without diagnostics",
			model:      "gemini-3.1-pro-preview",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "low"},
			wantLevel:  "low",
			wantEffort: EffortLow,
		},
		{
			name:       "uppercase enum level is canonicalized without diagnostics",
			model:      "gemini-3.7-flash",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "MEDIUM"},
			wantLevel:  "medium",
			wantEffort: EffortMedium,
		},
		{
			name:       "mixed case level with whitespace is canonicalized without diagnostics",
			model:      "gemini-3.7-flash",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: " Medium "},
			wantLevel:  "medium",
			wantEffort: EffortMedium,
		},
		{
			name:       "uppercase minimal on gemini 3 pro moves to low",
			model:      "gemini-3-pro-preview",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "MINIMAL"},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "xhigh on gemini 3 moves to high",
			model:      "gemini-3.7-flash",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "xhigh"},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "max on gemini 4 argon moves to high",
			model:      "gemini-4-argon",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "max"},
			wantLevel:  "high",
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:       "max on gemini 4 hydrogen moves to xhigh",
			model:      "gemini-4-hydrogen",
			config:     dto.GeminiThinkingConfig{ThinkingLevel: "max"},
			wantLevel:  "xhigh",
			wantEffort: EffortXHigh,
			wantCodes:  []string{"gemini_level_adjusted"},
		},
		{
			name:    "unknown level is rejected",
			model:   "gemini-3.7-flash",
			config:  dto.GeminiThinkingConfig{ThinkingLevel: "ULTRA"},
			wantErr: ErrUnsupportedEffort,
		},
		{
			name:       "oversized budget on gemini 2.5 flash is clamped",
			model:      "gemini-2.5-flash",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(100000)},
			wantBudget: intPtr(24576),
			wantEffort: EffortHigh,
			wantCodes:  []string{"gemini_budget_clamped"},
		},
		{
			name:       "undersized budget on gemini 2.5 flash lite is raised",
			model:      "gemini-2.5-flash-lite",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(100)},
			wantBudget: intPtr(512),
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_budget_clamped"},
		},
		{
			name:       "zero budget on gemini 2.5 pro uses minimum budget",
			model:      "gemini-2.5-pro",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(0)},
			wantBudget: intPtr(128),
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_thinking_disable_unsupported"},
		},
		{
			name:       "zero budget on gemini 2.5 flash stays off",
			model:      "gemini-2.5-flash",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(0)},
			wantBudget: intPtr(0),
			wantEffort: EffortNone,
		},
		{
			name:       "zero budget on gemini 3.1 pro uses lowest level",
			model:      "gemini-3.1-pro-preview",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(0)},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_thinking_disable_unsupported"},
		},
		{
			name:       "dynamic budget on gemini 2.5 passes through",
			model:      "gemini-2.5-flash",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(-1)},
			wantBudget: intPtr(-1),
			wantEffort: EffortHigh,
		},
		{
			name:      "tts model drops the config",
			model:     "gemini-2.5-flash-preview-tts",
			config:    dto.GeminiThinkingConfig{ThinkingBudget: intPtr(1024)},
			wantNil:   true,
			wantCodes: []string{"gemini_thinking_unsupported"},
		},
		{
			name:         "gemini 3 pro image keeps include thoughts only",
			model:        "gemini-3-pro-image-preview",
			config:       dto.GeminiThinkingConfig{ThinkingBudget: intPtr(1024), IncludeThoughts: boolPtr(true)},
			wantThoughts: boolPtr(true),
			wantEffort:   EffortHigh,
			wantCodes:    []string{"gemini_thinking_unsupported"},
		},
		{
			name:       "unknown model passes the config through",
			model:      "gemini-2.0-flash-thinking-exp",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(4096)},
			wantBudget: intPtr(4096),
			wantEffort: EffortMedium,
		},
		{
			name:       "budget and level on gemini 3 keeps the level",
			model:      "gemini-3.1-pro-preview",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(8192), ThinkingLevel: "low"},
			wantLevel:  "low",
			wantEffort: EffortLow,
			wantCodes:  []string{"gemini_budget_level_conflict"},
		},
		{
			name:       "budget and level on gemini 2.5 keeps the budget",
			model:      "gemini-2.5-flash",
			config:     dto.GeminiThinkingConfig{ThinkingBudget: intPtr(4096), ThinkingLevel: "high"},
			wantBudget: intPtr(4096),
			wantEffort: EffortMedium,
			wantCodes:  []string{"gemini_budget_level_conflict"},
		},
		{
			name:    "budget and level on an unknown model is rejected",
			model:   "gemini-2.0-flash-thinking-exp",
			config:  dto.GeminiThinkingConfig{ThinkingBudget: intPtr(1024), ThinkingLevel: "high"},
			wantErr: ErrEffortConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			config := tt.config
			generation := &dto.GeminiChatGenerationConfig{ThinkingConfig: &config}
			effort, diagnostics, err := NormalizeGeminiThinkingConfig(tt.model, generation)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantEffort, effort)
			assert.Equal(t, tt.wantCodes, diagnosticCodes(diagnostics))
			if tt.wantNil {
				assert.Nil(t, generation.ThinkingConfig)
				return
			}
			require.NotNil(t, generation.ThinkingConfig)
			assert.Equal(t, tt.wantLevel, generation.ThinkingConfig.ThinkingLevel)
			if tt.wantBudget == nil {
				assert.Nil(t, generation.ThinkingConfig.ThinkingBudget)
			} else {
				require.NotNil(t, generation.ThinkingConfig.ThinkingBudget)
				assert.Equal(t, *tt.wantBudget, *generation.ThinkingConfig.ThinkingBudget)
			}
			if tt.wantThoughts != nil {
				require.NotNil(t, generation.ThinkingConfig.IncludeThoughts)
				assert.Equal(t, *tt.wantThoughts, *generation.ThinkingConfig.IncludeThoughts)
			}
		})
	}
}
