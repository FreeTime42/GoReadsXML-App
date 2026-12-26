window.ForumBrowseState = { path: [], nodes: [], hasDirect: false, total: 0, page: 1, pages: 0, query: '', sort: 'id', sortDir: 'desc', srcFilter: 'all', rows: [], loaded: false };

function getForumSortParam(st) {
  const base = (st.sort && st.sort !== 'default') ? st.sort : 'id';
  const dir = st.sortDir === 'asc' ? 'asc' : 'desc';
  return base + '_' + dir;
}

function loadForumPage(pageNum) {
  const st = window.ForumBrowseState;
  if (typeof pageNum === 'number' && pageNum >= 1) st.page = pageNum;
  const inp = document.getElementById('forum-filter-inp');
  if (inp) st.query = inp.value;
  const sSel = document.getElementById('forum-sort-sel');
  if (sSel) st.sort = sSel.value;
  const srcSel = document.getElementById('forum-src-sel');
  if (srcSel) st.srcFilter = srcSel.value;
  const url = '/api/forum/browse?path=' + encodeURIComponent(st.path.join(' > ')) +
    '&page=' + st.page + '&limit=100&q=' + encodeURIComponent(st.query) +
    '&sort=' + encodeURIComponent(getForumSortParam(st)) + '&src=' + encodeURIComponent(st.srcFilter || 'all');
  fetch(url).then(r => r.json()).then(d => {
    st.loaded = true;
    st.path = Array.isArray(d.path) ? d.path : st.path;
    st.nodes = Array.isArray(d.nodes) ? d.nodes : [];
    st.hasDirect = !!d.has_direct;
    st.total = d.total || 0;
    st.page = d.page || 1;
    st.pages = d.pages || 0;
    st.rows = Array.isArray(d.rows) ? d.rows : [];
    renderForumTab(true);
  }).catch(() => renderForumTab(true));
}

function buildForumCrumbHTML(pathArr) {
  const parts = ['<span data-f-crumb="0" style="cursor:pointer;color:#60a5fa;text-decoration:underline;">Все разделы</span>'];
  for (let i = 0; i < pathArr.length; i++) {
    const isLast = i === pathArr.length - 1;
    const st = isLast ? 'color:#e2e8f0;cursor:pointer;' : 'color:#60a5fa;text-decoration:underline;cursor:pointer;';
    parts.push('<span data-f-crumb="' + (i + 1) + '" style="' + st + '">' + escCardHtml(pathArr[i]) + '</span>');
  }
  return parts.join(' <span style="color:#64748b;">›</span> ');
}

function buildForumPagerHTML(st, suffix) {
  const curP = st.pages > 0 ? st.page : 0;
  const maxP = st.pages > 0 ? st.pages : 0;
  const prevDis = st.page <= 1 || st.pages <= 1;
  const nextDis = st.page >= st.pages || st.pages <= 1;
  return '<div style="display:flex;align-items:center;gap:6px;flex-shrink:0">' +
    '<button data-f-prev="' + suffix + '" ' + (prevDis ? 'disabled' : '') + ' style="background:#1e293b;color:' + (prevDis ? '#64748b' : '#e2e8f0') + ';border:1px solid #334155;border-radius:4px;padding:3px 9px;font-size:11px;cursor:' + (prevDis ? 'default' : 'pointer') + '">← Пред. 100</button>' +
    '<span style="font-size:11px;color:#94a3b8;min-width:66px;text-align:center;font-variant-numeric:tabular-nums">Стр. ' + curP + ' / ' + maxP + '</span>' +
    '<button data-f-next="' + suffix + '" ' + (nextDis ? 'disabled' : '') + ' style="background:#1e293b;color:' + (nextDis ? '#64748b' : '#e2e8f0') + ';border:1px solid #334155;border-radius:4px;padding:3px 9px;font-size:11px;cursor:' + (nextDis ? 'default' : 'pointer') + '">След. 100 →</button>' +
  '</div>';
}

