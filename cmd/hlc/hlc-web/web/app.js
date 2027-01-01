const i18n = {
  ru: {
    friends: "Друзья",
    addFriendBtn: "[+ Добавить друга]",
    delFriendBtn: "[- Удалить друга]",
    fileBtn: "[Файл]",
    noChat: "Нет выбранного чата",
    chatWith: "Чат с: ",
    online: "● онлайн",
    offline: "○ офлайн",
    you: "Вы",
    fileLabel: "Файл",
    clickDownload: " (клик — скачать)",
    emptyFriends: "Список друзей пуст.\nНажмите [+ Добавить друга] в левой панели.",
    emptyChat: "Защищённый канал с {name} установлен.\nНапишите первое сообщение...",
    placeholderMsg: "Сообщение... (Shift+Enter — новая строка)",
    shortcuts: "[Alt+K] ключ\n[Alt+F] файл\n[Alt+G] загрузки\n[Alt+H] сервисы\n[Alt+N] сеть\n[Alt+D] журнал\n[Alt+Q] о программе\n[Alt+L] язык: RU",
    modalAddFriend: "Новый собеседник",
    modalKey: "Публичный ключ: ",
    modalNetwork: "Сеть и соединения",
    modalServices: "Локальные сервисы Hidden Lake",
    modalDownloads: "Загрузки файлов (HLS=filesharer)",
    modalLogs: "Журнал событий (в памяти)",
    modalAbout: "О приложении",
    copyBtn: "[ Копировать ]",
    copied: "✓ Скопировано!",
    clearBtn: "[ Очистить ]",
    addConnPlaceholder: "proto://connection (например tcp://127.0.0.1:9571)",
    saveBtn: "[ Добавить ]",
    confirmDelFriend: "Удалить друга {name}?",
    confirmDelConn: "Удалить соединение {addr} из списка подключений?",
    modalConfirmTitle: "Подтверждение удаления",
    btnConfirmYes: "[ Да, удалить ]",
    btnConfirmNo: "[ Отмена ]",
    noDownloads: "Активных процессов скачивания нет.\nКликните по файлу в чате, чтобы скачать."
  },
  en: {
    friends: "Friends",
    addFriendBtn: "[+ Add friend]",
    delFriendBtn: "[- Delete friend]",
    fileBtn: "[File]",
    noChat: "No chat selected",
    chatWith: "Chat with: ",
    online: "● online",
    offline: "○ offline",
    you: "You",
    fileLabel: "File",
    clickDownload: " (click to download)",
    emptyFriends: "Friends list is empty.\nClick [+ Add friend] in the left sidebar.",
    emptyChat: "Encrypted channel with {name} established.\nSend your first message...",
    placeholderMsg: "Message... (Shift+Enter — new line)",
    shortcuts: "[Alt+K] key\n[Alt+F] file\n[Alt+G] downloads\n[Alt+H] services\n[Alt+N] network\n[Alt+D] logs\n[Alt+Q] about\n[Alt+L] lang: EN",
    modalAddFriend: "New Contact",
    modalKey: "Participant key: ",
    modalNetwork: "Network & Connections",
    modalServices: "Local Hidden Lake Services",
    modalDownloads: "File Downloads (HLS=filesharer)",
    modalLogs: "Event Log (in memory)",
    modalAbout: "About Application",
    copyBtn: "[ Copy ]",
    copied: "✓ Copied!",
    clearBtn: "[ Clear ]",
    addConnPlaceholder: "proto://connection (e.g. tcp://127.0.0.1:9571)",
    saveBtn: "[ Add ]",
    confirmDelFriend: "Delete friend {name}?",
    confirmDelConn: "Remove connection {addr} from the connection list?",
    modalConfirmTitle: "Confirm Deletion",
    btnConfirmYes: "[ Yes, delete ]",
    btnConfirmNo: "[ Cancel ]",
    noDownloads: "No active download processes.\nClick a file message in chat to download."
  }
};

const state = {
  lang: 'ru',
  friends: [],
  selectedAlias: null,
  histories: {},
  services: [],
  networkKey: '',
  connections: [],
  procs: [],
  logs: [],
  appVersion: '',
  hiddenLakeVersion: '',
  activeModal: null
};

const t = (key) => i18n[state.lang][key] || key;

