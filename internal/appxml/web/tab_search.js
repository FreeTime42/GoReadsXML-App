function saveSearchHistory(q) {
  const clean = String(q || '').trim();
  if (!clean) return;
  const st = window.SearchState;
  st.history = [clean].concat(st.history.filter(x => x.toLowerCase() !== clean.toLowerCase())).slice(0, 30);
  fetch('/api/search/history', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ items: st.history }) }).catch(() => {});
}

function clearSearchResultsState() {
  const st = window.SearchState;
  st.query = '';
  st.searched = false;
  st.loading = false;
  st.rows = [];
  st.branchCounts = {};
  st.ms = 0;
  st.src = '';
}

function getSearchSortBase(st) {
  const raw = String(st.sortBy || '').replace(/_(asc|desc)$/, '');
  if (!raw || raw === 'relevance' || raw === 'date') return 'title';
  return raw;
}

function hasActiveSearchCriteria(st) {
  const base = getSearchSortBase(st);
  return !!(st.searched || st.query.trim() || base !== 'title' || st.sortDir === 'desc');
}

function runBaseSearch(saveHist, fromTabSwitch, forceRun) {
  const st = window.SearchState;
  const inp = document.getElementById('xml-search-inp');
  if (inp) st.query = inp.value;
  const sortEl = document.getElementById('xml-search-sort');
  if (sortEl) st.sortBy = sortEl.value;
  const srcEl = document.getElementById('xml-search-src');
  if (srcEl) st.srcFilter = srcEl.value;
  if (forceRun || st.query.trim()) st.searched = true;
  const active = hasActiveSearchCriteria(st);
  if (!active) {
    clearSearchResultsState();
  } else if (saveHist && st.query.trim()) {
    saveSearchHistory(st.query);
  }
    st.reqSeq = (st.reqSeq || 0) + 1;
  const seq = st.reqSeq;
  st.loading = active;
  if (fromTabSwitch) renderSearchTab(true);
  const selKeys = Object.keys(st.selected).filter(k => st.selected[k]);
  let url = '/api/xml/search?q=' + encodeURIComponent(st.query) + '&path=' + encodeURIComponent(st.path.join(' > '));
  const sortParam = getSearchSortBase(st) + '_' + (st.sortDir === 'asc' ? 'asc' : 'desc');
  if (active) url += '&sort=' + encodeURIComponent(sortParam);
  if (st.srcFilter && st.srcFilter !== 'all') url += '&src=' + encodeURIComponent(st.srcFilter);
  selKeys.forEach(k => { url += '&scope=' + encodeURIComponent(k); });
  fetch(url).then(r => r.json()).then(d => {
    if (seq !== st.reqSeq) return;
    st.loading = false;
    st.total = d.total || 0;
    st.nodes = Array.isArray(d.nodes) ? d.nodes : [];
    st.branchCounts = st.query.trim() ? (d.branch_counts || {}) : {};
    st.rows = active && d.res && Array.isArray(d.res.rows) ? d.res.rows : [];
    st.counts = (d.res && d.res.counts) || { both: 0, forum: 0, xml: 0 };
    st.ms = (d.res && d.res.ms) || 0;
    st.src = (d.res && d.res.source) || '';
    renderSearchTab(true);
  }).catch(() => { if (seq === st.reqSeq) { st.loading = false; renderSearchTab(true); } });
}

