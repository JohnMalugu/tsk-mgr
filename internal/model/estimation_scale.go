package model

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Abstention cards: a voter who is unsure ("?") or wants a break ("coffee") does not count toward the numbers
const (
	EstimationCardUnsure = "?"
	EstimationCardCoffee = "coffee"
)

type estimationCard struct {
	Value  string
	Points float64
}

// Numeric cards for each scale, lowest first. T-shirt sizes map to relative points for the statistics.
var estimationDecks = map[EstimationScale][]estimationCard{
	EstimationScaleFibonacci: {
		{"0", 0}, {"1", 1}, {"2", 2}, {"3", 3}, {"5", 5}, {"8", 8}, {"13", 13}, {"21", 21}, {"34", 34}, {"55", 55}, {"89", 89},
	},
	EstimationScaleModifiedFibonacci: {
		{"0", 0}, {"0.5", 0.5}, {"1", 1}, {"2", 2}, {"3", 3}, {"5", 5}, {"8", 8}, {"13", 13}, {"20", 20}, {"40", 40}, {"100", 100},
	},
	EstimationScalePowersOfTwo: {
		{"0", 0}, {"1", 1}, {"2", 2}, {"4", 4}, {"8", 8}, {"16", 16}, {"32", 32}, {"64", 64},
	},
	EstimationScaleTShirt: {
		{"XS", 1}, {"S", 2}, {"M", 3}, {"L", 5}, {"XL", 8}, {"XXL", 13},
	},
}

// Cards lists every card a voter may play on the scale, numeric cards first, then the abstention cards
func (s EstimationScale) Cards() []string {
	deck := estimationDecks[s]
	cards := make([]string, 0, len(deck)+2)
	for _, c := range deck {
		cards = append(cards, c.Value)
	}
	return append(cards, EstimationCardUnsure, EstimationCardCoffee)
}

func (s EstimationScale) cardIndex(value string) int {
	for i, c := range estimationDecks[s] {
		if c.Value == value {
			return i
		}
	}
	return -1
}

// NormalizeCard maps what a voter typed to the scale's card, so "m", " M " and "M" are the same vote.
// It returns an error when the value is not on the scale.
func (s EstimationScale) NormalizeCard(value string) (string, error) {
	v := strings.TrimSpace(value)
	switch strings.ToLower(v) {
	case "?", "unsure":
		return EstimationCardUnsure, nil
	case "coffee", "☕", "break":
		return EstimationCardCoffee, nil
	}
	if s == EstimationScaleTShirt {
		v = strings.ToUpper(v)
	}
	if s.cardIndex(v) >= 0 {
		return v, nil
	}
	return "", fmt.Errorf("%q is not a card on the %s scale (cards: %s)", value, s, strings.Join(s.Cards(), ", "))
}

// CardPoints returns the points a normalized card is worth, or nil for an abstention card
func (s EstimationScale) CardPoints(card string) *float64 {
	if i := s.cardIndex(card); i >= 0 {
		p := estimationDecks[s][i].Points
		return &p
	}
	return nil
}

// nearestCard returns the numeric card closest to points; a tie goes to the larger card, the safer estimate
func (s EstimationScale) nearestCard(points float64) string {
	deck := estimationDecks[s]
	best, bestDiff := "", math.Inf(1)
	for _, c := range deck {
		if d := math.Abs(c.Points - points); d <= bestDiff {
			best, bestDiff = c.Value, d
		}
	}
	return best
}

// ComputeEstimationStats summarises the votes of a round on scale s.
// Consensus means every numeric vote is the same card. The suggested value is the card nearest the median,
// and outliers are voters two or more cards away from it, who should explain their reasoning before a re-vote.
func ComputeEstimationStats(s EstimationScale, votes []EstimationVote) EstimationRoundStats {
	stats := EstimationRoundStats{VoteCount: len(votes), Distribution: make(map[string]int)}
	points := []float64{}
	cards := map[string]bool{}
	for _, v := range votes {
		stats.Distribution[v.Value]++
		p := s.CardPoints(v.Value)
		if p == nil {
			stats.Abstentions++
			continue
		}
		points = append(points, *p)
		cards[v.Value] = true
	}
	stats.NumericVotes = len(points)
	if len(points) == 0 {
		return stats
	}

	sort.Float64s(points)
	lo, hi := points[0], points[len(points)-1]
	sum := 0.0
	for _, p := range points {
		sum += p
	}
	mean := math.Round(sum/float64(len(points))*100) / 100
	var median float64
	if n := len(points); n%2 == 1 {
		median = points[n/2]
	} else {
		median = (points[n/2-1] + points[n/2]) / 2
	}
	stats.Min, stats.Max, stats.Mean, stats.Median = &lo, &hi, &mean, &median
	stats.Consensus = len(cards) == 1
	stats.SuggestedValue = s.nearestCard(median)

	suggested := s.cardIndex(stats.SuggestedValue)
	for _, v := range votes {
		i := s.cardIndex(v.Value)
		if i >= 0 && (i-suggested >= 2 || suggested-i >= 2) {
			stats.Outliers = append(stats.Outliers, v.Voter)
		}
	}
	sort.Strings(stats.Outliers)
	return stats
}