function toggleLang() {
  state.lang = state.lang === 'ru' ? 'en' : 'ru';
  document.getElementById('badgeLang').textContent = state.lang === 'ru' ? '[RU]' : '[EN]';
  applyTranslations();
  renderFriends();
  renderHeader();
  renderMessages();
}

function applyTranslations() {
  document.querySelectorAll('[data-i18n]').forEach(el => {
    el.textContent = t(el.getAttribute('data-i18n'));
  });
  document.getElementById('msgInput').placeholder = t('placeholderMsg');
  document.getElementById('shortcutsHelp').textContent = t('shortcuts');
}

async function api(url, opts = {}) {
  const res = await fetch(url, opts);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || res.statusText);
  return data;
}

async function loadStatus() {
  try {
    const data = await api('/api/status');
    state.networkKey = data.networkKey || '';
    state.services = data.services || [];
    state.appVersion = data.appVersion || '';
    state.hiddenLakeVersion = data.hiddenLakeVersion || '';
    renderBadges();
  } catch (e) {}
}

async function loadConnections() {
  try {
    state.connections = await api('/api/connections');
    renderBadges();
    if (state.activeModal === 'network') renderNetworkBody();
  } catch (e) {}
}

async function loadFriends() {
  try {
    state.friends = await api('/api/friends');
    if (!state.selectedAlias && state.friends.length > 0) {
      await selectFriend(state.friends[0].alias);
    } else if (state.selectedAlias && !state.friends.some(f => f.alias === state.selectedAlias)) {
      state.selectedAlias = state.friends.length ? state.friends[0].alias : null;
      if (state.selectedAlias) await selectFriend(state.selectedAlias);
    }
    renderFriends();
    renderHeader();
    renderMessages();
  } catch (e) {}
}

async function selectFriend(alias) {
  state.selectedAlias = alias;
  const f = state.friends.find(x => x.alias === alias);
  if (f) f.unread = false;
  renderFriends();
  renderHeader();
  try {
    state.histories[alias] = await api('/api/messages?alias=' + encodeURIComponent(alias));
  } catch (e) {
    state.histories[alias] = [];
  }
  renderMessages();
}

async function sendMessage() {
  const input = document.getElementById('msgInput');
  const text = input.value.trim();
  if (!text || !state.selectedAlias) return;
  input.value = '';
  try {
    const sentMsg = await api('/api/messages', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ alias: state.selectedAlias, text })
    });
    state.histories[state.selectedAlias] = state.histories[state.selectedAlias] || [];
    state.histories[state.selectedAlias].push(sentMsg);
    renderMessages();
  } catch (e) {
    alert(e.message);
  }
}

function openFilePicker() {
  if (state.selectedAlias) document.getElementById('hiddenFileInput').click();
}

async function uploadSelectedFile(inputEl) {
  if (!inputEl.files.length || !state.selectedAlias) return;
  const fd = new FormData();
  fd.append('alias', state.selectedAlias);
  fd.append('file', inputEl.files[0]);
  inputEl.value = '';
  try {
    const msg = await api('/api/files/upload', { method: 'POST', body: fd });
    state.histories[state.selectedAlias] = state.histories[state.selectedAlias] || [];
    state.histories[state.selectedAlias].push(msg);
    renderMessages();
  } catch (e) {
    alert(e.message);
  }
}

async function downloadFile(fileName, isOwn) {
  if (!state.selectedAlias) return;
  try {
    const res = await api('/api/files/download', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ alias: state.selectedAlias, fileName, isOwn })
    });
    if (res.downloading) {
      openDownloadsModal();
    } else {
      window.location.href = '/api/files/save?name=' + encodeURIComponent(res.cleanName);
    }
  } catch (e) {
    alert(e.message);
  }
}

function escapeHTML(str) {
  const div = document.createElement('div');
  div.textContent = String(str);
  return div.innerHTML;
}