function renderSearchResultsHTML() {
  const st = window.SearchState;
  if (!hasActiveSearchCriteria(st)) return '<div style="font-size:12px;color:#64748b;padding:8px 0">Выберите раздел или тип поиска (сиды, пиры, размер, имя) и нажмите «Найти»</div>';
  if (st.loading && st.rows.length === 0) return '<div style="font-size:12px;color:#94a3b8;padding:8px 0">Поиск...</div>';
  if (st.rows.length === 0) return '<div style="font-size:12px;color:#fca5a5;padding:8px 0">Ничего не найдено</div>';
  let out = '<div style="display:flex;flex-direction:column;gap:5px;">';
  st.rows.forEach((r, idx) => {
    const mode = r.source || 'xml';
    const hasForum = mode === 'both' || mode === 'forum';
    const hasXML = mode === 'both' || mode === 'xml';
        const idHtml = '';
    const titleHtml = (mode === 'forum' && r.url)
      ? '<a href="' + escCardHtml(r.url) + '" target="_blank" rel="noopener" style="font-size:12px;color:#cbd5e1;font-weight:500;text-decoration:none;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + escCardHtml(r.title) + '</a>'
      : '<div style="font-size:12px;color:#e2e8f0;font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + escCardHtml(r.title) + '</div>';
                    const alts = Array.isArray(r.alt_versions) ? r.alt_versions : [];
    const meta = [];
        if (r.id) meta.push('<a href="' + escCardHtml(r.url || '#') + '" target="_blank" rel="noopener" style="color:#94a3b8;text-decoration:none;font-weight:600">#' + r.id + '</a>');
    if (r.forum) meta.push('<span data-hit-branch="' + idx + '" style="color:#60a5fa;cursor:pointer;">' + escCardHtml(r.forum) + '</span>');
    if (hasForum && r.author) meta.push('<span>' + escCardHtml(r.author) + '</span>');
    if (r.status && r.status.indexOf('закрыт') !== -1) meta.push('<span style="color:#f87171;font-weight:600">' + escCardHtml(r.status) + '</span>');
            const statsHtml = hasForum
      ? '<div style="display:flex;align-items:center;gap:4px;flex-shrink:0;font-size:11px;font-weight:700;font-variant-numeric:tabular-nums">' +
          '<span title="Сиды" style="display:inline-flex;align-items:center;justify-content:center;width:62px;white-space:nowrap;background:#052e16;color:#4ade80;border:1px solid #166534;border-radius:4px;padding:2px 4px">▲ ' + (r.seeders || 0) + '</span>' +
          '<span title="Пиры" style="display:inline-flex;align-items:center;justify-content:center;width:62px;white-space:nowrap;background:#450a0a;color:#f87171;border:1px solid #991b1b;border-radius:4px;padding:2px 4px">▼ ' + (r.leechers || 0) + '</span>' +
          '<span title="Скачано" style="display:inline-flex;align-items:center;justify-content:center;width:74px;white-space:nowrap;background:#0f172a;color:#93c5fd;border:1px solid #1e3a8a;border-radius:4px;padding:2px 4px">⬇ ' + (r.downloads || 0) + '</span>' +
        '</div>'
      : '';
        const szLbl = escCardHtml(r.size || 'Файлы');
    const isOld = !!r.info_old;
    const infoBg = isOld ? '#1d4ed8' : (r.info_ready ? '#15803d' : '#1d4ed8');
    const infoLbl = isOld ? 'old' : 'Info';
    const infoTitle = isOld ? 'Раздача обновилась на форуме — описание в архиве от старой версии' : 'Открыть описание раздачи';
    const greenBg = r.info_ready ? '#15803d' : '#1d4ed8';
    const magHref = buildRowMagnetHref(r);
    const btnsHtml = hasXML
      ? '<button data-hit-info="' + idx + '" title="' + infoTitle + '" style="background:' + infoBg + ';color:#fff;border:1px solid transparent;border-radius:4px;padding:3px 0;width:44px;text-align:center;font-size:11px;font-weight:600;cursor:pointer;flex-shrink:0">' + infoLbl + '</button>' +
        '<button data-hit-files="' + idx + '" style="background:' + greenBg + ';color:#fff;border:1px solid transparent;border-radius:4px;padding:3px 6px;width:78px;text-align:center;font-size:11px;font-weight:600;cursor:pointer;flex-shrink:0;font-variant-numeric:tabular-nums">' + szLbl + '</button>' +
        '<div style="display:inline-flex;align-items:stretch;width:82px;flex-shrink:0"><a href="' + magHref + '" style="flex:1;justify-content:center;background:#6b21a8;color:#fff;border-radius:4px 0 0 4px;padding:3px 6px;font-size:11px;font-weight:600;text-decoration:none;display:inline-flex;align-items:center">Magnet</a><button data-hit-mag="' + idx + '" style="width:26px;background:#1d4ed8;color:#fff;border:none;border-left:1px solid rgba(255,255,255,0.2);border-radius:0 4px 4px 0;padding:3px 0;font-size:11px;font-weight:600;cursor:pointer">📋</button></div>'
      : '<button disabled style="background:#1e293b;color:#64748b;border:1px solid #334155;border-radius:4px;padding:3px 0;width:44px;text-align:center;font-size:11px;font-weight:600;cursor:default;flex-shrink:0">Info</button>' +
        '<span style="background:#1e293b;color:#94a3b8;border:1px solid #334155;border-radius:4px;padding:3px 6px;width:78px;text-align:center;font-size:11px;font-weight:600;flex-shrink:0;font-variant-numeric:tabular-nums">' + szLbl + '</span>' +
        '<div style="display:inline-flex;align-items:stretch;width:82px;flex-shrink:0"><button disabled style="flex:1;background:#1e293b;color:#64748b;border:1px solid #334155;border-radius:4px 0 0 4px;padding:3px 6px;font-size:11px;font-weight:600;cursor:default">Magnet</button><button disabled style="width:26px;background:#1e293b;color:#64748b;border:1px solid #334155;border-left:none;border-radius:0 4px 4px 0;padding:3px 0;font-size:11px;cursor:default">📋</button></div>';
                out += '<div style="background:' + (mode === 'forum' ? '#0d1117' : '#0f131a') + ';border:1px solid ' + (mode === 'both' ? '#1e3a5f' : '#1e293b') + ';border-radius:6px;padding:6px 10px;display:flex;align-items:center;gap:8px">' +
      '<div data-hover-idx="' + idx + '" style="flex:1;min-width:0;cursor:default"><div style="display:flex;align-items:center;min-width:0">' + idHtml + titleHtml + '</div><div style="font-size:10.5px;color:#64748b;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + meta.join(' • ') + '</div></div>' +
      statsHtml + btnsHtml + '<button data-hit-del="' + idx + '" style="background:#3b1519;color:#fca5a5;border:1px solid #7f1d1d;border-radius:4px;padding:3px 7px;font-size:11px;cursor:pointer;flex-shrink:0">✕</button></div>' +
      renderVersionsBoxHTML(alts, idx, { state: window.SearchState, boxPrefix: 'hit-alt-box-', infoAttr: 'data-hit-cur-info', altPrefix: 'data-alt-', padRight: true });
  });
  return out + '</div>';
}

