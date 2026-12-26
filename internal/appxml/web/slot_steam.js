window.AppStore.steamCatalog = { ready: false, running: false, count: 0, size_mb: 0, updated_at: '', error: '' };
let steamPollTimer = null;

function renderSteamSlot() {
  const st = window.AppStore.steamCatalog || {};
  let state = 'orange';
  let btnLbl = 'Обновить Steam';
  let val = 'нет';

  if (st.running) {
    state = 'orange';
    btnLbl = '⏳ Скачиваю...';
    val = 'Загрузка каталога...';
  } else if (st.ready) {
    state = 'green';
    btnLbl = '✔ Стим готов';
    const szTag = st.size_mb > 0 ? (' (' + st.size_mb + ' МБ)') : '';
    val = (st.count || 0).toLocaleString('ru-RU') + ' игр' + szTag;
  }

    renderSlotCard(resolveModuleSlot('steam', 7), {
    state: state,
    btnId: 'btn-steam-sync',
    btnLbl: btnLbl,
    enabled: !st.running,
    onMain: startSteamSync,
    updatedAt: st.ready ? (st.updated_at || '-') : '-',
    value: val,
    desc: st.error || 'Локальный каталог AppID для связки игр',
    footerBtn: { id: 'btn-steam-folder', lbl: 'Папка', onClick: () => fetch('/api/xml/archive/open?target=steam', { method: 'POST' }) }
  });
}

function loadSteamStatus() {
  fetch('/api/steam/status')
    .then(r => r.json())
    .then(data => {
      window.AppStore.steamCatalog = data || {};
      renderSteamSlot();
      if (data && data.running) {
        if (!steamPollTimer) steamPollTimer = setInterval(loadSteamStatus, 1000);
      } else if (steamPollTimer) {
        clearInterval(steamPollTimer);
        steamPollTimer = null;
      }
    })
    .catch(() => renderSteamSlot());
}

function startSteamSync() {
  fetch('/api/steam/sync', { method: 'POST' })
    .then(r => r.json())
    .then(() => {
      window.AppStore.steamCatalog.running = true;
      renderSteamSlot();
      if (!steamPollTimer) steamPollTimer = setInterval(loadSteamStatus, 1000);
    });
}

loadSteamStatus();