function appendTextWithLinks(container, text) {
  const urlRegex = /(https?:\/\/[^\s"'<>]+)/g;
  let lastIndex = 0;
  let match;

  while ((match = urlRegex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      container.appendChild(document.createTextNode(text.slice(lastIndex, match.index)));
    }
    const rawUrl = match[0];
    try {
      const parsed = new URL(rawUrl);
      if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
        const a = document.createElement('a');
        a.className = 'msg-link';
        a.href = parsed.href;
        a.target = '_blank';
        a.rel = 'noopener noreferrer';
        a.textContent = rawUrl;
        container.appendChild(a);
      } else {
        container.appendChild(document.createTextNode(rawUrl));
      }
    } catch (_) {
      container.appendChild(document.createTextNode(rawUrl));
    }
    lastIndex = urlRegex.lastIndex;
  }

  if (lastIndex < text.length) {
    container.appendChild(document.createTextNode(text.slice(lastIndex)));
  }
}

function renderFriends() {
  const el = document.getElementById('friendsList');
  const delBtn = document.getElementById('delFriendBtn');
  el.innerHTML = '';
  if (state.friends.length === 0) {
    delBtn.style.display = 'none';
    el.innerHTML = '<div style="color:var(--charcoal)">' + (state.lang === 'ru' ? '  (пусто)' : '  (empty)') + '</div>';
    return;
  }
  delBtn.style.display = 'block';
  state.friends.forEach(f => {
    const div = document.createElement('div');
    div.className = 'friend-item' + (f.alias === state.selectedAlias ? ' selected' : '') + (f.unread ? ' unread' : '');
    const dot = f.online ? '●' : '○';
    const prefix = f.alias === state.selectedAlias ? '▸ ' : '  ';
    const star = f.unread ? ' *' : '';
    div.textContent = prefix + dot + ' ' + f.alias + star;
    div.onclick = () => selectFriend(f.alias);
    el.appendChild(div);
  });
}

function renderHeader() {
  const titleEl = document.getElementById('chatHeaderTitle');
  const f = state.friends.find(x => x.alias === state.selectedAlias);
  titleEl.textContent = f ? (t('chatWith') + f.alias + ' [' + (f.online ? t('online') : t('offline')) + ']') : t('noChat');
}

function renderBadges() {
  const nk = state.networkKey.trim() || '<nil>';
  const bullet = state.connections.length > 0 ? '● ' : '○ ';
  const netBadge = document.getElementById('badgeNetwork');
  netBadge.textContent = bullet + nk + ' [Alt+N]';
  netBadge.className = 'badge' + (state.connections.length === 0 ? ' offline' : '');

  const connected = state.services.filter(s => s.connected).length;
  document.getElementById('badgeServices').textContent = '[HL ' + connected + '/' + (state.services.length || 4) + ']';

  const activeDl = state.procs.filter(p => !p.finished).length;
  const dlBadge = document.getElementById('badgeDownloads');
  dlBadge.textContent = activeDl > 0 ? '[↓ ' + activeDl + ']' : '[↓]';
  dlBadge.className = 'badge' + (activeDl > 0 ? ' highlight' : '');
}

function renderMessages() {
  const box = document.getElementById('messagesBox');
  box.innerHTML = '';
  if (!state.selectedAlias) {
    box.innerHTML = '<div class="empty-hint">' + escapeHTML(t('emptyFriends')) + '</div>';
    return;
  }
  const msgs = state.histories[state.selectedAlias] || [];
  if (msgs.length === 0) {
    box.innerHTML = '<div class="empty-hint">' + escapeHTML(t('emptyChat').replace('{name}', state.selectedAlias)) + '</div>';
    return;
  }
  msgs.forEach(m => {
    const row = document.createElement('div');
    row.className = 'msg-row';
    const arrow = m.isOwn ? '↖' : '↙';
    const senderName = m.isOwn ? t('you') : m.sender;
    const senderCls = m.isOwn ? 'msg-sender-own' : 'msg-sender-peer';
    if (m.isFile) {
      const displayName = m.fileName.replace(/\.[^.]{16}$/, '');
      const sizePart = m.fileSize ? (' | ' + m.fileSize) : '';
      const fileLabel = '[' + t('fileLabel') + ': ' + displayName + sizePart + t('clickDownload') + ']';
      row.innerHTML = '<span class="msg-meta">[' + escapeHTML(m.timestamp) + ' ' + arrow + '] </span>' +
        '<span class="' + senderCls + '">' + escapeHTML(senderName) + ': </span>' +
        '<span class="msg-file">' + escapeHTML(fileLabel) + '</span>';
      row.querySelector('.msg-file').onclick = () => downloadFile(m.fileName, m.isOwn);
    } else {
      const metaSpan = document.createElement('span');
      metaSpan.className = 'msg-meta';
      metaSpan.textContent = '[' + m.timestamp + ' ' + arrow + '] ';

      const senderSpan = document.createElement('span');
      senderSpan.className = senderCls;
      senderSpan.textContent = senderName + ': ';

      const textSpan = document.createElement('span');
      appendTextWithLinks(textSpan, m.text);

      row.append(metaSpan, senderSpan, textSpan);
    }
    box.appendChild(row);
  });
  box.scrollTop = box.scrollHeight;
}

function openModal(type) {
  state.activeModal = type;
  const title = document.getElementById('modalTitle');
  const body = document.getElementById('modalBody');
  const footer = document.getElementById('modalFooter');
  body.innerHTML = '';
  footer.innerHTML = '';
  document.getElementById('modalBackdrop').classList.add('open');

  if (type === 'addFriend') {
    title.textContent = t('modalAddFriend');
    body.innerHTML = '<input class="modal-input" id="newFriendName" placeholder="Name"><input class="modal-input" id="newFriendKey" placeholder="Participant Key"><div class="err-text" id="addFriendErr"></div>';
    const saveBtn = document.createElement('button');
    saveBtn.className = 'btn-action';
    saveBtn.textContent = t('saveBtn');
    saveBtn.addEventListener('click', submitAddFriend);
    footer.append(document.createElement('span'), saveBtn);
  } else if (type === 'key') {
    const f = state.friends.find(x => x.alias === state.selectedAlias);
    if (!f) return closeModal();
    title.textContent = t('modalKey') + f.alias + ' (' + f.key.length + ')';
    body.innerHTML = '<div class="key-box">' + escapeHTML(f.key) + '</div>';
    footer.innerHTML = '<button class="btn-action" id="copyKeyBtn">' + t('copyBtn') + '</button><span id="copyStatus"></span>';
    document.getElementById('copyKeyBtn').onclick = () => {
      navigator.clipboard.writeText(f.key);
      document.getElementById('copyStatus').textContent = t('copied');
    };
  } else if (type === 'services') {
    title.textContent = t('modalServices');
    state.services.forEach(s => {
      const row = document.createElement('div');
      row.className = 'list-row';
      row.textContent = s.name + ' (' + s.endpoint + ') — ' + (s.connected ? '● connected' : '○ disconnected');
      body.appendChild(row);
    });
  } else if (type === 'about') {
    title.textContent = t('modalAbout');
    body.innerHTML = '<div class="list-row"><span>HLC-Web:</span><b>' + escapeHTML(state.appVersion) + '</b></div>' +
      '<div class="list-row"><span>Hidden Lake:</span><b>' + escapeHTML(state.hiddenLakeVersion) + '</b></div>';
  }
}

function openKeyModal() { if (state.selectedAlias) openModal('key'); }

async function openNetworkModal() {
  openModal('network');
  document.getElementById('modalTitle').textContent = t('modalNetwork');
  await loadConnections();
}

function renderNetworkBody() {
  const body = document.getElementById('modalBody');
  const footer = document.getElementById('modalFooter');
  body.innerHTML = '';
  footer.innerHTML = '';
  state.connections.forEach(addr => {
    const row = document.createElement('div');
    row.className = 'list-row';
    row.innerHTML = '<span>' + escapeHTML(addr) + '</span><button class="btn-del">✕</button>';
    row.querySelector('.btn-del').onclick = () => deleteConnection(addr);
    body.appendChild(row);
  });
  body.insertAdjacentHTML('beforeend', '<input class="modal-input" id="newConnInput" placeholder="' + t('addConnPlaceholder') + '"><div class="err-text" id="connErr"></div>');
  const addConnBtn = document.createElement('button');
  addConnBtn.className = 'btn-action';
  addConnBtn.textContent = t('saveBtn');
  addConnBtn.addEventListener('click', addConnection);
  footer.append(document.createElement('span'), addConnBtn);
}

async function openDownloadsModal() {
  openModal('downloads');
  document.getElementById('modalTitle').textContent = t('modalDownloads');
  await refreshProcs();
}

async function refreshProcs() {
  try {
    state.procs = await api('/api/procs');
    renderBadges();
    if (state.activeModal !== 'downloads') return;
    const body = document.getElementById('modalBody');
    body.innerHTML = '';
    if (state.procs.length === 0) {
      body.innerHTML = '<div class="empty-hint">' + escapeHTML(t('noDownloads')) + '</div>';
      return;
    }
    state.procs.forEach(p => {
      const pct = p.fileSize > 0 ? Math.min(100, Math.floor((p.download * 100) / p.fileSize)) : 0;
      const row = document.createElement('div');
      row.className = 'list-row';
      row.style.flexDirection = 'column';
      row.style.alignItems = 'stretch';
      row.innerHTML = '<div style="display:flex;justify-content:space-between"><b>' + escapeHTML(p.fileName) + '</b><button class="btn-del">✕</button></div>' +
        '<div class="progress-bar"><div class="progress-fill" style="width:' + pct + '%"></div></div>' +
        '<div style="font-size:12px;color:var(--neutral-gray)">' + pct + '% (' + p.download + ' / ' + p.fileSize + ' B)</div>';
      row.querySelector('.btn-del').onclick = () => cancelProc(p.alias, p.fileName);
      body.appendChild(row);
    });
  } catch (e) {}
}

async function openLogsModal() {
  openModal('logs');
  document.getElementById('modalTitle').textContent = t('modalLogs');
  document.getElementById('modalBody').innerHTML = '<div class="log-box" id="logBoxContent"></div>';
  const clearBtn = document.createElement('button');
  clearBtn.className = 'btn-action';
  clearBtn.textContent = t('clearBtn');
  clearBtn.addEventListener('click', clearLogs);
  document.getElementById('modalFooter').appendChild(clearBtn);
  state.logs = await api('/api/logs');
  renderLogsList();
}

function renderLogsList() {
  const el = document.getElementById('logBoxContent');
  if (!el) return;
  el.innerHTML = state.logs.map(l => '<div><span style="color:var(--charcoal)">' + escapeHTML(l.time) + '</span> <b>' + escapeHTML(l.level) + '</b> ' + escapeHTML(l.msg) + '</div>').join('');
  el.scrollTop = el.scrollHeight;
}

function closeModal() {
  state.activeModal = null;
  document.getElementById('modalBackdrop').classList.remove('open');
}

function openConfirmModal(questionText, onConfirm, onCancel) {
  state.activeModal = 'confirm';
  const title = document.getElementById('modalTitle');
  const body = document.getElementById('modalBody');
  const footer = document.getElementById('modalFooter');
  body.innerHTML = '';
  footer.innerHTML = '';
  document.getElementById('modalBackdrop').classList.add('open');

  title.textContent = t('modalConfirmTitle');

  const p = document.createElement('div');
  p.style.whiteSpace = 'pre-line';
  p.textContent = questionText;
  body.appendChild(p);

  const yesBtn = document.createElement('button');
  yesBtn.className = 'btn-action';
  yesBtn.style.borderColor = 'var(--pure-white)';
  yesBtn.style.color = 'var(--pure-white)';
  yesBtn.textContent = t('btnConfirmYes');
  yesBtn.addEventListener('click', async () => {
    closeModal();
    await onConfirm();
  });

  const noBtn = document.createElement('button');
  noBtn.className = 'btn-action';
  noBtn.textContent = t('btnConfirmNo');
  noBtn.addEventListener('click', () => {
    closeModal();
    if (onCancel) onCancel();
  });

  footer.append(yesBtn, noBtn);
}

async function submitAddFriend() {
  const alias = document.getElementById('newFriendName').value.trim();
  const key = document.getElementById('newFriendKey').value.trim();
  try {
    await api('/api/friends', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ alias, key }) });
    closeModal();
    await loadFriends();
    await selectFriend(alias);
  } catch (e) {
    document.getElementById('addFriendErr').textContent = e.message;
  }
}

