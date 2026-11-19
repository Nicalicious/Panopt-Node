'use strict';
const expectedGenesis = '1fd55f75486c057e5fb21c1258c6a9c577814d20ebe7ec277820a192615d52ad';
const field = (id, value) => { document.getElementById(id).textContent = value; };
let busy = false;
async function refreshTransparency() {
  if (busy) return;
  busy = true;
  try {
    const response = await fetch('/api/status', {signal: AbortSignal.timeout(8000), cache: 'no-store'});
    if (!response.ok) throw new Error('Status request failed');
    const status = await response.json();
    field('network-id', status.network);
    field('chain-height', String(status.height));
    field('issued-total', status.issued);
    field('next-difficulty', String(status.next_difficulty_bits));
    field('live-genesis', status.genesis_hash);
    field('founder-allocation', status.founder_allocation + ' PNPT');
    field('mined-total', status.mined_total + ' PNPT');
    field('burned-total', status.burned + ' PNPT');
    field('issuance-cap', status.initial_ceiling + ' PNPT');
    field('target-interval', status.target_block_seconds + ' seconds (experimental)');
    const matches = status.network === 'panopt-testnet-v4' && status.genesis_hash === expectedGenesis;
    field('genesis-check', matches ? 'Matches the published v4 identity' : 'Mismatch — investigate before trusting this node');
    field('live-state', (matches ? '● Live testnet' : '● Identity mismatch') + ' · updated ' + new Date().toLocaleTimeString());
    document.getElementById('live-state').className = matches ? 'connection live' : 'connection stale';
  } catch (_) {
    field('live-state', 'Node unavailable · displayed values may be stale');
    document.getElementById('live-state').className = 'connection stale';
  } finally { busy = false; }
}
refreshTransparency();
setInterval(refreshTransparency, 5000);
