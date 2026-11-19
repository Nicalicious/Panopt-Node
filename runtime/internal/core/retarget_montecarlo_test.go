package core

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

// modelV4MinerRace draws independent exponential completion times for 50
// equally powered miners. The fastest valid block wins the entire subsidy.
// This is a reproducible model of honest miners, not a network or attack test.
func modelV4MinerRace(seed int64, multiplier float64) (firstTwenty, lastTwenty, total int64, mostWins int) {
	p, _ := ProfileFor("testnet")
	blocks := make([]Block, 22, 122)
	for i := range blocks {
		blocks[i] = Block{Height: uint64(i), Timestamp: p.GenesisTime + int64(i)*p.TargetBlockSeconds, Difficulty: p.InitialDifficulty}
	}
	rng := rand.New(rand.NewSource(seed))
	const miners = 50
	wins := [miners]int{}
	baselineTotalRate := math.Exp2(float64(p.InitialDifficulty)) / float64(p.TargetBlockSeconds)
	perMinerRate := baselineTotalRate * multiplier / miners
	for i := 0; i < 100; i++ {
		bits := ExpectedDifficulty(blocks, p)
		shortest := math.MaxFloat64
		winner := -1
		for miner := 0; miner < miners; miner++ {
			seconds := rng.ExpFloat64() * math.Exp2(float64(bits)) / perMinerRate
			if seconds < shortest {
				shortest, winner = seconds, miner
			}
		}
		interval := int64(math.Ceil(shortest))
		if interval < 1 {
			interval = 1 // legacy consensus requires strictly increasing integer timestamps
		}
		prev := blocks[len(blocks)-1]
		blocks = append(blocks, Block{Height: prev.Height + 1, Timestamp: prev.Timestamp + interval, Difficulty: bits})
		wins[winner]++
		total += interval
		if i < 20 {
			firstTwenty += interval
		}
		if i >= 80 {
			lastTwenty += interval
		}
	}
	for _, count := range wins {
		if count > mostWins {
			mostWins = count
		}
	}
	return
}

func percentile(values []int64, pct int) int64 {
	sorted := append([]int64(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	return sorted[(len(sorted)-1)*pct/100]
}

func TestV4ProbabilisticMinerRaces(t *testing.T) {
	const trials = 200
	for _, multiplier := range []float64{0.001, 0.01, 0.1, 1, 10, 100, 1000} {
		first := make([]int64, trials)
		last := make([]int64, trials)
		total := make([]int64, trials)
		for trial := 0; trial < trials; trial++ {
			var mostWins int
			first[trial], last[trial], total[trial], mostWins = modelV4MinerRace(int64(trial+1), multiplier)
			if first[trial] <= 0 || last[trial] <= 0 || total[trial] < first[trial]+last[trial] || mostWins <= 0 || mostWins >= 100 {
				t.Fatalf("invalid simulated race: rate=%g trial=%d", multiplier, trial)
			}
		}
		t.Logf("hashrate=%gx, 50 miners, 200 trials: first20 p10/p50/p90=%d/%d/%ds; last20=%d/%d/%ds; total100=%d/%d/%ds", multiplier,
			percentile(first, 10), percentile(first, 50), percentile(first, 90),
			percentile(last, 10), percentile(last, 50), percentile(last, 90),
			percentile(total, 10), percentile(total, 50), percentile(total, 90))
		if multiplier == 1 && (percentile(total, 50) < 6000 || percentile(total, 50) > 20000) {
			t.Fatal("baseline median 100-block time outside broad PoW sanity range")
		}
	}
}