function renderSearchTab(skipSync, keepFocus) {
  const canvas = document.getElementById('tab-canvas');
  if (!canvas) return;
  const st = window.SearchState;
  const xmlIdx = window.AppStore.xmlIndex || {};
  if (st.nodes.length === 0 && st.path.length === 0 && Array.isArray(xmlIdx.categories) && xmlIdx.categories.length > 0) {
    st.nodes = xmlIdx.categories.filter(c => !Array.isArray(c.path) || c.path[c.path.length - 1] !== '__root__');
    st.total = xmlIdx.total || 0;
  }
  if (!skipSync) {
    if (!st.histLoaded) { st.histLoaded = true; fetch('/api/search/history').then(r => r.json()).then(d => { st.history = d.items || []; }).catch(() => {}); }
    runBaseSearch(false, true);
  }
  const selKeys = Object.keys(st.selected).filter(k => st.selected[k]);
  const scopeTxt = selKeys.length > 0 ? ('Выбрано (' + selKeys.length + '): ' + selKeys[0]) : (st.path.length > 0 ? ('Раздел: ' + st.path.join(' > ')) : 'Область: вся база');
    const statTxt = hasActiveSearchCriteria(st) ? ('Найдено: ' + st.rows.length + ' • ' + st.ms + ' мс') : '';
  const histOpts = st.history.map(h => '<option value="' + escCardHtml(h) + '">').join('');

  canvas.innerHTML =
    '<div style="display:flex;flex-direction:column;gap:10px">' + renderSearchTreeHTML() +
      '<div style="background:#131722;border:1px solid #1e293b;border-radius:8px;padding:10px;">' +
        '<div style="display:flex;justify-content:space-between;align-items:center;gap:8px;margin-bottom:8px"><span style="font-size:12px;font-weight:600;color:#cbd5e1">Поиск по базе <span style="font-weight:400;color:#60a5fa;font-size:11px">(' + escCardHtml(scopeTxt) + ')</span></span><span style="font-size:11px;color:#34d399">' + escCardHtml(statTxt) + '</span></div>' +
                                '<div style="display:flex;align-items:center;gap:8px;margin-bottom:8px;flex-wrap:wrap">' +
          '<div style="position:relative;flex:1 1 360px;display:flex;align-items:center">' +
            '<input id="xml-search-inp" list="xml-search-hist" value="' + escCardHtml(st.query) + '" placeholder="Название, год, ключевые слова или ID (можно пустым)..." style="width:100%;background:#0f131a;border:1px solid #334155;border-radius:6px;padding:6px 28px 6px 10px;color:#e2e8f0;font-size:12px;outline:none">' +
            '<button id="btn-xml-search-clear" type="button" title="Сбросить текст поиска" style="position:absolute;right:6px;background:none;border:none;color:#ef4444;font-size:15px;font-weight:700;line-height:1;cursor:pointer;padding:2px 4px;display:' + (st.query ? 'inline-flex' : 'none') + '">✕</button>' +
          '</div>' +
          '<datalist id="xml-search-hist">' + histOpts + '</datalist>' +
                    '<div style="display:inline-flex;align-items:stretch;flex-shrink:0">' +
            '<select id="xml-search-sort" title="Сортировка" style="width:162px;height:30px;background:#0f131a;border:1px solid #334155;border-radius:6px 0 0 6px;padding:0 8px;color:#e2e8f0;font-size:11px;outline:none;cursor:pointer">' +
              '<option value="id"' + (getSearchSortBase(st) === 'id' ? ' selected' : '') + '>Зарегистрирован</option>' +
              '<option value="title"' + (getSearchSortBase(st) === 'title' ? ' selected' : '') + '>Название темы</option>' +
              '<option value="downloads"' + (getSearchSortBase(st) === 'downloads' ? ' selected' : '') + '>Количество скачиваний</option>' +
              '<option value="seeders"' + (getSearchSortBase(st) === 'seeders' ? ' selected' : '') + '>Количество сидов</option>' +
              '<option value="leechers"' + (getSearchSortBase(st) === 'leechers' ? ' selected' : '') + '>Количество личей</option>' +
              '<option value="size"' + (getSearchSortBase(st) === 'size' ? ' selected' : '') + '>Размер</option>' +
              '<option value="old"' + (getSearchSortBase(st) === 'old' ? ' selected' : '') + '>old</option>' +
            '</select>' +
            '<button id="xml-search-sort-dir" title="Направление сортировки" style="width:24px;height:30px;padding:0;background:#1e293b;color:#e2e8f0;border:1px solid #334155;border-left:none;border-radius:0 6px 6px 0;font-size:11px;line-height:1;cursor:pointer">' + (st.sortDir === 'asc' ? '↑' : '↓') + '</button>' +
          '</div>' +
          '<button id="btn-xml-search-go" style="background:#1d4ed8;color:#fff;border:none;border-radius:6px;padding:6px 18px;font-size:12px;font-weight:600;cursor:pointer;flex-shrink:0">Найти</button>' +
          '<div id="search-extra-slots" style="display:flex;align-items:center;gap:6px;flex:1;min-width:260px">' +
                        '<select id="xml-search-src" style="flex:1;min-width:130px;height:30px;background:#0f131a;border:1px solid #334155;border-radius:6px;padding:0 8px;color:#e2e8f0;font-size:11px;outline:none;cursor:pointer">' +
              '<option value="all"' + (!st.srcFilter || st.srcFilter === 'all' ? ' selected' : '') + '>Всё</option>' +
              '<option value="archive"' + (st.srcFilter === 'archive' ? ' selected' : '') + '>Архив</option>' +
              '<option value="forum"' + (st.srcFilter === 'forum' ? ' selected' : '') + '>Форум</option>' +
            '</select>' +
                        '<div data-search-slot="3" style="width:96px;flex-shrink:0;height:30px;background:#0f131a;border:1px dashed #334155;border-radius:6px;padding:0 6px;display:flex;align-items:center;justify-content:center;font-size:11px;color:#64748b;white-space:nowrap">Слот 3</div>' +
          '</div>' +
        '</div>' +
        renderSearchResultsHTML() +
      '</div>' +
    '</div>';

  bindSearchTreeEvents(canvas);
  if (typeof bindHoverPosterRows === 'function') bindHoverPosterRows(canvas, st.rows);
        const inp = document.getElementById('xml-search-inp');
    const clrBtn = document.getElementById('btn-xml-search-clear');
  if (inp) {
    if (keepFocus) inp.focus();
    inp.oninput = () => {
      st.query = inp.value;
      if (clrBtn) clrBtn.style.display = inp.value ? 'inline-flex' : 'none';
      if (!hasActiveSearchCriteria(st)) { clearSearchResultsState(); renderSearchTab(true, true); }
    };
    inp.onkeydown = (e) => { if (e.key === 'Enter') runBaseSearch(true, true); };
  }
  if (clrBtn) {
    clrBtn.onclick = () => {
      if (inp) inp.value = '';
      st.query = '';
      clrBtn.style.display = 'none';
      runBaseSearch(false, true, true);
    };
  }
      const goBtn = document.getElementById('btn-xml-search-go');
  if (goBtn) goBtn.onclick = () => runBaseSearch(true, true, true);
  const sortSel = document.getElementById('xml-search-sort');
  if (sortSel) sortSel.onchange = () => { st.sortBy = sortSel.value; runBaseSearch(false, true, true); };
  const sortDirBtn = document.getElementById('xml-search-sort-dir');
  if (sortDirBtn) sortDirBtn.onclick = () => { st.sortDir = st.sortDir === 'asc' ? 'desc' : 'asc'; sortDirBtn.textContent = st.sortDir === 'asc' ? '↑' : '↓'; runBaseSearch(false, true, true); };
  const srcSel = document.getElementById('xml-search-src');
  if (srcSel) srcSel.onchange = () => { st.srcFilter = srcSel.value; if (hasActiveSearchCriteria(st) || Object.keys(st.selected).some(k => st.selected[k])) runBaseSearch(false, true, true); };
  canvas.querySelectorAll('[data-hit-branch]').forEach(el => {
    el.onclick = () => { const r = st.rows[Number(el.dataset.hitBranch)]; if (!r || !r.forum) return; const segs = r.forum.split('>').map(s => s.trim()).filter(Boolean); st.path = segs.length > 1 ? segs.slice(0, -1) : segs; st.selected = {}; st.selected[r.forum] = true; runBaseSearch(false, true); };
  });
  canvas.querySelectorAll('button[data-hit-files]').forEach(b => { b.onclick = () => { const r = st.rows[Number(b.dataset.hitFiles)]; if (r) openTorrentFilesModal(r.hash, r.title, r.forum); }; });
        canvas.querySelectorAll('button[data-hit-info]').forEach(b => {
    b.onclick = (e) => {
      e.stopPropagation();
      const idx = Number(b.dataset.hitInfo);
      const r = st.rows[idx];
      if (!r) return;
      if (typeof hidePosterTooltip === 'function') hidePosterTooltip();
      const alt = Array.isArray(r.alt_versions) && r.alt_versions.length > 0 ? r.alt_versions[0] : null;
      const useHash = r.hash || (alt && alt.hash) || '';
      const useForum = (alt && alt.forum) || r.forum;
      openTorrentInfoModal(useHash, r.title, useForum);
    };
  });
  canvas.querySelectorAll('button[data-hit-cur-info]').forEach(b => {
    b.onclick = () => {
      const r = st.rows[Number(b.dataset.hitCurInfo)];
      if (!r) return;
      const alt = Array.isArray(r.alt_versions) && r.alt_versions.length > 0 ? r.alt_versions[0] : null;
      const useHash = r.hash || (alt && alt.hash) || '';
      const useForum = (alt && alt.forum) || r.forum;
      openTorrentInfoModal(useHash, r.title, useForum);
    };
  });
  canvas.querySelectorAll('[data-hover-idx]').forEach(el => {
    const idx = Number(el.dataset.hoverIdx);
    const r = st.rows[idx];
    if (r && r.info_old && Array.isArray(r.alt_versions) && r.alt_versions.length > 0) {
      el.style.cursor = 'pointer';
      el.onclick = (e) => {
        if (e.target.closest('[data-hit-branch]')) return;
        if (typeof hidePosterTooltip === 'function') hidePosterTooltip();
        const box = document.getElementById('hit-alt-box-' + idx);
        if (box) box.style.display = box.style.display === 'flex' ? 'none' : 'flex';
      };
    }
  });
  canvas.querySelectorAll('button[data-hit-mag]').forEach(b => { b.onclick = () => { const r = st.rows[Number(b.dataset.hitMag)]; if (r && r.hash) { navigator.clipboard.writeText(buildRowMagnetHref(r)); b.textContent = '✓'; } }; });
  canvas.querySelectorAll('button[data-hit-del]').forEach(b => { b.onclick = () => { st.rows.splice(Number(b.dataset.hitDel), 1); renderSearchTab(true); }; });
  const getAltRow = (key) => { const p = String(key || '').split(':'); const r = st.rows[Number(p[0])]; return r && Array.isArray(r.alt_versions) ? r.alt_versions[Number(p[1])] : null; };
  canvas.querySelectorAll('button[data-alt-info]').forEach(b => { b.onclick = () => { const ar = getAltRow(b.dataset.altInfo); if (ar) openTorrentInfoModal(ar.hash, ar.title, ar.forum); }; });
  canvas.querySelectorAll('button[data-alt-files]').forEach(b => { b.onclick = () => { const ar = getAltRow(b.dataset.altFiles); if (ar) openTorrentFilesModal(ar.hash, ar.title, ar.forum); }; });
  canvas.querySelectorAll('button[data-alt-mag]').forEach(b => { b.onclick = () => { const ar = getAltRow(b.dataset.altMag); if (ar && ar.hash) { navigator.clipboard.writeText(buildRowMagnetHref(ar)); b.textContent = '✓'; } }; });
}
