package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"panopt.local/coin/internal/core"
	"time"
)

// MinerSettings controls the experimental single-worker miner. CPUPercent is
// the maximum busy-time share of one logical CPU, not a host-wide CPU percent.
type MinerSettings struct {
	Address    string `json:"address"`
	CPUPercent int    `json:"cpu_percent"`
	AutoStart  bool   `json:"auto_start"`
}

func validMinerSettings(s MinerSettings) error {
	if s.CPUPercent < 5 || s.CPUPercent > 100 {
		return errors.New("CPU limit must be between 5 and 100 percent of one core")
	}
	if s.Address != "" && !core.ValidAddress(s.Address) {
		return errors.New("invalid mining reward address")
	}
	if s.AutoStart && s.Address == "" {
		return errors.New("auto-start requires a mining reward address")
	}
	return nil
}

func (n *Node) loadMinerSettings() error {
	data, err := os.ReadFile(n.minerSettingsPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var settings MinerSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return fmt.Errorf("invalid miner settings: %w", err)
	}
	if err := validMinerSettings(settings); err != nil {
		return err
	}
	n.minerSettings = settings
	n.minerAddress = settings.Address
	return nil
}

// saveMinerSettings is called with the node mutex held. A failed write does
// not silently change the in-memory configuration.
func (n *Node) saveMinerSettings(settings MinerSettings) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	tmp := n.minerSettingsPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, n.minerSettingsPath)
}

func (n *Node) ConfigureMining(settings MinerSettings) error {
	if err := validMinerSettings(settings); err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.Mining && settings.Address != n.minerAddress {
		return errors.New("stop mining before changing the reward address")
	}
	if err := n.saveMinerSettings(settings); err != nil {
		return err
	}
	n.minerSettings = settings
	if !n.Mining {
		n.minerAddress = settings.Address
	}
	return nil
}

// StartConfiguredMining seeds the initial public reward address only once.
// Subsequent GUI pauses persist across container restarts despite -mine-address.
func (n *Node) StartConfiguredMining(bootstrapAddress string) error {
	n.mu.Lock()
	settings := n.minerSettings
	if settings.Address == "" && bootstrapAddress != "" {
		settings.Address = bootstrapAddress
		settings.AutoStart = true
		if err := validMinerSettings(settings); err != nil {
			n.mu.Unlock()
			return err
		}
		if err := n.saveMinerSettings(settings); err != nil {
			n.mu.Unlock()
			return err
		}
		n.minerSettings = settings
		n.minerAddress = settings.Address
	}
	n.mu.Unlock()
	if settings.AutoStart {
		return n.StartMining(settings.Address)
	}
	return nil
}

// PauseMining persists the stop choice; StopMining only cancels during shutdown.
func (n *Node) PauseMining() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	settings := n.minerSettings
	settings.AutoStart = false
	if err := n.saveMinerSettings(settings); err != nil {
		return err
	}
	n.minerSettings = settings
	if n.minerCancel != nil {
		n.minerCancel()
	}
	return nil
}

// throttleMiner enforces a wall-clock duty cycle for the single hashing worker.
// Waiting for the minimum block spacing is separate and consumes no CPU.
func throttleMiner(ctx context.Context, windowStart *time.Time, percent int) bool {
	const window = 100 * time.Millisecond
	busy := time.Duration(percent) * time.Millisecond
	elapsed := time.Since(*windowStart)
	if elapsed < busy {
		return true
	}
	if remaining := window - elapsed; remaining > 0 {
		timer := time.NewTimer(remaining)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
		}
	}
	*windowStart = time.Now()
	return true
}
