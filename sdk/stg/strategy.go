package stg

import (
	"fmt"
	"hash/fnv"
	"math"
)

type Strategy[T any] struct {
	WithStrategy bool         `json:"with_strategy"`
	SessionsID   map[string]T `json:"session_id"`
	Percent      float64      `json:"percent"`
	QtdCall      uint         `json:"qtd_call"` // deprecated: kept for wire compat; evaluation no longer uses it
}

/*
	Calculate -> This function Calculate

1% -> percent -> (100-1)/10 = 9.9
50% -> percent -> (100-50)/10 = 5
30% -> percent -> (100-30)/10 = 7
90% -> percent -> (100-90)/10 = 1
*/
const MaxCall = 10

// Calculate -> This function Calculate the value of the strategy
func (s *Strategy[T]) Calculate() uint {
	return uint(math.Ceil((float64(100) - s.Percent) / float64(MaxCall)))
}

func (s *Strategy[T]) SetQtdCall() {
	if s.QtdCall == MaxCall {
		s.QtdCall = 0
	} else {
		s.QtdCall += 1
	}
}

// Value -> This function return value by strategy
func (s *Strategy[T]) Value(sessionID string) (output T) {
	value, ok := s.SessionsID[sessionID]
	if !ok {
		return s.SessionsID["0"]
	}

	if ok && s.Percent <= 0 || s.Percent >= 100 {
		return value
	}

	return s.SessionsID[fmt.Sprintf("%d", s.Calculate())]
}

// StickyPercent returns whether flagName+userID falls in the rollout bucket.
// The assignment is stable: the same pair always gets the same result.
func (s *Strategy[T]) StickyPercent(flagName, userID string) bool {
	if s.Percent <= 0 {
		return false
	}
	if s.Percent >= 100 {
		return true
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(flagName))
	_, _ = h.Write([]byte{':'})
	_, _ = h.Write([]byte(userID))
	return h.Sum32()%100 < uint32(s.Percent)
}

// StrategyBool returns active/inactive for a session.
// With a session whitelist, presence wins. Otherwise percent is sticky via hash(flag+userID).
func (s *Strategy[T]) StrategyBool(flagName, sessionID string) (output bool) {
	if len(s.SessionsID) == 0 {
		return s.StickyPercent(flagName, sessionID)
	}

	if _, ok := s.SessionsID[sessionID]; ok {
		return true
	}

	return false
}

// Balancer evaluates percent rollout without a user identity (anonymous bucket).
func (s *Strategy[T]) Balancer(flagName string) bool {
	return s.StickyPercent(flagName, "")
}
