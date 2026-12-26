window.AppStore.imgCache = { ready: false, folders: 0, files: 0, size_mb: 0, updated_at: '-' };

function renderImgCacheSlot() {
  const st = window.AppStore.imgCache || {};
  const fCnt = Number(st.folders) || 0;
  const pCnt = Number(st.files) || 0;
  const hasData = fCnt > 0 || pCnt > 0;
                const valTxt = hasData
    ? (fCnt.toLocaleString('ru-RU') + ' тем / ' + pCnt.toLocaleString('ru-RU') + ' фото (' + (st.size_mb || 0) + ' МБ)')
    : 'пусто (0 тем / 0 фото)';
    renderSlotCard(4, {
    state: hasData ? 'green' : 'orange',
    btnId: 'btn-imgcache-refresh',
    btnLbl: hasData ? '✔ Скриншоты viewtopic' : 'Скриншоты viewtopic',
    enabled: true,
    onMain: loadImgCacheStatus,
    updatedAt: hasData ? (st.updated_at || '-') : '-',
    value: valTxt,
    resetId: hasData ? 'btn-imgcache-reset' : '',
    onReset: resetImgCacheDir,
    desc: 'Локальный кэш обложек и скриншотов тем',
    footerBtn: { id: 'btn-imgcache-folder', lbl: 'Папка', onClick: () => fetch('/api/imgcache/open', { method: 'POST' }) }
  });
}

function loadImgCacheStatus() {
  fetch('/api/imgcache/status')
    .then(r => r.json())
    .then(d => { window.AppStore.imgCache = d || {}; renderImgCacheSlot(); })
    .catch(() => renderImgCacheSlot());
}

function resetImgCacheDir() {
  fetch('/api/imgcache/reset', { method: 'POST' })
    .then(r => r.json())
    .then(d => { window.AppStore.imgCache = d || {}; renderImgCacheSlot(); })
    .catch(() => renderImgCacheSlot());
}

loadImgCacheStatus();