function buildForumCardRowHTML(r, idx) {
  const mode = r.source || 'xml';
  const hasXML = mode === 'xml' || mode === 'both';
  const hasForum = mode === 'forum' || mode === 'both';
  const alts = Array.isArray(r.alt_versions) ? r.alt_versions : [];
  const isOld = !!r.info_old;
  const titleHtml = r.url
    ? '<a href="' + escCardHtml(r.url) + '" target="_blank" rel="noopener" style="font-size:12px;color:#e2e8f0;font-weight:500;text-decoration:none;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + escCardHtml(r.title) + '</a>'
    : '<span style="font-size:12px;color:#e2e8f0;font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + escCardHtml(r.title) + '</span>';
  const meta = [];
  if (r.id) meta.push('<a href="' + escCardHtml(r.url || ('https://rutracker.org/forum/viewtopic.php?t=' + r.id)) + '" target="_blank" rel="noopener" style="color:#94a3b8;text-decoration:none;font-weight:600">#' + r.id + '</a>');
  if (r.forum) meta.push('<span style="color:#60a5fa">' + escCardHtml(r.forum) + '</span>');
  if (hasForum && r.author) meta.push('<span>' + escCardHtml(r.author) + '</span>');
  const statsHtml = hasForum ? renderAltStatsBadgesHTML(r, true) : '';
    const btnsHtml = buildForumRowBtnsHTML(r, idx, hasXML, isOld);
    return '<div style="background:' + (mode === 'forum' ? '#0d1117' : '#0f131a') + ';border:1px solid ' + (mode === 'both' ? '#1e3a5f' : '#1e293b') + ';border-radius:6px;padding:6px 10px;display:flex;align-items:center;gap:8px">' +
    '<div data-hover-idx="' + idx + '" style="flex:1;min-width:0;cursor:' + (isOld && alts.length > 0 ? 'pointer' : 'default') + '"><div style="display:flex;align-items:center;min-width:0">' + titleHtml + '</div><div style="font-size:10.5px;color:#64748b;margin-top:2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + meta.join(' • ') + '</div></div>' +
    statsHtml + btnsHtml + '</div>' +
    renderVersionsBoxHTML(alts, idx, { state: window.ForumBrowseState, boxPrefix: 'f-alt-box-', infoAttr: 'data-f-cur-info', altPrefix: 'data-f-alt-', padRight: false });
}

function renderForumTopicsHTML() {
  const st = window.ForumBrowseState;
  if (!st.hasDirect && st.rows.length === 0 && !st.query.trim()) return '';
  const sortVal = (st.sort && st.sort !== 'default') ? st.sort : 'id';
  const dirArrow = st.sortDir === 'asc' ? '↑' : '↓';
  const srcVal = st.srcFilter || 'all';
  const sortOpts = [['id', 'Зарегистрирован'], ['title', 'Название темы'], ['downloads', 'Количество скачиваний'], ['seeders', 'Количество сидов'], ['leechers', 'Количество личей'], ['size', 'Размер'], ['old', 'old']].map(o => '<option value="' + o[0] + '"' + (sortVal === o[0] ? ' selected' : '') + '>' + o[1] + '</option>').join('');
  const srcOpts = [['all', 'Всё'], ['archive', 'Архив'], ['forum', 'Форум']].map(o => '<option value="' + o[0] + '"' + (srcVal === o[0] ? ' selected' : '') + '>' + o[1] + '</option>').join('');
  const list = st.rows.length === 0 ? '<div style="font-size:12px;color:#94a3b8;padding:8px 0">Темы не найдены</div>' : '<div style="display:flex;flex-direction:column;gap:5px;margin-top:8px">' + st.rows.map((r, idx) => buildForumCardRowHTML(r, idx)).join('') + '</div>';
  const topPager = buildForumPagerHTML(st, 'top');
  const botPager = st.rows.length > 0 && st.pages > 1 ? '<div style="display:flex;justify-content:flex-end;margin-top:8px">' + buildForumPagerHTML(st, 'bot') + '</div>' : '';
  return '<div style="background:#131722;border:1px solid #1e293b;border-radius:8px;padding:10px;margin-top:10px"><div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap"><span style="font-size:12px;font-weight:600;color:#e2e8f0">Темы раздела <span style="color:#34d399;font-weight:400">(' + st.total.toLocaleString('ru-RU') + ')</span></span><div style="display:flex;align-items:center;gap:5px;flex-wrap:wrap"><input id="forum-filter-inp" value="' + escCardHtml(st.query) + '" placeholder="Название или #ID..." style="background:#0f131a;border:1px solid #334155;border-radius:5px;padding:3px 8px;color:#e2e8f0;font-size:11px;outline:none;width:185px"><div style="display:inline-flex;align-items:stretch"><select id="forum-sort-sel" style="background:#0f131a;border:1px solid #334155;border-radius:5px 0 0 5px;padding:3px 6px;color:#e2e8f0;font-size:11px;outline:none;cursor:pointer">' + sortOpts + '</select><button id="forum-sort-dir" title="Направление сортировки" style="width:22px;padding:0;background:#1e293b;color:#e2e8f0;border:1px solid #334155;border-left:none;border-radius:0 5px 5px 0;font-size:11px;line-height:1;cursor:pointer">' + dirArrow + '</button></div><button id="btn-forum-flt" style="background:#1d4ed8;color:#fff;border:none;border-radius:5px;padding:4px 10px;font-size:11px;cursor:pointer">Найти</button><select id="forum-src-sel" style="background:#0f131a;border:1px solid #334155;border-radius:5px;padding:3px 6px;color:#e2e8f0;font-size:11px;outline:none;cursor:pointer">' + srcOpts + '</select>' + topPager + '</div></div>' + list + botPager + '</div>';
}

