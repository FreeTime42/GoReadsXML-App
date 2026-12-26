window.AppStore.xmlInfo = { ready: false, running: false, stopping: false, startedAt: 0, lastDur: localStorage.getItem('xml_info_last_dur') || '', percent: 0, message: '', files_count: 0, size_mb: 0, used_ram_mb: 0, chunk_mb: 0, forceChunkMB: Number(localStorage.getItem('xml_info_force_chunk') || 0) };
let infoPollTimer = null;

function pickForceChunkMB() {
  const cur = Number((window.AppStore.xmlInfo && window.AppStore.xmlInfo.forceChunkMB) || 0);
  const ans = prompt('Укажите принудительный размер буфера нарезки в МБ (от 1 до 50) или 0 для Авто:', String(cur || 6));
  if (ans === null) return;
  const num = Math.max(0, Math.min(50, Math.round(Number(ans) || 0)));
  window.AppStore.xmlInfo.forceChunkMB = num;
  localStorage.setItem('xml_info_force_chunk', String(num));
  renderXMLInfoSlot();
}

function renderXMLInfoSlot() {
  const st = window.AppStore.xmlInfo || {};
  const idx = window.AppStore.xmlIndex || {};
  const arcReady = !!((window.AppStore.xmlArchive && window.AppStore.xmlArchive.ready) || (window.AppStore.archive && window.AppStore.archive.ready));
  const selMap = idx.selected || {};
  const selKeys = Object.keys(selMap).filter(k => selMap[k]);
  const fChunk = Number(st.forceChunkMB || 0);
  let state = 'red';
  let btnLbl = selKeys.length > 0 ? ('Скачать выбранное (' + selKeys.length + ')') : 'Скачать всю базу';
  let btnLeft = '';
  let btnRight = '';
  let val = 'нет';
  let sideBtn = arcReady ? {
    id: 'btn-xml-info-buf',
    lbl: fChunk > 0 ? ('Буфер: ' + fChunk + ' МБ') : 'Буфер: Авто',
    bg: fChunk > 0 ? '#1d4ed8' : '#334155',
    disabled: false,
    onClick: pickForceChunkMB
  } : null;

  if (st.running) {
    if (!st.startedAt) st.startedAt = Date.now();
    state = 'orange';
    btnLbl = '⏳ ' + formatButtonEta(st.percent || 0, st.startedAt);
    btnLeft = st.used_ram_mb > 0 ? ('ОЗУ: ' + st.used_ram_mb + ' МБ') : '';
    btnRight = st.chunk_mb > 0 ? ('нарезка ' + st.chunk_mb + ' МБ') : '';
    val = st.message || (Math.round(st.percent || 0) + '%');
    sideBtn = { id: 'btn-xml-info-stop', lbl: st.stopping ? '⏳ Останавливаю...' : 'Стоп', bg: st.stopping ? '#7f1d1d' : '#b91c1c', disabled: !!st.stopping, onClick: stopInfoExtract };
  } else if (st.ready) {
    state = selKeys.length > 0 ? 'orange' : 'green';
    const dur = st.last_dur || st.lastDur || '';
    btnLbl = selKeys.length > 0
      ? ('Скачать выбранное (' + selKeys.length + ')')
      : (dur ? ('✔ База Info готова • ' + dur) : '✔ База Info готова');
    const totBranches = (idx && idx.slices_count > 0) ? (' / ' + idx.slices_count) : '';
    val = (st.files_count || 0) + totBranches + ' веток (' + (st.size_mb || 0) + ' МБ)';
  } else if (arcReady) {
    state = 'orange';
  }

  renderSlotCard(3, {
    state: state,
    btnId: 'btn-xml-info',
    btnLbl: btnLbl,
    btnLeft: btnLeft,
    btnRight: btnRight,
    extraBtn: sideBtn,
    enabled: !st.running && arcReady,
    onMain: startInfoExtract,
    progress: st.running ? (st.percent || 0) : null,
    updatedAt: st.ready ? (st.last_dur || st.lastDur || 'готово') : '-',
    value: val,
    resetId: st.ready && !st.running ? 'btn-xml-info-reset' : '',
    onReset: resetInfoArchives,
    desc: st.error || st.message || 'Выгрузка полных XML-описаний по веткам',
    footerBtn: { id: 'btn-xml-info-folder', lbl: 'Папка', onClick: () => fetch('/api/xml/archive/open?target=info', { method: 'POST' }) }
  });
}

