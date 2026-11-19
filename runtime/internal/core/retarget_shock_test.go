package core

import (
	"math"
	"testing"
)

// modelV4Shock uses expected PoW work, not random draws. It exercises the
// consensus retarget rule under an abrupt, sustained hash-rate change.
func modelV4Shock(multiplier float64, blockCount int) (firstBlock int64, firstTen int64, firstTwenty int64, lastTwenty int64, longest int64, lowest uint8, highest uint8) {
	p, _ := ProfileFor("testnet")
	blocks := make([]Block, 22)
	for i := range blocks {
		blocks[i] = Block{Height: uint64(i), Timestamp: p.GenesisTime + int64(i)*p.TargetBlockSeconds, Difficulty: p.InitialDifficulty}
	}
	baselineHashesPerSecond := math.Exp2(float64(p.InitialDifficulty)) / float64(p.TargetBlockSeconds)
	hashesPerSecond := baselineHashesPerSecond * multiplier
	lowest, highest = p.InitialDifficulty, p.InitialDifficulty
	for i := 0; i < blockCount; i++ {
		bits := ExpectedDifficulty(blocks, p)
		seconds := int64(math.Ceil(math.Exp2(float64(bits)) / hashesPerSecond))
		if seconds < 1 {
			seconds = 1 // consensus timestamps must advance by at least one second
		}
		prev := blocks[len(blocks)-1]
		blocks = append(blocks, Block{Height: prev.Height + 1, Timestamp: prev.Timestamp + seconds, Difficulty: bits})
		if i == 0 {
			firstBlock = seconds
		}
		if i < 10 {
			firstTen += seconds
		}
		if i < 20 {
			firstTwenty += seconds
		}
		if i >= blockCount-20 {
			lastTwenty += seconds
		}
		if bits < lowest {
			lowest = bits
		}
		if bits > highest {
			highest = bits
		}
		if seconds > longest {
			longest = seconds
		}
	}
	return
}

func TestV4RetargetHashrateShocks(t *testing.T) {
	for _, multiplier := range []float64{0.001, 0.01, 0.1, 1, 10, 100, 1000} {
		firstBlock, firstTen, first, last, longest, low, high := modelV4Shock(multiplier, 100)
		t.Logf("hashrate=%gx first_block=%ds first10=%ds first20=%ds final20=%ds longest=%ds difficulty_range=%d..%d", multiplier, firstBlock, firstTen, first, last, longest, low, high)
		if multiplier > 1 && high <= 22 {
			t.Errorf("%gx hash-rate increase never raised difficulty", multiplier)
		}
		if multiplier < 1 && low >= 22 {
			t.Errorf("%gx hash-rate decrease never lowered difficulty", multiplier)
		}
		if multiplier == 1 && (low != 22 || high != 22 || first != 2400 || last != 2400) {
			t.Errorf("baseline cadence drifted: %d/%d seconds, %d..%d bits", first, last, low, high)
		}
	}
}
