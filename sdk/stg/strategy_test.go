package stg

import (
	"testing"
)

func TestStrategy_Calculate(t *testing.T) {
	tests := []struct {
		name    string
		percent float64
		want    uint
	}{
		{
			name:    "1% should return 9.9 rounded up to 10",
			percent: 1,
			want:    10,
		},
		{
			name:    "50% should return 5",
			percent: 50,
			want:    5,
		},
		{
			name:    "30% should return 7",
			percent: 30,
			want:    7,
		},
		{
			name:    "90% should return 1",
			percent: 90,
			want:    1,
		},
		{
			name:    "0% should return 10",
			percent: 0,
			want:    10,
		},
		{
			name:    "100% should return 0",
			percent: 100,
			want:    0,
		},
		{
			name:    "25% should return 7.5 rounded up to 8",
			percent: 25,
			want:    8,
		},
		{
			name:    "75% should return 2.5 rounded up to 3",
			percent: 75,
			want:    3,
		},
		{
			name:    "10% should return 9",
			percent: 10,
			want:    9,
		},
		{
			name:    "99% should return 0.1 rounded up to 1",
			percent: 99,
			want:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Strategy[bool]{
				Percent: tt.percent,
			}
			got := s.Calculate()
			if got != tt.want {
				t.Errorf("Calculate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStrategy_SetQtdCall(t *testing.T) {
	tests := []struct {
		name           string
		initialQtdCall uint
		wantQtdCall    uint
	}{
		{
			name:           "should increment from 0 to 1",
			initialQtdCall: 0,
			wantQtdCall:    1,
		},
		{
			name:           "should increment from 5 to 6",
			initialQtdCall: 5,
			wantQtdCall:    6,
		},
		{
			name:           "should increment from 9 to 10",
			initialQtdCall: 9,
			wantQtdCall:    10,
		},
		{
			name:           "should reset from 10 to 0",
			initialQtdCall: 10,
			wantQtdCall:    0,
		},
		{
			name:           "should increment from 1 to 2",
			initialQtdCall: 1,
			wantQtdCall:    2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Strategy[bool]{
				QtdCall: tt.initialQtdCall,
			}
			s.SetQtdCall()
			if s.QtdCall != tt.wantQtdCall {
				t.Errorf("SetQtdCall() QtdCall = %v, want %v", s.QtdCall, tt.wantQtdCall)
			}
		})
	}
}

func TestStrategy_StickyPercent(t *testing.T) {
	s := &Strategy[bool]{Percent: 50}

	t.Run("same user is stable across calls", func(t *testing.T) {
		first := s.StickyPercent("flag-a", "user-1")
		for i := 0; i < 20; i++ {
			if got := s.StickyPercent("flag-a", "user-1"); got != first {
				t.Fatalf("call %d: StickyPercent = %v, want stable %v", i+1, got, first)
			}
		}
	})

	t.Run("boundary percents", func(t *testing.T) {
		zero := &Strategy[bool]{Percent: 0}
		full := &Strategy[bool]{Percent: 100}
		if zero.StickyPercent("any", "user") {
			t.Error("0% should always be inactive")
		}
		if !full.StickyPercent("any", "user") {
			t.Error("100% should always be active")
		}
	})

	t.Run("different users can land in different buckets", func(t *testing.T) {
		// Precomputed: user-1 -> 88 (off at 50%), user-2 -> 45 (on at 50%)
		if s.StickyPercent("flag-a", "user-1") {
			t.Error("user-1 should be outside 50% bucket for flag-a")
		}
		if !s.StickyPercent("flag-a", "user-2") {
			t.Error("user-2 should be inside 50% bucket for flag-a")
		}
	})
}

func TestStrategy_Bool(t *testing.T) {
	tests := []struct {
		name      string
		strategy  Strategy[bool]
		flagName  string
		sessionID string
		want      bool
	}{
		{
			name: "empty SessionsID - sticky percent inactive for this user",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID:   map[string]bool{},
				Percent:      50,
			},
			flagName:  "flag-a",
			sessionID: "user-1", // hash%100=88 >= 50
			want:      false,
		},
		{
			name: "empty SessionsID - sticky percent active for this user",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID:   map[string]bool{},
				Percent:      50,
			},
			flagName:  "flag-a",
			sessionID: "user-2", // hash%100=45 < 50
			want:      true,
		},
		{
			name: "nil SessionsID - sticky percent with 100%",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID:   nil,
				Percent:      100,
			},
			flagName:  "any-flag",
			sessionID: "session-456",
			want:      true,
		},
		{
			name: "sessionID exists and is true",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID: map[string]bool{
					"session-abc": true,
					"session-def": false,
				},
				Percent: 50,
			},
			flagName:  "feature",
			sessionID: "session-abc",
			want:      true,
		},
		{
			name: "sessionID exists (presence wins)",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID: map[string]bool{
					"session-abc": true,
					"session-def": false,
				},
				Percent: 50,
			},
			flagName:  "feature",
			sessionID: "session-def",
			want:      true,
		},
		{
			name: "sessionID does not exist in map",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID: map[string]bool{
					"session-abc": true,
					"session-def": false,
				},
				Percent: 50,
			},
			flagName:  "feature",
			sessionID: "session-xyz",
			want:      false,
		},
		{
			name: "empty SessionsID - 0% always inactive",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID:   map[string]bool{},
				Percent:      0,
			},
			flagName:  "feature",
			sessionID: "session-test",
			want:      false,
		},
		{
			name: "empty SessionsID - 100% always active",
			strategy: Strategy[bool]{
				WithStrategy: true,
				SessionsID:   map[string]bool{},
				Percent:      100,
			},
			flagName:  "feature",
			sessionID: "session-test",
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.strategy.StrategyBool(tt.flagName, tt.sessionID)
			if got != tt.want {
				t.Errorf("StrategyBool() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStrategy_SetQtdCall_Sequential(t *testing.T) {
	s := &Strategy[bool]{QtdCall: 0}

	// Test sequential calls to verify the cycle
	expected := []uint{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 0, 1, 2}

	for i, want := range expected {
		s.SetQtdCall()
		if s.QtdCall != want {
			t.Errorf("Call %d: SetQtdCall() QtdCall = %v, want %v", i+1, s.QtdCall, want)
		}
	}
}
