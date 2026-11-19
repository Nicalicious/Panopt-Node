'use strict';
const byId = id => document.getElementById(id);
const displayNumber = value => { const parts = String(value).split('.'); return (parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, ',') + (parts[1] ? '.' + parts[1].replace(/0+$/, '') : '')).replace(/\.$/, ''); };
let refreshing = false, lastTip = '', lastBlockTime = 0;

async function get(path) {
  const response = await fetch(path, {signal: AbortSignal.timeout(8000), cache: 'no-store'});
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || 'Request failed');
  return data;
}
function cell(row, value) { const td = document.createElement('td'); td.textContent = value; row.append(td); return td; }
function updateNextBlock() {
  if (!lastBlockTime) { byId('next-block').textContent = 'Awaiting first block'; byId('hero-age').textContent = '—'; return; }
  const seconds = Math.max(0, Math.floor(Date.now() / 1000) - lastBlockTime);
  const elapsed = `${Math.floor(seconds / 60)}m ${String(seconds % 60).padStart(2, '0')}s`;
  byId('next-block').textContent = elapsed;
  byId('hero-age').textContent = elapsed;
}
function renderBlockPulse(blocks) {
  const pulse = byId('block-pulse');
  const recent = blocks.slice().sort((a, b) => a.height - b.height).slice(-19);
  if (recent.length < 2) { pulse.textContent = 'Waiting for more blocks…'; pulse.setAttribute('aria-label', 'Fewer than two blocks are available'); return; }
  const intervals = recent.slice(1).map((block, index) => ({
    height: block.height,
    seconds: Math.max(0, block.timestamp - recent[index].timestamp)
  }));
  const bars = intervals.map(({height, seconds}) => {
    const bar = document.createElement('span');
    bar.className = 'pulse-bar';
    bar.style.height = `${Math.max(10, Math.min(100, (seconds / 1800) * 100))}%`;
    bar.title = `Block ${height}: ${Math.floor(seconds / 60)}m ${String(seconds % 60).padStart(2, '0')}s since previous block`;
    return bar;
  });
  pulse.replaceChildren(...bars);
  pulse.setAttribute('aria-label', 'Time between the latest ' + intervals.length + ' blocks. Each bar shows the interval before that block, capped visually at 30 minutes.');
}
function renderBlocks(blocks) {
  renderBlockPulse(blocks);
  byId('blocks').replaceChildren(...blocks.slice().reverse().map(block => {
    const row = document.createElement('tr'), td = document.createElement('td'), button = document.createElement('button');
    button.textContent = block.height;
    button.setAttribute('aria-label', 'Inspect block ' + block.height);
    button.addEventListener('click', () => window.openExplorer('block', String(block.height)));
    td.append(button); row.append(td);
    const hash = cell(row, block.hash.slice(0, 16) + '…' + block.hash.slice(-8)); hash.title = block.hash;
    cell(row, (block.transactions || []).length);
    cell(row, new Date(block.timestamp * 1000).toISOString().replace('T', ' ').slice(0, 19));
    return row;
  }));
}
async function refresh() {
  if (refreshing) return; refreshing = true;
  try {
    const s = await get('/api/status');
    for (const [id, key] of Object.entries({height:'height', supply:'circulating', reward:'next_reward', peers:'peer_count', issued:'issued', burned:'burned', ceiling:'current_ceiling', difficulty:'next_difficulty_bits', 'mined-total':'mined_total', 'blocks-24h':'blocks_last_24h', 'mined-24h':'mined_last_24h'})) byId(id).textContent = displayNumber(s[key]);
    byId('mining').textContent = s.mining ? 'Active' : 'Stopped';
    byId('spacing').textContent = s.target_block_seconds + ' seconds';
    byId('network-name').textContent = s.network;
    byId('hero-height').textContent = displayNumber(s.height);
    byId('hero-nodes').textContent = displayNumber(Number(s.peer_count) + 1);
    byId('hero-supply').textContent = '≈' + Number(s.circulating).toLocaleString(undefined, {minimumFractionDigits: 2, maximumFractionDigits: 2});
    byId('hero-supply').title = 'Exact node-reported supply: ' + displayNumber(s.circulating) + ' PNPT';
    byId('hero-status').textContent = 'Development testnet live';
    document.querySelector('.live-console').classList.remove('is-stale');
    byId('pending-count').textContent = s.pending_transactions + ' pending';
    lastBlockTime = s.height ? s.last_block_timestamp : 0;
    updateNextBlock();
    if (s.tip_hash !== lastTip) {
      const blocks = await get('/api/blocks');
      renderBlocks(blocks); lastTip = s.tip_hash;
      window.refreshExplorerTransfers?.();
    }
    byId('connection').textContent = '● Live testnet · updated ' + new Date().toLocaleTimeString();
    byId('connection').className = 'connection live';
  } catch (error) {
    byId('hero-status').textContent = 'Node unavailable · data may be stale';
    document.querySelector('.live-console').classList.add('is-stale');
    byId('connection').textContent = 'Node unavailable · displayed values may be stale';
    byId('connection').className = 'connection stale';
  } finally { refreshing = false; }
}
refresh(); setInterval(refresh, 5000); setInterval(updateNextBlock, 1000);
