window.AppStore = {
  activeTab: sessionStorage.getItem('appxml_tab') || 'xml',
  server: { version: '-', addr: '-', started_at: '-' },
  db: { file: null, items: [], selected: {} },
  tabs: {
    games:  { label: 'Игры',  theme: 'games' },
    forum:  { label: 'Форум', theme: 'forum' },
    search: { label: 'Поиск', theme: 'search' },
    xml:    { label: 'XML',   theme: 'xml' }
  }
};

function pollXMLSlotsOnce() {
  if (window.AppStore.activeTab !== 'xml') return;
  if (typeof loadArchiveStatus === 'function') loadArchiveStatus();
  if (typeof loadXMLIndexStatus === 'function') loadXMLIndexStatus();
  if (typeof loadSteamStatus === 'function') loadSteamStatus();
  if (typeof loadForumStatus === 'function') loadForumStatus();
  if (typeof loadForumDiffStatus === 'function') loadForumDiffStatus();
}

function renderWorkspace() {
  const store = window.AppStore;
  const tab = store.tabs[store.activeTab] || store.tabs.xml;
  document.documentElement.setAttribute('data-theme', tab.theme);

  document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.classList.toggle('active', btn.dataset.tab === store.activeTab);
  });

  const gridEl = document.getElementById('modules-grid');
  if (gridEl) {
    gridEl.style.display = store.activeTab === 'xml' ? '' : 'none';
  }

  const view = document.getElementById('workspace-view');
  view.innerHTML = '<div class="ws-body" id="tab-canvas" style="padding-top:0;"></div>';

  if (store.activeTab === 'xml') {
    pollXMLSlotsOnce();
    if (typeof renderXMLTab === 'function') renderXMLTab();
  }
  if ((store.activeTab === 'search' || store.activeTab === 'games') && typeof renderSearchTab === 'function') {
    renderSearchTab();
  }
  if (store.activeTab === 'forum' && typeof renderForumTab === 'function') {
    renderForumTab();
  }
  document.getElementById('workspace-scroll').scrollTop = 0;
}

document.querySelector('.topbar').addEventListener('click', (e) => {
  const btn = e.target.closest('.tab-btn');
  if (!btn) return;
  window.AppStore.activeTab = btn.dataset.tab;
  sessionStorage.setItem('appxml_tab', btn.dataset.tab);
  renderWorkspace();
});

setInterval(pollXMLSlotsOnce, 1000);

setInterval(() => {
  fetch('/api/ping', { method: 'POST' }).catch(() => {});
}, 4000);

fetch('/api/status').then(r => r.json()).then(d => {
  window.AppStore.server = d;
  document.title = 'GoReadsXML (' + d.addr + ')';
  renderWorkspace();
}).catch(() => renderWorkspace());
