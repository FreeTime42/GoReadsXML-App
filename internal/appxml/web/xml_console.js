window.AppStore.xmlConsoleClearedAt = 0;
window.AppStore.xmlConsoleFilter = 'all';

function getVisibleConsoleLines() {
  const src = (window.AppStore.xmlInfo && window.AppStore.xmlInfo.logs) ? window.AppStore.xmlInfo.logs : [];
  const sliced = src.slice(window.AppStore.xmlConsoleClearedAt || 0);
  if (window.AppStore.xmlConsoleFilter === 'err') {
    return sliced.filter(l => l.includes('[ERR]') || l.includes('[WARN]'));
  }
  return sliced;
}

function renderXMLConsoleLogs() {
  const box = document.getElementById('xml-console-body');
  if (!box) return;
  const src = (window.AppStore.xmlInfo && window.AppStore.xmlInfo.logs) ? window.AppStore.xmlInfo.logs : [];
  const all = src.slice(window.AppStore.xmlConsoleClearedAt || 0);
  const errCnt = all.filter(l => l.includes('[ERR]') || l.includes('[WARN]')).length;
  const fltBtn = document.getElementById('btn-xml-log-filter');
  if (fltBtn) {
    const isErr = window.AppStore.xmlConsoleFilter === 'err';
    fltBtn.textContent = isErr ? ('Ошибки (' + errCnt + ')') : ('Все (' + all.length + ')');
    fltBtn.style.background = (isErr && errCnt > 0) ? '#7f1d1d' : '#1e293b';
  }
  const lines = getVisibleConsoleLines();
  if (lines.length === 0) {
    box.innerHTML = '<div style="color:#64748b;font-size:11.5px;">Логи и отчёты об ошибках/пропусках появятся здесь во время работы...</div>';
    return;
  }
  box.innerHTML = lines.map(l => {
    const col = l.includes('[ERR]') ? '#f87171' : (l.includes('[WARN]') ? '#fbbf24' : (l.includes('[OK]') ? '#4ade80' : '#cbd5e1'));
    return '<div style="color:' + col + ';font-family:Consolas,monospace;font-size:11.5px;line-height:1.45;white-space:pre-wrap;">' + escCardHtml(l) + '</div>';
  }).join('');
  box.scrollTop = box.scrollHeight;
}

function buildXMLConsoleHTML() {
  const st = 'padding:2px 8px;border-radius:4px;border:1px solid #334155;background:#1e293b;color:#cbd5e1;font-size:10.5px;cursor:pointer;';
  return '<div id="xml-console-panel" style="border:1px solid #1e293b;border-radius:8px;padding:8px 10px;background:#0b0f17;height:225px;display:flex;flex-direction:column;gap:6px;">' +
    '<div style="display:flex;justify-content:space-between;align-items:center;gap:6px;flex-wrap:wrap;">' +
      '<span style="font-size:11.5px;color:#94a3b8;font-weight:600;">Консоль логов и ошибок (без остановки процесса)</span>' +
      '<div style="display:flex;align-items:center;gap:5px;">' +
        '<button id="btn-xml-log-filter" style="' + st + '">Все (0)</button>' +
        '<button id="btn-xml-log-copy" style="' + st + '">Копировать</button>' +
        '<button id="btn-xml-log-save" style="' + st + '">Скачать .log</button>' +
        '<button id="btn-xml-log-clear" style="' + st + '">Очистить</button>' +
      '</div>' +
    '</div>' +
    '<div id="xml-console-body" style="flex:1;overflow-y:auto;padding-right:4px;"></div>' +
  '</div>';
}

function bindXMLConsoleEvents() {
  const fBtn = document.getElementById('btn-xml-log-filter');
  const cBtn = document.getElementById('btn-xml-log-copy');
  const sBtn = document.getElementById('btn-xml-log-save');
  const clBtn = document.getElementById('btn-xml-log-clear');
  if (fBtn) fBtn.onclick = () => { window.AppStore.xmlConsoleFilter = (window.AppStore.xmlConsoleFilter === 'err') ? 'all' : 'err'; renderXMLConsoleLogs(); };
  if (cBtn) cBtn.onclick = () => { navigator.clipboard.writeText(getVisibleConsoleLines().join('\n')); cBtn.textContent = '✔ Скопировано'; setTimeout(() => { cBtn.textContent = 'Копировать'; }, 1200); };
  if (sBtn) sBtn.onclick = () => { const a = document.createElement('a'); a.href = URL.createObjectURL(new Blob([getVisibleConsoleLines().join('\n')], { type: 'text/plain;charset=utf-8' })); a.download = 'appxml_console.log'; a.click(); };
  if (clBtn) clBtn.onclick = () => { const src = (window.AppStore.xmlInfo && window.AppStore.xmlInfo.logs) ? window.AppStore.xmlInfo.logs : []; window.AppStore.xmlConsoleClearedAt = src.length; renderXMLConsoleLogs(); };
}
