package dto

import (
	"fmt"
	"testing"

	kitutil "github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeminiChatRequestPreservesNativeImageOptions(t *testing.T) {
	for _, fields := range []struct {
		metadata string
		format   string
	}{
		{"imageMetadata", "responseFormat"},
		{"image_metadata", "response_format"},
	} {
		t.Run(fields.format, func(t *testing.T) {
			body := fmt.Sprintf(`{
				"contents":[{"role":"user","parts":[
					{"inlineData":{"mimeType":"image/png","data":"YmFzZQ=="},"%s":{"referenceType":"BASE_IMAGE"}},
					{"inlineData":{"mimeType":"image/png","data":"bWFzaw=="},"%s":{"referenceType":"MASK"}}
				]}],
				"generationConfig":{"%s":{"image":{"mimeType":"IMAGE_PNG"}}}
			}`, fields.metadata, fields.metadata, fields.format)
			var request GeminiChatRequest
			require.NoError(t, kitutil.Unmarshal([]byte(body), &request))
			encoded, err := kitutil.Marshal(request)
			require.NoError(t, err)
			assert.JSONEq(t, `{
				"contents":[{"role":"user","parts":[
					{"inlineData":{"mimeType":"image/png","data":"YmFzZQ=="},"imageMetadata":{"referenceType":"BASE_IMAGE"}},
					{"inlineData":{"mimeType":"image/png","data":"bWFzaw=="},"imageMetadata":{"referenceType":"MASK"}}
				]}],
				"generationConfig":{"responseFormat":{"image":{"mimeType":"IMAGE_PNG"}}}
			}`, string(encoded))
		})
	}
}

func TestGeminiChatGenerationConfigPreservesExplicitZeroValuesCamelCase(t *testing.T) {
	raw := []byte(`{
		"contents":[{"role":"user","parts":[{"text":"hello"}]}],
		"generationConfig":{
			"topP":0,
			"topK":0,
			"maxOutputTokens":0,
			"candidateCount":0,
			"seed":0,
			"responseLogprobs":false
		}
	}`)

	var req GeminiChatRequest
	require.NoError(t, kitutil.Unmarshal(raw, &req))

	encoded, err := kitutil.Marshal(req)
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, kitutil.Unmarshal(encoded, &out))

	generationConfig, ok := out["generationConfig"].(map[string]any)
	require.True(t, ok)

	assert.Contains(t, generationConfig, "topP")
	assert.Contains(t, generationConfig, "topK")
	assert.Contains(t, generationConfig, "maxOutputTokens")
	assert.Contains(t, generationConfig, "candidateCount")
	assert.Contains(t, generationConfig, "seed")
	assert.Contains(t, generationConfig, "responseLogprobs")

	assert.Equal(t, float64(0), generationConfig["topP"])
	assert.Equal(t, float64(0), generationConfig["topK"])
	assert.Equal(t, float64(0), generationConfig["maxOutputTokens"])
	assert.Equal(t, float64(0), generationConfig["candidateCount"])
	assert.Equal(t, float64(0), generationConfig["seed"])
	assert.Equal(t, false, generationConfig["responseLogprobs"])
}

func TestGeminiChatGenerationConfigPreservesExplicitZeroValuesSnakeCase(t *testing.T) {
	raw := []byte(`{
		"contents":[{"role":"user","parts":[{"text":"hello"}]}],
		"generationConfig":{
			"top_p":0,
			"top_k":0,
			"max_output_tokens":0,
			"candidate_count":0,
			"seed":0,
			"response_logprobs":false
		}
	}`)

	var req GeminiChatRequest
	require.NoError(t, kitutil.Unmarshal(raw, &req))

	encoded, err := kitutil.Marshal(req)
	require.NoError(t, err)

	var out map[string]any
	require.NoError(t, kitutil.Unmarshal(encoded, &out))

	generationConfig, ok := out["generationConfig"].(map[string]any)
	require.True(t, ok)

	assert.Contains(t, generationConfig, "topP")
	assert.Contains(t, generationConfig, "topK")
	assert.Contains(t, generationConfig, "maxOutputTokens")
	assert.Contains(t, generationConfig, "candidateCount")
	assert.Contains(t, generationConfig, "seed")
	assert.Contains(t, generationConfig, "responseLogprobs")

	assert.Equal(t, float64(0), generationConfig["topP"])
	assert.Equal(t, float64(0), generationConfig["topK"])
	assert.Equal(t, float64(0), generationConfig["maxOutputTokens"])
	assert.Equal(t, float64(0), generationConfig["candidateCount"])
	assert.Equal(t, float64(0), generationConfig["seed"])
	assert.Equal(t, false, generationConfig["responseLogprobs"])
}
