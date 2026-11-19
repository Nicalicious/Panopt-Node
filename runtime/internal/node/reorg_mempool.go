package node

import "panopt.local/coin/internal/core"

// reconcileReorgPending returns detached transfers that are still valid on the
// adopted chain, followed by previously pending transfers. The pool remains
// bounded and every retained transfer is checked against earlier selections.
func reconcileReorgPending(oldBlocks, newBlocks []core.Block, oldPending []core.Transaction, state core.State, profile core.Profile) []core.Transaction {
	fork := 0
	for fork < len(oldBlocks) && fork < len(newBlocks) && oldBlocks[fork].Hash == newBlocks[fork].Hash {
		fork++
	}
	confirmed := make(map[string]struct{})
	for _, block := range newBlocks[fork:] {
		for _, tx := range block.Transactions {
			confirmed[core.TxID(tx)] = struct{}{}
		}
	}
	seen := make(map[string]struct{})
	working := core.CloneState(state)
	result := make([]core.Transaction, 0, core.MaxTxPerBlock)
	consider := func(tx core.Transaction) {
		if len(result) >= core.MaxTxPerBlock {
			return
		}
		id := core.TxID(tx)
		if _, ok := confirmed[id]; ok {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		if _, err := core.ApplyTx(&working, tx, profile); err == nil {
			result = append(result, tx)
		}
	}
	for _, block := range oldBlocks[fork:] {
		for _, tx := range block.Transactions {
			consider(tx)
		}
	}
	for _, tx := range oldPending {
		consider(tx)
	}
	return result
}
