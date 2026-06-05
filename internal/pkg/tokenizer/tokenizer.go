package tokenizer

// Pricing info per model (USD per 1M tokens)
var modelPricing = map[string]struct{ Input, Output float64 }{
	"GPT-4o":             {Input: 5.0, Output: 15.0},
	"GPT-4 Turbo":        {Input: 10.0, Output: 30.0},
	"GPT-3.5 Turbo":      {Input: 0.5, Output: 1.5},
	"Claude 3.5 Sonnet":  {Input: 3.0, Output: 15.0},
	"Claude 3 Haiku":     {Input: 0.25, Output: 1.25},
	"Gemini 1.5 Pro":     {Input: 3.5, Output: 10.5},
	"Gemini 1.5 Flash":   {Input: 0.075, Output: 0.30},
	"Qwen-Max":           {Input: 0.4, Output: 1.2},
	"Qwen-Plus":          {Input: 0.2, Output: 0.6},
	"Qwen-Turbo":         {Input: 0.08, Output: 0.24},
	"ERNIE 4.0":          {Input: 0.8, Output: 2.4},
	"ERNIE 3.5":          {Input: 0.12, Output: 0.36},
	"GLM-4":              {Input: 0.5, Output: 1.5},
	"GLM-4V":             {Input: 0.5, Output: 1.5},
	"Llama 3 70B":        {Input: 0.0, Output: 0.0},
	"Mistral Large":      {Input: 4.0, Output: 12.0},
}

// EstimateTokens estimates token count from character count.
// Rough heuristic: ~4 chars per token for English, ~2 chars per token for Chinese.
func EstimateTokens(text string) int {
	if len(text) == 0 {
		return 0
	}
	// Simple estimation: 4 chars per token
	return len(text) / 4
}

// CalculateCost computes cost based on model and token counts.
func CalculateCost(model string, inputTokens, outputTokens int) float64 {
	pricing, ok := modelPricing[model]
	if !ok {
		// Default pricing for unknown models
		pricing = struct{ Input, Output float64 }{Input: 1.0, Output: 3.0}
	}

	inputCost := float64(inputTokens) / 1_000_000 * pricing.Input
	outputCost := float64(outputTokens) / 1_000_000 * pricing.Output
	return inputCost + outputCost
}
