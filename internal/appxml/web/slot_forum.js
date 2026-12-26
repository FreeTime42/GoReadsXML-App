window.AppStore.forum = { grab: {}, db: {}, queue: [], consoleRunning: false, lastErr: '', initialCleared: false, overHourClicks: 0 };
let forumPollTimer = null;

function getRequiredOverHourClicks(estSec) {
  if (estSec <= 3600) return 1;
  return 6 + Math.floor((estSec - 3600) / 600);
}

function formatForumQueueLabel(q) {
  if (!Array.isArray(q) || q.length === 0) return 'Очередь: пусто (текущая вкладка)';
  const names = q.slice(0, 2).map(it => (it.branch || '').split(' > ').pop() + ' (#' + it.forum_id + ')');
  const tail = q.length > 2 ? (' +' + (q.length - 2)) : '';
  return 'Очередь (' + q.length + '): ' + names.join(', ') + tail;
}

function getSelectedForumKeysCount() {
  const sel = (window.AppStore.xmlIndex && window.AppStore.xmlIndex.selected) || {};
  return Object.keys(sel).filter(k => sel[k]).length;
}

function getForumEstSeconds(q) {
  let totalPages = 0;
  if (Array.isArray(q) && q.length > 0) {
    q.forEach(it => {
      const c = Number(it.count) || 0;
      if (c > 0) totalPages += Math.ceil(c / 50);
    });
  } else {
    const idx = window.AppStore.xmlIndex || {};
    const sel = idx.selected || {};
    const cats = idx.categories || [];
    cats.forEach(c => {
      const k = (c.path || []).join(' > ');
      const cnt = Number(c.count) || 0;
      if (sel[k] && cnt > 0) totalPages += Math.ceil(cnt / 50);
    });
  }
  return totalPages * 3;
}

function formatForumEstMinutesLabel(sec) {
  if (sec <= 0) return '0с';
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = sec % 60;
  const parts = [];
  if (h > 0) parts.push(h + 'ч');
  if (m > 0 || h > 0) parts.push(m + 'м');
  parts.push(s + 'с');
  return parts.join(' ');
}

function renderForumSlots() {
  const f = window.AppStore.forum || {};
  const g = f.grab || {};
  const db = f.db || {};
  const q = f.queue || [];
  const hasPages = (g.pages_count || 0) > 0;
  const run = !!f.consoleRunning;
  const selCount = getSelectedForumKeysCount();
  const hasSel = q.length > 0 || selCount > 0;
  const activeCount = q.length > 0 ? q.length : selCount;
  const qDesc = formatForumQueueLabel(q);
      const estSec = getForumEstSeconds(q);
  const estLbl = formatForumEstMinutesLabel(estSec);
  const overHour = !run && estSec > 3600;
  const reqClicks = getRequiredOverHourClicks(estSec);
  if (!overHour) f.overHourClicks = 0;
  const clickCnt = overHour ? (Number(f.overHourClicks) || 0) : 0;
  const overLbl = clickCnt > 0 ? ('Превышено время 1 час (' + clickCnt + '/' + reqClicks + ')') : 'Превышено время 1 час';

  const onSlot5Click = () => {
    const curEst = getForumEstSeconds(window.AppStore.forum.queue || []);
    if (curEst > 3600) {
      const req = getRequiredOverHourClicks(curEst);
      const next = (Number(window.AppStore.forum.overHourClicks) || 0) + 1;
      window.AppStore.forum.overHourClicks = next;
      if (next < req) {
        renderForumSlots();
        return;
      }
      window.AppStore.forum.overHourClicks = 0;
    }
    openForumConsole();
  };

              const meta = f.meta || {};
  const pendingFiles = meta.touched_files ? Object.keys(meta.touched_files).length : 0;
  const liveAdd = Number(meta.live_added) || 0;
  const liveUpd = Number(meta.live_updated) || 0;
  const liveTxt = pendingFiles > 0
    ? ('Стр.: ' + pendingFiles + ' | +' + liveAdd + ' нов. / ~' + liveUpd + ' обн.')
    : 'A/←, D/→, S/↓, W/↑...';
  const metaStat = meta.pending_sync
    ? ('Сверка (' + pendingFiles + ' стр.): +' + liveAdd + ' нов. / ~' + liveUpd + ' обн.')
    : (meta.last_summary_msg || '');
  const slot5Value = f.lastErr || (run
    ? liveTxt
    : (metaStat || (hasSel ? ('В очереди: ' + activeCount) : 'текущая вкладка')));
  const slot5Updated = meta.last_sync_at ? meta.last_sync_at : (hasSel ? (activeCount + ' выбрано') : '-');
            if (false) renderSlotCard(resolveModuleSlot('forum', 4), {
    state: overHour ? 'red' : ((run || hasSel) ? 'orange' : 'green'),
    btnId: 'btn-forum-paste',
    btnLbl: run ? '⏳ Консоль открыта' : (overHour ? overLbl : (hasSel ? ('Скачать выбранное (' + activeCount + ')') : 'Скачать с форума')),
    enabled: !run,
    onMain: onSlot5Click,
    extraBtn: hasSel ? { id: 'btn-forum-stub', lbl: estLbl, bg: overHour ? '#450a0a' : '#1e293b', disabled: true, flex: '1' } : null,
    updatedAt: slot5Updated,
    value: slot5Value,
    resetId: hasSel && !run ? 'btn-forum-queue-reset' : '',
    onReset: clearForumAutoQueue,
    desc: qDesc,
    footerBtn2: { id: 'btn-forum-sort', html: (typeof buildForumSortSelectHTML === 'function' ? buildForumSortSelectHTML() : '') },
    footerBtn: { id: 'btn-forum-folder', lbl: 'Папка', onClick: () => fetch('/api/xml/archive/open?target=textdata', { method: 'POST' }) }
  });

    if (false) renderSlotCard(resolveModuleSlot('forum_cards', 5), {
    state: db.ready ? 'green' : (hasPages ? 'orange' : 'red'),
    btnId: 'btn-forum-build',
    btnLbl: db.ready ? '✔ Карточки собраны' : 'Собрать карточки',
    enabled: hasPages && !run,
    onMain: buildForumDB,
    updatedAt: db.ready ? (db.updated_at || '-') : '-',
    value: db.ready ? ((db.count || 0).toLocaleString('ru-RU') + ' карт. / ' + (db.files || 0) + ' ф. (' + (db.size_mb || 0) + ' МБ)') : 'нет',
    resetId: db.ready ? 'btn-forum-reset' : '',
    onReset: resetForumDB,
    desc: db.error || '',
    footerBtn: { id: 'btn-forum-db-folder', lbl: 'Папка', onClick: () => fetch('/api/forum/cards/open', { method: 'POST' }) }
  });
}

