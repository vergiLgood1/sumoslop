package ai

import "testing"

func TestCostRoundsUp(t *testing.T) {
	cases := []struct {
		tokens int64
		price  int64
		want   int64
	}{
		{0, 2000, 0},
		{1, 2000, 1},
		{1000, 2000, 2},
		{500, 8000, 4},
		{1000000, 1234, 1234},
	}
	for _, tc := range cases {
		if got := Cost(tc.tokens, tc.price); got != tc.want {
			t.Fatalf("Cost(%d,%d)=%d want %d", tc.tokens, tc.price, got, tc.want)
		}
	}
}

func TestUsageCostMatchesSpecExample(t *testing.T) {
	m := Model{InputPricePer1M: 2000, OutputPricePer1M: 8000}
	if got := UsageCost(m, 1000, 500); got != 6 {
		t.Fatalf("cost=%d want 6", got)
	}
	if got := UsageCost(m, 0, 0); got != 0 {
		t.Fatalf("zero cost=%d", got)
	}
}

func TestReserveCostUsesModelOutputLimitWhenMaxTokensAbsent(t *testing.T) {
	m := Model{
		ContextWindow:     1000,
		MaxOutputTokens:   100,
		InputPricePer1M:   1000000,
		OutputPricePer1M:  1000000,
	}
	got := ReserveCost(m, nil)
	if got != 1100 {
		t.Fatalf("reserve=%d want 1100", got)
	}
	max := 10
	got = ReserveCost(m, &max)
	if got != 1010 {
		t.Fatalf("reserve with max=%d want 1010", got)
	}
}