async function deleteSelectedFriend() {
  if (!state.selectedAlias) return;
  const aliasToDelete = state.selectedAlias;
  openConfirmModal(
    t('confirmDelFriend').replace('{name}', aliasToDelete),
    async () => {
      await api('/api/friends?alias=' + encodeURIComponent(aliasToDelete), { method: 'DELETE' });
      state.selectedAlias = null;
      await loadFriends();
    }
  );
}
async function addConnection() {
const address = document.getElementById('newConnInput').value.trim();
if (!address) return;
try {
await api('/api/connections', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ address }) });
await loadConnections();
} catch (e) {
document.getElementById('connErr').textContent = e.message;
}
}
async function deleteConnection(address) {
  openConfirmModal(
    t('confirmDelConn').replace('{addr}', address),
    async () => {
      await api('/api/connections?address=' + encodeURIComponent(address), { method: 'DELETE' });
      await openNetworkModal();
    },
    () => {
      openNetworkModal();
    }
  );
}
async function cancelProc(alias, fileName) {
await api('/api/procs?alias=' + encodeURIComponent(alias) + '&fileName=' + encodeURIComponent(fileName), { method: 'DELETE' });
await refreshProcs();
}
async function clearLogs() {
await api('/api/logs', { method: 'DELETE' });
state.logs = await api('/api/logs');
renderLogsList();
}
function initSSE() {
const es = new EventSource('/api/events');
es.onmessage = (ev) => {
const data = JSON.parse(ev.data);
if (data.type === 'services') {
state.networkKey = data.payload.networkKey || '';
state.services = data.payload.services || [];
renderBadges();
} else if (data.type === 'message') {
const { alias, message } = data.payload;
state.histories[alias] = state.histories[alias] || [];
state.histories[alias].push(message);
const f = state.friends.find(x => x.alias === alias);
if (f) {
f.online = true;
if (state.selectedAlias !== alias) f.unread = true;
}
renderFriends();
renderHeader();
if (state.selectedAlias === alias) renderMessages();
} else if (data.type === 'friends_updated') {
loadFriends();
} else if (data.type === 'log') {
state.logs.push(data.payload);
if (state.activeModal === 'logs') renderLogsList();
}
};
}
document.getElementById('msgInput').addEventListener('keydown', (e) => {
if (e.key === 'Enter' && !e.shiftKey) {
e.preventDefault();
sendMessage();
}
});
document.addEventListener('keydown', (e) => {
if (e.key === 'Escape' && state.activeModal) return closeModal();
if (!e.altKey) return;
switch (e.key.toLowerCase()) {
case 'l': e.preventDefault(); toggleLang(); break;
case 'n': e.preventDefault(); state.activeModal === 'network' ? closeModal() : openNetworkModal(); break;
case 'h': e.preventDefault(); state.activeModal === 'services' ? closeModal() : openModal('services'); break;
case 'g': e.preventDefault(); state.activeModal === 'downloads' ? closeModal() : openDownloadsModal(); break;
case 'd': e.preventDefault(); state.activeModal === 'logs' ? closeModal() : openLogsModal(); break;
case 'q': e.preventDefault(); state.activeModal === 'about' ? closeModal() : openModal('about'); break;
case 'k': e.preventDefault(); state.activeModal === 'key' ? closeModal() : openKeyModal(); break;
case 'f': e.preventDefault(); openFilePicker(); break;
}
});
applyTranslations();
loadStatus();
loadConnections();
loadFriends();
refreshProcs();
initSSE();
setInterval(refreshProcs, 3000);