function clearForumAutoQueue() {
  if (window.AppStore.xmlIndex) window.AppStore.xmlIndex.selected = {};
  window.AppStore.forum.queue = [];
  if (typeof renderXMLTab === 'function') renderXMLTab();
  if (typeof renderXMLInfoSlot === 'function') renderXMLInfoSlot();
  syncForumAutoQueue();
}

function syncForumAutoQueue() {
  const sel = (window.AppStore.xmlIndex && window.AppStore.xmlIndex.selected) || {};
  const targets = Object.keys(sel).filter(k => sel[k]).map(k => k.split(' > '));
  const sm = typeof getForumSortMode === 'function' ? getForumSortMode() : { sort: '2', order: '' };
  fetch('/api/forum/queue', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ targets, sort: sm.sort || '', order: sm.order || '' })
  })
    .then(r => r.json())
    .then(d => { window.AppStore.forum.queue = d.items || []; renderForumSlots(); })
    .catch(() => renderForumSlots());
}

function loadForumStatus() {
  const wasRunning = !!(window.AppStore.forum && window.AppStore.forum.consoleRunning);
  fetch('/api/forum/status')
    .then(r => r.json())
    .then(d => {
      const nowRunning = !!d.console_running;
            window.AppStore.forum.grab = d.grab || {};
      window.AppStore.forum.db = d.db || {};
      window.AppStore.forum.meta = d.meta || {};
      window.AppStore.forum.consoleRunning = nowRunning;

            if (!window.AppStore.forum.initialCleared) {
        window.AppStore.forum.initialCleared = true;
        clearForumAutoQueue();
      } else if (wasRunning && !nowRunning) {
        clearForumAutoQueue();
        if (typeof loadXMLIndexState === 'function') loadXMLIndexState();
      } else {
        window.AppStore.forum.queue = d.queue || [];
        renderForumSlots();
      }

      if (nowRunning) {
        if (!forumPollTimer) forumPollTimer = setInterval(loadForumStatus, 1000);
      } else if (forumPollTimer) {
        clearInterval(forumPollTimer);
        forumPollTimer = null;
      }
    })
    .catch(() => renderForumSlots());
}

function openForumConsole() {
  window.AppStore.forum.lastErr = '';
  fetch('/api/forum/console', { method: 'POST' })
    .then(r => r.json())
    .then(d => {
      if (d.error) { window.AppStore.forum.lastErr = d.error; renderForumSlots(); return; }
      window.AppStore.forum.consoleRunning = true;
      renderForumSlots();
      if (!forumPollTimer) forumPollTimer = setInterval(loadForumStatus, 1000);
    });
}

function buildForumDB() {
  fetch('/api/forum/build', { method: 'POST' })
    .then(r => r.json())
    .then(d => {
      window.AppStore.forum.db = d.error ? { ready: false, error: d.error } : d;
      renderForumSlots();
      if (typeof loadForumDiffStatus === 'function') loadForumDiffStatus(true);
    });
}

function resetForumDB() {
  fetch('/api/forum/reset', { method: 'POST' }).then(() => {
    loadForumStatus();
    if (typeof loadForumDiffStatus === 'function') loadForumDiffStatus(true);
  });
}

loadForumStatus();
