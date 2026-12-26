window.AppStore.xmlIndex = { ready: false, running: false, paused: false, mode: '', cache_mb: 0, stopping: false, startedAt: 0, lastDur: localStorage.getItem('xml_idx_last_dur') || '', percent: 0, message: '', total: 0, slices_count: 0, size_mb: 0, updated_at: '', categories: [], path: [], selected: {} };
let idxPollTimer = null;

function renderXMLIndexSlot() {
  const idx = window.AppStore.xmlIndex || {};
  const arcReady = !!((window.AppStore.xmlArchive && window.AppStore.xmlArchive.ready) || (window.AppStore.archive && window.AppStore.archive.ready));
  const isBg = idx.running && idx.mode === 'background';
  let state = 'red';
  let btnLbl = 'Ускорить';
  let val = 'нет';
  let descTxt = 'Индекс и нарезка по папкам для быстрого поиска';
  let sideBtn = null;

  if (idx.running && !isBg) {
    if (!idx.startedAt) idx.startedAt = Date.now();
    state = 'orange';
    btnLbl = '⏳ ' + formatButtonEta(idx.percent || 0, idx.startedAt);
    val = Math.round(idx.percent || 0) + '%';
    descTxt = idx.error || idx.message || descTxt;
    sideBtn = { id: 'btn-xml-index-stop', lbl: idx.stopping ? '⏳ Останавливаю...' : 'Стоп', bg: idx.stopping ? '#7f1d1d' : '#b91c1c', disabled: !!idx.stopping, onClick: stopXMLIndexBuild };
  } else if (idx.ready) {
    state = 'green';
    const dur = idx.last_dur || idx.lastDur || '';
    btnLbl = dur ? ('✔ База готова • ' + dur) : '✔ База готова';
    const szTag = idx.size_mb > 0 ? (' (' + idx.size_mb + ' МБ)') : '';
    val = (idx.total || 0).toLocaleString('ru-RU') + ' зап. (' + (idx.slices_count || 0) + ' веток)' + szTag;
    descTxt = idx.error || idx.message || descTxt;
  } else if (arcReady) {
    state = 'orange';
    if (idx.error) descTxt = idx.error;
  }

  renderSlotCard(2, {
    state: state,
    btnId: 'btn-xml-index',
    btnLbl: btnLbl,
    extraBtn: sideBtn,
    enabled: (!idx.running || isBg) && arcReady,
    onMain: startXMLIndexBuild,
    progress: (idx.running && !isBg) ? (idx.percent || 0) : null,
    updatedAt: idx.ready ? (idx.updated_at || '-') : '-',
    value: val,
    resetId: idx.ready && !idx.running ? 'btn-xml-index-reset' : '',
    onReset: resetXMLIndex,
    desc: descTxt,
    footerBtn: { id: 'btn-xml-index-folder', lbl: 'Папка', onClick: () => fetch('/api/xml/archive/open?target=index', { method: 'POST' }) }
  });
}

function loadXMLIndexStatus(forceTree) {
  const cur = window.AppStore.xmlIndex || {};
  const pathStr = Array.isArray(cur.path) && cur.path.length > 0 ? ('?path=' + encodeURIComponent(cur.path.join('|'))) : '';
  fetch('/api/xml/index' + pathStr)
    .then(r => r.json())
    .then(data => {
      const st = (data && data.status) ? data.status : (data || {});
      const prevCatsLen = (cur.categories || []).length;
      const nextCats = (data && Array.isArray(data.categories)) ? data.categories : [];
      const dur = st.last_dur || cur.lastDur || '';
      if (st.last_dur) localStorage.setItem('xml_idx_last_dur', st.last_dur);
      const keepStopping = !!(st.running && cur.stopping);
      window.AppStore.xmlIndex = Object.assign({}, cur, st, {
        stopping: keepStopping,
        startedAt: (st.running && st.mode !== 'background') ? (cur.startedAt || Date.now()) : 0,
        lastDur: dur,
        categories: nextCats,
        path: (data && Array.isArray(data.path)) ? data.path : (cur.path || []),
        selected: cur.selected || {}
      });
      renderXMLIndexSlot();
      if (window.AppStore.activeTab === 'xml' && typeof renderXMLTab === 'function' && (forceTree || prevCatsLen !== nextCats.length)) {
        renderXMLTab();
      }
      if (st && st.running && st.mode !== 'background') {
        if (!idxPollTimer) idxPollTimer = setInterval(() => loadXMLIndexStatus(true), 650);
      } else if (idxPollTimer) {
        clearInterval(idxPollTimer);
        idxPollTimer = null;
      }
    })
    .catch(() => renderXMLIndexSlot());
}

function loadXMLIndexState() { loadXMLIndexStatus(true); }

function startXMLIndexBuild() {
  const cur = window.AppStore.xmlIndex || {};
  if (cur.ready && !confirm('На диске уже есть готовая база индекса. Перезаписать её новыми данными?')) return;
  window.AppStore.xmlIndex.error = '';
  fetch('/api/xml/scan', { method: 'POST' })
    .then(r => r.json().then(d => ({ ok: r.ok, d })))
    .then(({ ok, d }) => {
      if (!ok || (d && d.error)) {
        window.AppStore.xmlIndex.error = (d && d.error) || 'Не удалось запустить сканирование';
        renderXMLIndexSlot();
        return;
      }
      window.AppStore.xmlIndex.running = true;
      window.AppStore.xmlIndex.mode = 'active';
      window.AppStore.xmlIndex.paused = false;
      window.AppStore.xmlIndex.startedAt = Date.now();
      renderXMLIndexSlot();
      if (!idxPollTimer) idxPollTimer = setInterval(() => loadXMLIndexStatus(true), 650);
    })
    .catch(err => { window.AppStore.xmlIndex.error = String(err); renderXMLIndexSlot(); });
}

function stopXMLIndexBuild() {
  window.AppStore.xmlIndex.stopping = true;
  renderXMLIndexSlot();
  fetch('/api/xml/stop', { method: 'POST' }).catch(() => {});
}

function resetXMLIndex() {
  if (idxPollTimer) { clearInterval(idxPollTimer); idxPollTimer = null; }
  Object.assign(window.AppStore.xmlIndex, { ready: false, running: false, paused: false, mode: '', cache_mb: 0, stopping: false, total: 0, slices_count: 0, size_mb: 0, message: '', error: '', categories: [], path: [], selected: {}, lastDur: '', last_dur: '' });
  localStorage.removeItem('xml_idx_last_dur');
  renderXMLIndexSlot();
  if (window.AppStore.activeTab === 'xml' && typeof renderXMLTab === 'function') renderXMLTab();
  fetch('/api/xml/reset', { method: 'POST' }).then(() => {
    if (typeof loadArchiveStatus === 'function') loadArchiveStatus();
    loadXMLIndexStatus(true);
  });
}

renderXMLIndexSlot();
loadXMLIndexStatus(true);