function renderForumTab(skipFetch) {
  const canvas = document.getElementById('tab-canvas');
  if (!canvas) return;
  const st = window.ForumBrowseState;
  if (!skipFetch) {
    if (!st.loaded && st.nodes.length === 0) {
      canvas.innerHTML = '<div style="background:#131722;border:1px solid #1e293b;border-radius:8px;padding:10px"><div style="display:flex;align-items:center;gap:8px;margin-bottom:8px"><span style="font-size:12px;font-weight:600;color:#cbd5e1">' + buildForumCrumbHTML(st.path) + '</span></div><div style="font-size:12px;color:#64748b;padding:8px 0">Загрузка разделов форума...</div></div>';
    }
    loadForumPage(st.page || 1);
    if (!st.loaded && st.nodes.length === 0) return;
  }
          const sortedNodes = typeof sortCategoryNodesByName === 'function' ? sortCategoryNodesByName(st.nodes) : (st.nodes || []);
  const backBtn = st.path.length > 0 ? '<button id="btn-forum-back" style="background:#1e293b;color:#e2e8f0;border:1px solid #334155;border-radius:5px;padding:3px 9px;font-size:11px;cursor:pointer">← Назад</button>' : '';
  let grid = sortedNodes.length === 0 ? '' : '<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(250px,1fr));gap:6px;margin-top:8px">';
  sortedNodes.forEach((n, idx) => {
    const iSt = n.info_state || (n.has_info ? 'full' : 'none');
    const brd = iSt === 'full' ? '#14532d' : (iSt === 'partial' ? '#78350f' : '#1e293b');
    const badge = iSt === 'full' ? '<span style="color:#34d399;font-size:10.5px;margin-left:5px">● Info</span>' : (iSt === 'partial' ? '<span style="color:#fbbf24;font-size:10.5px;margin-left:5px">◐ ' + (n.info_done || 0) + '/' + (n.info_total || 0) + '</span>' : '');
    const subTxt = n.sub_count > 0 ? (' • ' + n.sub_count + ' подразд.') : '';
    grid += '<div data-f-node="' + idx + '" style="background:#0f131a;border:1px solid ' + brd + ';border-radius:6px;padding:6px 9px;display:flex;justify-content:space-between;align-items:center;gap:6px;cursor:pointer"><div style="font-size:11.5px;color:#e2e8f0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + escCardHtml(n.name) + '<span style="color:#60a5fa;font-size:10.5px">' + subTxt + '</span>' + badge + '</div><span style="font-size:10.5px;color:#94a3b8;flex-shrink:0">' + (n.count || 0).toLocaleString('ru-RU') + '</span></div>';
  });
  if (sortedNodes.length > 0) grid += '</div>';

  canvas.innerHTML = '<div style="background:#131722;border:1px solid #1e293b;border-radius:8px;padding:10px"><div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">' + backBtn + '<span style="font-size:12px;font-weight:600;color:#cbd5e1">' + buildForumCrumbHTML(st.path) + '</span></div>' + grid + '</div>' + renderForumTopicsHTML();

  if (typeof bindHoverPosterRows === 'function') bindHoverPosterRows(canvas, st.rows);
  const bBtn = document.getElementById('btn-forum-back');
  if (bBtn) bBtn.onclick = () => { st.path.pop(); st.query = ''; loadForumPage(1); };
  canvas.querySelectorAll('[data-f-crumb]').forEach(el => { el.onclick = () => { st.path = st.path.slice(0, Number(el.dataset.fCrumb)); st.query = ''; loadForumPage(1); }; });
  canvas.querySelectorAll('div[data-f-node]').forEach(el => { el.onclick = () => { const n = sortedNodes[Number(el.dataset.fNode)]; if (n && Array.isArray(n.path)) { st.path = n.path.slice(); st.query = ''; loadForumPage(1); } }; });
  const fBtn = document.getElementById('btn-forum-flt');
  if (fBtn) fBtn.onclick = () => loadForumPage(1);
  const fInp = document.getElementById('forum-filter-inp');
  if (fInp) fInp.onkeydown = (e) => { if (e.key === 'Enter') loadForumPage(1); };
      const sSel = document.getElementById('forum-sort-sel');
  if (sSel) sSel.onchange = () => { st.sort = sSel.value; loadForumPage(1); };
  const sDir = document.getElementById('forum-sort-dir');
  if (sDir) sDir.onclick = () => { st.sortDir = st.sortDir === 'asc' ? 'desc' : 'asc'; loadForumPage(1); };
  const srcSel = document.getElementById('forum-src-sel');
  if (srcSel) srcSel.onchange = () => { st.srcFilter = srcSel.value; loadForumPage(1); };
  canvas.querySelectorAll('button[data-f-prev]').forEach(b => { b.onclick = () => { if (st.page > 1) loadForumPage(st.page - 1); }; });
  canvas.querySelectorAll('button[data-f-next]').forEach(b => { b.onclick = () => { if (st.page < st.pages) loadForumPage(st.page + 1); }; });
  canvas.querySelectorAll('button[data-f-files]').forEach(b => { b.onclick = () => { const r = st.rows[Number(b.dataset.fFiles)]; if (r) openTorrentFilesModal(r.hash, r.title, r.forum); }; });
              const openRowInfo = (r) => {
    if (!r) return;
    if (typeof hidePosterTooltip === 'function') hidePosterTooltip();
    const alt = Array.isArray(r.alt_versions) && r.alt_versions.length > 0 ? r.alt_versions[0] : null;
    const useHash = r.hash || (alt && alt.hash) || '';
    const useForum = (alt && alt.forum) || r.forum;
    if (!useHash && (r.url || r.id)) {
      window.open(r.url || ('https://rutracker.org/forum/viewtopic.php?t=' + r.id), '_blank', 'noopener');
      return;
    }
    openTorrentInfoModal(useHash, r.title, useForum);
  };
  canvas.querySelectorAll('button[data-f-info]').forEach(b => { b.onclick = (e) => { e.stopPropagation(); openRowInfo(st.rows[Number(b.dataset.fInfo)]); }; });
  canvas.querySelectorAll('button[data-f-cur-info]').forEach(b => { b.onclick = () => openRowInfo(st.rows[Number(b.dataset.fCurInfo)]); });
  canvas.querySelectorAll('[data-hover-idx]').forEach(el => {
    const idx = Number(el.dataset.hoverIdx);
    const r = st.rows[idx];
    if (r && r.info_old && Array.isArray(r.alt_versions) && r.alt_versions.length > 0) {
      el.onclick = () => {
        if (typeof hidePosterTooltip === 'function') hidePosterTooltip();
        const box = document.getElementById('f-alt-box-' + idx);
        if (box) box.style.display = box.style.display === 'flex' ? 'none' : 'flex';
      };
    }
  });
  canvas.querySelectorAll('button[data-f-mag]').forEach(b => { b.onclick = () => { const r = st.rows[Number(b.dataset.fMag)]; if (r && r.hash) { navigator.clipboard.writeText(buildRowMagnetHref(r)); b.textContent = '✓'; } }; });
  const getAltRow = (key) => { const p = String(key || '').split(':'); const r = st.rows[Number(p[0])]; return r && Array.isArray(r.alt_versions) ? r.alt_versions[Number(p[1])] : null; };
  canvas.querySelectorAll('button[data-f-alt-info]').forEach(b => { b.onclick = () => { const ar = getAltRow(b.dataset.fAltInfo); if (ar) openTorrentInfoModal(ar.hash, ar.title, ar.forum); }; });
  canvas.querySelectorAll('button[data-f-alt-files]').forEach(b => { b.onclick = () => { const ar = getAltRow(b.dataset.fAltFiles); if (ar) openTorrentFilesModal(ar.hash, ar.title, ar.forum); }; });
  canvas.querySelectorAll('button[data-f-alt-mag]').forEach(b => { b.onclick = () => { const ar = getAltRow(b.dataset.fAltMag); if (ar && ar.hash) { navigator.clipboard.writeText(buildRowMagnetHref(ar)); b.textContent = '✓'; } }; });
}