// --- Привязка всех статических кнопок (для работы со строгим CSP) ---
document.getElementById('btnRefreshFriends').addEventListener('click', loadFriends);
document.getElementById('btnAddFriend').addEventListener('click', () => openModal('addFriend'));
document.getElementById('delFriendBtn').addEventListener('click', deleteSelectedFriend);

document.getElementById('chatHeaderTitle').addEventListener('click', openKeyModal);
document.getElementById('badgeNetwork').addEventListener('click', openNetworkModal);
document.getElementById('badgeServices').addEventListener('click', () => openModal('services'));
document.getElementById('badgeDownloads').addEventListener('click', openDownloadsModal);
document.getElementById('badgeLogs').addEventListener('click', openLogsModal);
document.getElementById('badgeAbout').addEventListener('click', () => openModal('about'));
document.getElementById('badgeLang').addEventListener('click', toggleLang);

document.getElementById('btnFile').addEventListener('click', openFilePicker);
document.getElementById('btnSend').addEventListener('click', sendMessage);
document.getElementById('hiddenFileInput').addEventListener('change', (e) => uploadSelectedFile(e.target));

document.getElementById('btnCloseModal').addEventListener('click', closeModal);
document.getElementById('modalBackdrop').addEventListener('click', (e) => {
  if (e.target === e.currentTarget) closeModal();
});
