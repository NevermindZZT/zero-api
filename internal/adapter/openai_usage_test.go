package adapter

import "testing"

func TestOpenAIExtractUsageCacheHitVariants(t *testing.T) {
	a := &OpenAIAdapter{}
	cases := []struct {
		name string
		body string
		want int
	}{
		{
			name: "prompt_tokens_details",
			body: `{"usage":{"prompt_tokens":4596,"completion_tokens":3,"total_tokens":4599,"prompt_tokens_details":{"cached_tokens":4480}}}`,
			want: 4480,
		},
		{
			name: "deepseek_native",
			body: `{"usage":{"prompt_tokens":4596,"completion_tokens":3,"total_tokens":4599,"prompt_cache_hit_tokens":4480,"prompt_cache_miss_tokens":116}}`,
			want: 4480,
		},
		{
			name: "canonical_stream_usage",
			body: `{"usage":{"prompt_tokens":4596,"completion_tokens":3,"total_tokens":4599,"cache_hit_tokens":4480}}`,
			want: 4480,
		},
		{
			name: "max_of_fields",
			body: `{"usage":{"prompt_tokens":4596,"completion_tokens":3,"total_tokens":4599,"prompt_tokens_details":{"cached_tokens":0},"prompt_cache_hit_tokens":4480,"cache_hit_tokens":4480}}`,
			want: 4480,
		},
		{
			name: "no_cache",
			body: `{"usage":{"prompt_tokens":4596,"completion_tokens":3,"total_tokens":4599}}`,
			want: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			usage, err := a.ExtractUsage([]byte(tc.body))
			if err != nil {
				t.Fatalf("ExtractUsage: %v", err)
			}
			if usage.CacheHitTokens != tc.want {
				t.Fatalf("CacheHitTokens=%d, want %d", usage.CacheHitTokens, tc.want)
			}
			if usage.PromptTokens != 4596 || usage.CompletionTokens != 3 || usage.TotalTokens != 4599 {
				t.Fatalf("unexpected usage: %+v", usage)
			}
		})
	}
}

func TestOpenAIExtractUsageCacheHitFromSSE(t *testing.T) {
	a := &OpenAIAdapter{}
	cases := []struct {
		name string
		body string
		want int
	}{
		{
			name: "openai_details",
			body: "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":4596,\"completion_tokens\":3,\"total_tokens\":4599,\"prompt_tokens_details\":{\"cached_tokens\":4480}}}\n\ndata: [DONE]\n\n",
			want: 4480,
		},
		{
			name: "deepseek_native",
			body: "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":4596,\"completion_tokens\":3,\"total_tokens\":4599,\"prompt_cache_hit_tokens\":4480}}\n\ndata: [DONE]\n\n",
			want: 4480,
		},
		{
			name: "canonical_stream_usage",
			body: "data: {\"usage\":{\"prompt_tokens\":4596,\"completion_tokens\":3,\"total_tokens\":4599,\"cache_hit_tokens\":4480}}\n\ndata: [DONE]\n\n",
			want: 4480,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			usage, err := a.ExtractUsage([]byte(tc.body))
			if err != nil {
				t.Fatalf("ExtractUsage: %v", err)
			}
			if usage.CacheHitTokens != tc.want {
				t.Fatalf("CacheHitTokens=%d, want %d", usage.CacheHitTokens, tc.want)
			}
		})
	}
}
