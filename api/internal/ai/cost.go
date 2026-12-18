package ai

// Cost rounds one token component up to whole IDR.
func Cost(tokens int64, pricePer1M int64) int64 {
	if tokens <= 0 || pricePer1M <= 0 {
		return 0
	}
	return (tokens*pricePer1M + 999999) / 1000000
}

// UsageCost computes the actual cost for prompt and completion tokens.
func UsageCost(m Model, promptTokens, completionTokens int) int64 {
	return Cost(int64(promptTokens), m.InputPricePer1M) + Cost(int64(completionTokens), m.OutputPricePer1M)
}

// ReserveCost computes the hold using the full context window and the output bound.
func ReserveCost(m Model, maxTokens *int) int64 {
	outputUpper := m.MaxOutputTokens
	if maxTokens != nil {
		outputUpper = *maxTokens
	}
	return Cost(int64(m.ContextWindow), m.InputPricePer1M) + Cost(int64(outputUpper), m.OutputPricePer1M)
}
