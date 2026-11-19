'use strict';

const explorerResult = document.getElementById('result');
const transferBody = document.getElementById('transactions');
let transferAddress = '';
let transferBefore = null;
let nextTransferBefore = -1;
let transferRequest = 0;

async function explorerGet(path) {
  const response = await fetch(path, {signal: AbortSignal.timeout(10000), cache: 'no-store'});
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || 'Explorer request failed');
  return data;
}

function explorerButton(label, kind, id) {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = 'explorer-link';
  button.textContent = label;
  button.title = id;
  button.addEventListener('click', () => openExplorer(kind, id));
  return button;
}

function detailRow(list, label, value, kind, id) {
  const term = document.createElement('dt');
  term.textContent = label;
  const description = document.createElement('dd');
  if (kind) description.append(explorerButton(String(value), kind, id));
  else description.textContent = String(value);
  list.append(term, description);
}

function renderExplorerDetail(found) {
  const title = document.createElement('h3');
  const list = document.createElement('dl');
  const data = found.data;
  if (found.kind === 'account') {
    title.textContent = 'Wallet on the development chain';
    detailRow(list, 'Public address', data.address);
    detailRow(list, 'Current balance', data.balance_pnpt + ' PNPT');
    detailRow(list, 'Confirmed transfers', data.confirmed_transfers);
    detailRow(list, 'Next transaction nonce', Number(data.nonce) + 1);
    const note = document.createElement('p');
    note.className = 'caption';
    note.textContent = 'Transfer history below shows confirmed sends and receipts. Mining rewards and genesis allocations affect balance but are not transfers. This transparent lab address is public; no wallet key is needed to look it up.';
    explorerResult.replaceChildren(title, list, note);
    setTransferAddress(data.address);
  } else if (found.kind === 'transaction') {
    title.textContent = 'Confirmed transfer';
    detailRow(list, 'Transaction ID', data.txid);
    detailRow(list, 'Block', data.block_height, 'block', String(data.block_height));
    detailRow(list, 'Confirmations', data.confirmations);
    detailRow(list, 'Time (UTC)', new Date(data.timestamp * 1000).toISOString());
    detailRow(list, 'From wallet', data.sender, 'wallet', data.sender);
    detailRow(list, 'To wallet', data.recipient, 'wallet', data.recipient);
    detailRow(list, 'Amount', data.amount_pnpt + ' PNPT');
    detailRow(list, 'Fee burned', data.fee_pnpt + ' PNPT');
    detailRow(list, 'Sender nonce', data.nonce);
    explorerResult.replaceChildren(title, list);
  } else {
    title.textContent = 'Block ' + data.height;
    detailRow(list, 'Block hash', data.hash);
    detailRow(list, 'Height', data.height);
    detailRow(list, 'Time (UTC)', new Date(data.timestamp * 1000).toISOString());
    if (data.miner) detailRow(list, 'Miner payout wallet', data.miner, 'wallet', data.miner);
    else detailRow(list, 'Miner payout wallet', 'Genesis block');
    detailRow(list, 'Transfers', (data.transactions || []).length);
    if (data.height > 0) detailRow(list, 'Previous block', data.prev_hash, 'block', String(data.height - 1));
    explorerResult.replaceChildren(title, list);
  }
}

async function openExplorer(kind, id, navigate = true) {
  const query = String(id).trim();
  if (!query) return;
  explorerResult.hidden = false;
  explorerResult.textContent = 'Searching the confirmed chain…';
  try {
    const found = await explorerGet('/api/explorer/lookup?q=' + encodeURIComponent(query));
    document.getElementById('query').value = query;
    renderExplorerDetail(found);
    if (navigate) {
      const pathKind = found.kind === 'account' ? 'wallet' : found.kind;
      const pathID = found.kind === 'block' ? String(found.data.height) : found.kind === 'account' ? found.data.address : found.data.txid;
      history.pushState(null, '', '/explorer/' + pathKind + '/' + encodeURIComponent(pathID));
    }
    document.getElementById('explorer').scrollIntoView({block: 'start'});
  } catch (error) {
    explorerResult.textContent = error.message;
  }
}
window.openExplorer = openExplorer;

function shortAddress(address) { return address.slice(0, 13) + '…' + address.slice(-6); }
function addTransferRow(tx) {
  const row = document.createElement('tr');
  const id = document.createElement('td');
  id.append(explorerButton(tx.txid.slice(0, 14) + '…', 'transaction', tx.txid));
  row.append(id);
  const height = document.createElement('td');
  height.append(explorerButton(String(tx.block_height), 'block', String(tx.block_height)));
  row.append(height);
  const amount = document.createElement('td');
  amount.textContent = tx.amount_pnpt;
  row.append(amount);
  for (const address of [tx.sender, tx.recipient]) {
    const cell = document.createElement('td');
    cell.append(explorerButton(shortAddress(address), 'wallet', address));
    row.append(cell);
  }
  return row;
}

async function loadExplorerTransfers(before = null) {
  const request = ++transferRequest;
  const params = new URLSearchParams();
  if (transferAddress) params.set('address', transferAddress);
  if (before !== null) params.set('before', String(before));
  const status = document.getElementById('transfer-page');
  status.textContent = 'Loading confirmed transfers…';
  try {
    const data = await explorerGet('/api/explorer/transfers?' + params);
    if (request !== transferRequest) return;
    transferBefore = before;
    nextTransferBefore = data.next_before;
    const rows = data.items.map(addTransferRow);
    if (rows.length === 0) {
      const row = document.createElement('tr');
      const cell = document.createElement('td');
      cell.colSpan = 5;
      cell.textContent = transferAddress ? 'No confirmed transfers for this wallet.' : 'No confirmed transfers on this development chain yet.';
      row.append(cell);
      rows.push(row);
    }
    transferBody.replaceChildren(...rows);
    status.textContent = transferAddress ? 'Confirmed transfers for ' + shortAddress(transferAddress) : 'Confirmed transfers across the chain';
    document.getElementById('transfer-older').disabled = nextTransferBefore < 0;
    document.getElementById('transfer-newest').disabled = before === null;
  } catch (error) {
    if (request === transferRequest) status.textContent = error.message;
  }
}
window.refreshExplorerTransfers = () => { if (transferBefore === null) loadExplorerTransfers(); };

function setTransferAddress(address) {
  transferAddress = address;
  document.getElementById('transfer-filter').value = address;
  loadExplorerTransfers();
}

document.getElementById('search-form').addEventListener('submit', event => {
  event.preventDefault();
  openExplorer('', document.getElementById('query').value);
});
document.getElementById('genesis-search').addEventListener('click', () => openExplorer('block', '0'));
document.getElementById('transfer-filter-form').addEventListener('submit', event => {
  event.preventDefault();
  setTransferAddress(document.getElementById('transfer-filter').value.trim());
});
document.getElementById('transfer-clear').addEventListener('click', () => setTransferAddress(''));
document.getElementById('transfer-older').addEventListener('click', () => {
  if (nextTransferBefore >= 0) loadExplorerTransfers(nextTransferBefore);
});
document.getElementById('transfer-newest').addEventListener('click', () => loadExplorerTransfers());
window.addEventListener('popstate', restoreExplorerRoute);

function restoreExplorerRoute() {
  const match = location.pathname.match(/^\/explorer\/(block|wallet|transaction)\/([^/]+)$/);
  if (match) openExplorer(match[1], decodeURIComponent(match[2]), false);
  else explorerResult.hidden = true;
}

loadExplorerTransfers();
restoreExplorerRoute();
