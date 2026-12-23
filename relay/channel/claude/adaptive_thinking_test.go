package claude

import (
	"context"
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/relayconvert"
	"github.com/QuantumNous/new-api/relaykit/relayconvert/convmeta"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestClaudeModelListIncludesClaude5EffortSeriesAndOmitsSonnet5Thinking(t *testing.T) {
	models := (&Adaptor{}).GetModelList()

	for _, model := range []string{
		"claude-opus-5",
		"claude-opus-5-low",
		"claude-opus-5-medium",
		"claude-opus-5-high",
		"claude-opus-5-xhigh",
		"claude-opus-5-max",
		"claude-opus-5-5",
		"claude-opus-5-5-low",
		"claude-opus-5-5-medium",
		"claude-opus-5-5-high",
		"claude-opus-5-5-xhigh",
		"claude-opus-5-5-max",
		"claude-haiku-5-5",
		"claude-haiku-5-5-low",
		"claude-haiku-5-5-medium",
		"claude-haiku-5-5-high",
		"claude-haiku-5-5-xhigh",
		"claude-haiku-5-5-max",
	} {
		require.Contains(t, models, model)
	}
	require.NotContains(t, models, "claude-sonnet-5-thinking")
}

func TestOpenAIChatRequestToClaudeMessagesEnablesSonnet46AdaptiveThinking(t *testing.T) {
	req := dto.GeneralOpenAIRequest{
		Model: "claude-sonnet-4-6-high",
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-sonnet-4-6", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "high", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
	// rc.32 leaves the adaptive model's default temperature implicit.
	require.Nil(t, claudeReq.Temperature)
	require.Nil(t, claudeReq.TopP)
}

func TestOpenAIChatRequestToClaudeMessagesKeepsOpus47AdaptiveThinkingRestrictions(t *testing.T) {
	topP := 0.8
	topK := 4
	temperature := 0.7
	req := dto.GeneralOpenAIRequest{
		Model:       "claude-opus-4-7-medium",
		TopP:        &topP,
		TopK:        &topK,
		Temperature: &temperature,
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-opus-4-7", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "summarized", claudeReq.Thinking.Display)
	require.Equal(t, "medium", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
	require.Nil(t, claudeReq.Temperature)
	require.Nil(t, claudeReq.TopP)
	require.Nil(t, claudeReq.TopK)
}

func TestOpenAIChatRequestToClaudeMessagesKeepsOpus48AdaptiveThinkingRestrictions(t *testing.T) {
	topP := 0.8
	topK := 4
	temperature := 0.7
	req := dto.GeneralOpenAIRequest{
		Model:       "claude-opus-4-8-xhigh",
		TopP:        &topP,
		TopK:        &topK,
		Temperature: &temperature,
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-opus-4-8", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "summarized", claudeReq.Thinking.Display)
	require.Equal(t, "xhigh", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
	require.Nil(t, claudeReq.Temperature)
	require.Nil(t, claudeReq.TopP)
	require.Nil(t, claudeReq.TopK)
}

func TestOpenAIChatRequestToClaudeMessagesEnablesFable5AdaptiveThinking(t *testing.T) {
	topP := 0.8
	topK := 4
	temperature := 0.7
	req := dto.GeneralOpenAIRequest{
		Model:       "claude-fable-5-max",
		TopP:        &topP,
		TopK:        &topK,
		Temperature: &temperature,
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-fable-5", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "summarized", claudeReq.Thinking.Display)
	require.Equal(t, "max", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
	require.Nil(t, claudeReq.Temperature)
	require.Nil(t, claudeReq.TopP)
	require.Nil(t, claudeReq.TopK)
}

func TestOpenAIChatRequestToClaudeMessagesOmitsSamplingForSonnet5(t *testing.T) {
	topP := 0.8
	topK := 4
	temperature := 0.7
	req := dto.GeneralOpenAIRequest{
		Model:       "claude-sonnet-5",
		TopP:        &topP,
		TopK:        &topK,
		Temperature: &temperature,
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-sonnet-5", claudeReq.Model)
	require.Nil(t, claudeReq.Thinking)
	require.Empty(t, claudeReq.OutputConfig)
	require.Nil(t, claudeReq.Temperature)
	require.Nil(t, claudeReq.TopP)
	require.Nil(t, claudeReq.TopK)
}

func TestOpenAIChatRequestToClaudeMessagesEnablesSonnet5EffortSuffix(t *testing.T) {
	topP := 0.8
	topK := 4
	temperature := 0.7
	req := dto.GeneralOpenAIRequest{
		Model:       "claude-sonnet-5-xhigh",
		TopP:        &topP,
		TopK:        &topK,
		Temperature: &temperature,
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-sonnet-5", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "summarized", claudeReq.Thinking.Display)
	require.Equal(t, "xhigh", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
	require.Nil(t, claudeReq.Temperature)
	require.Nil(t, claudeReq.TopP)
	require.Nil(t, claudeReq.TopK)
}

func TestOpenAIChatRequestToClaudeAlwaysAdaptiveEffort(t *testing.T) {
	for _, model := range []string{"claude-opus-5-5", "claude-opus-5-6", "claude-sonnet-5-6"} {
		for _, tc := range []struct{ suffix, effort, wantEffort string }{
			{"", "", ""},
			{"-thinking", "", "medium"},
			{"", "none", "low"},
			{"-low", "", "low"},
			{"-medium", "", "medium"},
			{"", "high", "high"},
			{"-xhigh", "", "xhigh"},
			{"-max", "", "max"},
		} {
			t.Run(model+tc.suffix+"/"+tc.effort, func(t *testing.T) {
				meta := adaptiveThinkingTestMeta()
				temperature := 0.7
				req := dto.GeneralOpenAIRequest{
					Model:           model + tc.suffix,
					ReasoningEffort: tc.effort,
					Temperature:     &temperature,
					Messages:        []dto.Message{{Role: "user", Content: "hello"}},
				}
				claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), meta, req)
				require.NoError(t, err)
				assert.Equal(t, model, claudeReq.Model)
				assert.Nil(t, claudeReq.Temperature)
				if tc.wantEffort == "" {
					assert.Nil(t, claudeReq.Thinking)
					assert.Empty(t, claudeReq.OutputConfig)
					assert.Equal(t, "medium", meta.GetReasoningEffort())
					return
				}
				require.NotNil(t, claudeReq.Thinking)
				assert.Equal(t, "adaptive", claudeReq.Thinking.Type)
				assert.Nil(t, claudeReq.Thinking.BudgetTokens)
				assert.Equal(t, tc.wantEffort, gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
				assert.Equal(t, tc.wantEffort, meta.GetReasoningEffort())
			})
		}
	}
}

func TestOpenAIChatRequestToClaudeHaiku55UsesAdaptiveEffortWithoutSampling(t *testing.T) {
	topP := 0.8
	temperature := 0.7
	for _, tc := range []struct{ name, model, reasoningEffort, wantEffort string }{
		{"bare", "claude-haiku-5-5", "", ""},
		{"effort suffix", "claude-haiku-5-5-low", "", "low"},
		{"thinking suffix", "claude-haiku-5-5-thinking", "", "medium"},
		{"reasoning effort", "claude-haiku-5-5", "high", "high"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := dto.GeneralOpenAIRequest{
				Model:           tc.model,
				ReasoningEffort: tc.reasoningEffort,
				TopP:            &topP,
				Temperature:     &temperature,
				Messages:        []dto.Message{{Role: "user", Content: "hello"}},
			}
			claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
			require.NoError(t, err)
			require.Equal(t, "claude-haiku-5-5", claudeReq.Model)
			require.Nil(t, claudeReq.Temperature)
			require.Nil(t, claudeReq.TopP)
			if tc.wantEffort == "" {
				require.Nil(t, claudeReq.Thinking)
				require.Empty(t, claudeReq.OutputConfig)
				return
			}
			require.NotNil(t, claudeReq.Thinking)
			require.Equal(t, "adaptive", claudeReq.Thinking.Type)
			require.Nil(t, claudeReq.Thinking.BudgetTokens)
			require.Equal(t, tc.wantEffort, gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
		})
	}
}

func TestOpenAIChatRequestToClaudeSonnet55TurnsThinkingOffWithBetweenTools(t *testing.T) {
	temperature := 0.7
	req := dto.GeneralOpenAIRequest{
		Model:           "claude-sonnet-5-5",
		ReasoningEffort: "none",
		Temperature:     &temperature,
		Messages:        []dto.Message{{Role: "user", Content: "hello"}},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-sonnet-5-5", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, dto.Thinking{Type: "between_tools"}, *claudeReq.Thinking)
	require.Empty(t, claudeReq.OutputConfig)
	require.Nil(t, claudeReq.Temperature)
}

func TestOpenAIChatRequestToClaudeMessagesMapsSonnet5ReasoningEffort(t *testing.T) {
	req := dto.GeneralOpenAIRequest{
		Model:           "claude-sonnet-5",
		ReasoningEffort: "low",
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-sonnet-5", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "summarized", claudeReq.Thinking.Display)
	require.Nil(t, claudeReq.Thinking.BudgetTokens)
	require.Equal(t, "low", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
}

func TestOpenAIChatRequestToClaudeMessagesMapsSonnet5ReasoningBudgetToAdaptive(t *testing.T) {
	req := dto.GeneralOpenAIRequest{
		Model:     "claude-sonnet-5",
		Reasoning: []byte(`{"max_tokens":32000}`),
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-sonnet-5", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "summarized", claudeReq.Thinking.Display)
	require.Nil(t, claudeReq.Thinking.BudgetTokens)
	require.Equal(t, "high", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
}

func TestOpenAIChatRequestToClaudeMessagesMapsOpus48ThinkingToAdaptiveHigh(t *testing.T) {
	topP := 0.8
	topK := 4
	temperature := 0.7
	req := dto.GeneralOpenAIRequest{
		Model:       "claude-opus-4-8-thinking",
		TopP:        &topP,
		TopK:        &topK,
		Temperature: &temperature,
		Messages: []dto.Message{
			{
				Role:    "user",
				Content: "hello",
			},
		},
	}

	claudeReq, err := relayconvert.OpenAIChatRequestToClaudeMessages(context.Background(), adaptiveThinkingTestMeta(), req)
	require.NoError(t, err)

	require.Equal(t, "claude-opus-4-8", claudeReq.Model)
	require.NotNil(t, claudeReq.Thinking)
	require.Equal(t, "adaptive", claudeReq.Thinking.Type)
	require.Equal(t, "summarized", claudeReq.Thinking.Display)
	require.Equal(t, "high", gjson.GetBytes(claudeReq.OutputConfig, "effort").String())
	require.Nil(t, claudeReq.Temperature)
	require.Nil(t, claudeReq.TopP)
	require.Nil(t, claudeReq.TopK)
}

func adaptiveThinkingTestMeta() convmeta.Meta {
	return &convmeta.Values{Options: &convmeta.Options{
		Claude: convmeta.ClaudeOptions{
			ThinkingAdapterEnabled:                true,
			ThinkingAdapterBudgetTokensPercentage: 0.8,
			DefaultMaxTokens:                      func(string) int { return 8192 },
		},
	}}
}