function loadInfoStatus() {
  const cur = window.AppStore.xmlInfo || {};
  fetch('/api/xml/info')
    .then(r => r.json())
    .then(st => {
      const wasRunning = !!cur.running;
      const prevCount = cur.files_count || 0;
      const dur = (st && st.last_dur) || cur.lastDur || '';
      if (st && st.last_dur) localStorage.setItem('xml_info_last_dur', st.last_dur);
      window.AppStore.xmlInfo = Object.assign({}, cur, st || {}, {
        stopping: !!(st && st.running && cur.stopping),
        startedAt: (st && st.running) ? (cur.startedAt || Date.now()) : 0,
        lastDur: dur,
        forceChunkMB: cur.forceChunkMB || 0
      });
      renderXMLInfoSlot();
      if (typeof renderXMLConsoleLogs === 'function') renderXMLConsoleLogs();
      if ((wasRunning && !(st && st.running)) || prevCount !== ((st && st.files_count) || 0)) {
        if (typeof loadXMLIndexState === 'function') loadXMLIndexState();
      }
      if (st && st.running) {
        if (infoPollTimer) clearInterval(infoPollTimer);
        infoPollTimer = setInterval(loadInfoStatus, 750);
      } else {
        if (infoPollTimer) clearInterval(infoPollTimer);
        infoPollTimer = setInterval(() => {
          const s = window.AppStore.xmlInfo || {};
          if (window.AppStore.activeTab === 'xml' || s.running) loadInfoStatus();
        }, 6000);
      }
    })
    .catch(() => renderXMLInfoSlot());
}

function startInfoExtract() {
  const idx = window.AppStore.xmlIndex || {};
  const selMap = idx.selected || {};
  const targets = Object.keys(selMap).filter(k => selMap[k]).map(k => k.split(' > '));
  const forceChunkMB = Number((window.AppStore.xmlInfo && window.AppStore.xmlInfo.forceChunkMB) || 0);
  if ((window.AppStore.xmlInfo || {}).ready && targets.length === 0 && !confirm('Перезаписать выгруженные архивы веток Info?')) return;
  window.AppStore.xmlInfo.error = '';
  fetch('/api/xml/info/extract', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ targets, chunk_mb: forceChunkMB }) })
    .then(r => r.json().then(d => ({ ok: r.ok, d })))
    .then(({ ok, d }) => {
      if (!ok || (d && d.error)) {
        window.AppStore.xmlInfo.error = (d && d.error) || 'Ошибка запуска выгрузки';
        renderXMLInfoSlot();
        return;
      }
      window.AppStore.xmlInfo.running = true;
      window.AppStore.xmlInfo.startedAt = Date.now();
      renderXMLInfoSlot();
      if (infoPollTimer) clearInterval(infoPollTimer);
      infoPollTimer = setInterval(loadInfoStatus, 750);
    })
    .catch(err => { window.AppStore.xmlInfo.error = String(err); renderXMLInfoSlot(); });
}

function stopInfoExtract() {
  window.AppStore.xmlInfo.stopping = true;
  renderXMLInfoSlot();
  fetch('/api/xml/info/stop', { method: 'POST' }).catch(() => {});
}

function resetInfoArchives() {
  const keepBuf = Number((window.AppStore.xmlInfo && window.AppStore.xmlInfo.forceChunkMB) || 0);
  Object.assign(window.AppStore.xmlInfo, { ready: false, running: false, stopping: false, files_count: 0, size_mb: 0, message: '', error: '', lastDur: '', last_dur: '', forceChunkMB: keepBuf });
  localStorage.removeItem('xml_info_last_dur');
  renderXMLInfoSlot();
  fetch('/api/xml/info/reset', { method: 'POST' }).then(() => {
    loadInfoStatus();
    if (typeof loadXMLIndexState === 'function') loadXMLIndexState();
  });
}

renderXMLInfoSlot();
loadInfoStatus();
