'use strict';
const byId = id => document.getElementById(id);
const validAddress = address => /^pnpt1[0-9a-fA-F]{40}$/.test(address);
let connected = false, polling = false, busy = false, addressDirty = false, settingsDirty = false;
let savedAddress = '', mining = false, previousHashes = null, previousTime = 0, balanceBusy = false;

async function request(path, method = 'GET', body, loginToken) {
  const headers = body ? {'Content-Type':'application/json'} : {};
  if (loginToken) headers.Authorization = 'Bearer ' + loginToken;
  const response = await fetch(path, {method, credentials:'same-origin', cache:'no-store', signal:AbortSignal.timeout(8000), headers, body:body ? JSON.stringify(body) : undefined});
  const data = response.status === 204 ? {} : await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(response.status === 401 ? 'Access expired or token incorrect. Connect again.' : data.error || `Request failed (${response.status}).`);
  return data;
}

function lock(message = '') {
  connected = false;
  byId('dashboard').hidden = true;
  byId('unlock-panel').hidden = false;
  byId('login-feedback').textContent = message;
  previousHashes = null;
}

function showStatus(status) {
  connected = true;
  byId('dashboard').hidden = false;
  byId('unlock-panel').hidden = true;
  mining = Boolean(status.mining);
  byId('mining').textContent = mining ? 'Active' : 'Stopped';
  byId('height').textContent = status.height;
  byId('mined').textContent = status.mined_total;
  byId('reward').textContent = status.next_reward;
  byId('daily').textContent = status.mined_last_24h;
  byId('difficulty').textContent = status.next_difficulty_bits;
  byId('found').textContent = status.miner_blocks_found;
  byId('peers').textContent = status.peer_count;
  const now = performance.now(), hashes = Number(status.miner_hashes_total);
  if (previousHashes !== null && now > previousTime && hashes >= previousHashes)
    byId('hashrate').textContent = ((hashes - previousHashes) * 1000 / (now - previousTime)).toFixed(1);
  previousHashes = hashes; previousTime = now;
  savedAddress = status.miner_address || '';
  byId('current-payout').textContent = savedAddress ? 'Currently saved: ' + savedAddress : 'No payout wallet saved yet.';
  updateWalletBalance();
  if (!addressDirty) byId('address').value = savedAddress;
  if (!settingsDirty) {
    byId('cpu').value = status.miner_cpu_percent;
    byId('auto-start').checked = status.miner_auto_start;
  }
  byId('cpu-value').textContent = byId('cpu').value + '%';
  byId('start').disabled = mining || busy;
  byId('stop').disabled = !mining || busy;
  byId('connection').textContent = '● Updated ' + new Date().toLocaleTimeString();
}

async function refresh() {
  if (polling || busy) return;
  polling = true;
  try { showStatus(await request('/api/status')); }
  catch (error) {
    if (error.message.startsWith('Access expired')) lock(error.message);
    else if (connected) byId('connection').textContent = 'Connection lost: ' + error.message;
  } finally { polling = false; }
}

byId('unlock-form').addEventListener('submit', async event => {
  event.preventDefault();
  const token = byId('token').value.trim();
  if (!token) return;
  byId('unlock').disabled = true;
  byId('login-feedback').textContent = '';
  try {
    await request('/admin/session', 'POST', {remember:byId('remember').checked}, token);
    byId('token').value = '';
    showStatus(await request('/api/status'));
  } catch (error) { lock(error.message); }
  finally { byId('unlock').disabled = false; }
});

byId('logout').addEventListener('click', async () => {
  try { await request('/admin/session', 'DELETE'); lock('This browser is locked.'); }
  catch (error) { byId('feedback').textContent = error.message; }
});

function payout() {
  const address = byId('address').value.trim();
  if (!validAddress(address)) {
    byId('address-feedback').textContent = 'Enter a public PNPT address (pnpt1 plus 40 hexadecimal characters).';
    byId('address').focus();
    return null;
  }
  byId('address-feedback').textContent = '';
  if (address !== savedAddress && !window.confirm('Send future rewards from this miner to ' + address + '? Check every character against your wallet.')) return null;
  return address;
}

async function control(action) {
  if (busy || !connected) return;
  let address;
  if (action !== 'stop') {
    address = payout();
    if (!address) return;
    if (mining && address !== savedAddress) {
      byId('feedback').textContent = 'Stop mining before changing the payout wallet.';
      return;
    }
  }
  busy = true;
  for (const id of ['save','start','stop']) byId(id).disabled = true;
  try {
    if (action === 'stop') {
      await request('/api/mining/stop', 'POST', {});
      byId('feedback').textContent = 'Mining is stopping. Your node stays online.';
    } else {
      await request('/api/mining/config', 'POST', {address, cpu_percent:Number(byId('cpu').value), auto_start:byId('auto-start').checked});
      addressDirty = settingsDirty = false;
      if (action === 'start') {
        await request('/api/mining/start', 'POST', {address});
        // The legacy start endpoint enables restart mining; preserve the UI choice.
        if (!byId('auto-start').checked)
          await request('/api/mining/config', 'POST', {address, cpu_percent:Number(byId('cpu').value), auto_start:false});
        byId('feedback').textContent = 'Mining started. Rewards found here go to the saved wallet.';
      } else byId('feedback').textContent = 'Settings saved on this node.';
    }
    showStatus(await request('/api/status'));
  } catch (error) { byId('feedback').textContent = error.message; }
  finally { busy = false; byId('save').disabled = false; byId('start').disabled = mining; byId('stop').disabled = !mining; }
}

byId('address').addEventListener('input', () => { addressDirty = true; byId('address-feedback').textContent = ''; });
byId('cpu').addEventListener('input', () => { settingsDirty = true; byId('cpu-value').textContent = byId('cpu').value + '%'; });
byId('auto-start').addEventListener('change', () => { settingsDirty = true; });
byId('save').addEventListener('click', () => control('save'));
byId('start').addEventListener('click', () => control('start'));
byId('stop').addEventListener('click', () => control('stop'));
refresh();
setInterval(refresh, 5000);

async function updateWalletBalance() {
  if (!savedAddress) { byId('payout-balance').textContent = 'No payout address saved.'; return; }
  if (balanceBusy) return;
  balanceBusy = true;
  const address = savedAddress;
  try {
    const account = await request('/api/account/' + encodeURIComponent(address));
    if (savedAddress === address) byId('payout-balance').textContent = account.balance + ' PNPT';
  } catch (_) { byId('payout-balance').textContent = 'Unavailable; check node connectivity.'; }
  finally { balanceBusy = false; }
}
byId('copy-address').addEventListener('click', async () => {
  if (!savedAddress) return;
  try { await navigator.clipboard.writeText(savedAddress); byId('address-feedback').textContent = 'Public address copied.'; }
  catch (_) { byId('address').focus(); byId('address').select(); byId('address-feedback').textContent = 'Select and copy the public address above.'; }
});
