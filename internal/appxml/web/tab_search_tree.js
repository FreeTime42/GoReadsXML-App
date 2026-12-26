window.SearchState = { path: [], selected: {}, nodes: [], branchCounts: {}, total: 0, query: '', rows: [], ms: 0, src: '', history: [] };

function normalizeBranchPath(raw) {
  return String(raw || '').split(/\s*(?:>| - )\s*/).map(s => s.trim()).filter(s => s && s !== '__root__').join(' > ');
}

function buildNormalizedHitMap(branchCounts) {
  const map = {};
  const keys = Object.keys(branchCounts || {});
  for (let i = 0; i < keys.length; i++) {
    const cnt = Number(branchCounts[keys[i]] || 0);
    if (cnt <= 0) continue;
    const parts = String(keys[i]).split(/\s*(?:>| - )\s*/).map(s => s.trim()).filter(Boolean);
    let acc = '';
    for (let j = 0; j < parts.length; j++) {
      acc = j === 0 ? parts[j] : (acc + ' > ' + parts[j]);
      map[acc] = (map[acc] || 0) + cnt;
    }
  }
  return map;
}

function toggleSearchBranchSelect(fullPath) {
  if (!fullPath) return;
  if (window.SearchState.selected[fullPath]) delete window.SearchState.selected[fullPath];
  else window.SearchState.selected[fullPath] = true;
}

function buildSearchCrumbHTML(pathArr) {
  const parts = ['<span data-srch-crumb="0" style="cursor:pointer;color:#60a5fa;text-decoration:underline;">Базовые разделы базы</span>'];
  for (let i = 0; i < pathArr.length; i++) {
    const isLast = i === pathArr.length - 1;
    const st = isLast ? 'color:#e6e8ee;cursor:pointer;' : 'color:#60a5fa;text-decoration:underline;cursor:pointer;';
    parts.push('<span data-srch-crumb="' + (i + 1) + '" style="' + st + '">' + escCardHtml(pathArr[i]) + '</span>');
  }
  return parts.join(' <span style="color:#64748b;">›</span> ');
}

function renderSearchTreeHTML() {
  const st = window.SearchState;
  const rawNodes = (st.nodes || []).filter(n => !Array.isArray(n.path) || n.path[n.path.length - 1] !== '__root__');
  const visibleNodes = typeof sortCategoryNodesByName === 'function' ? sortCategoryNodesByName(rawNodes) : rawNodes;
  const selKeys = Object.keys(st.selected).filter(k => st.selected[k]);
  const backBtn = st.path.length > 0 ? '<button id="btn-srch-back" style="background:#1d4ed8;color:#fff;border:none;border-radius:5px;padding:3px 9px;font-size:11px;cursor:pointer">◂ Назад</button>' : '';
  const clearBtn = selKeys.length > 0 ? '<button id="btn-srch-clear-sel" style="background:#991b1b;color:#fff;border:none;border-radius:4px;padding:2px 8px;font-size:10.5px;cursor:pointer">Снять выбор (' + selKeys.length + ')</button>' : '';
  const crumb = buildSearchCrumbHTML(st.path);

  let grid = '';
  if (visibleNodes.length === 0) {
    grid = '<div style="font-size:12px;color:#64748b;padding:8px">Нет подразделов</div>';
  } else {
    const hitMap = st.query.trim() ? buildNormalizedHitMap(st.branchCounts) : {};
        const enriched = visibleNodes.map(n => {
      const nodePath = Array.isArray(n.path) && n.path.length ? n.path : st.path.concat([n.name]);
      const fullPath = normalizeBranchPath(nodePath.join(' > '));
      return { n, fullPath, hitCnt: hitMap[fullPath] || 0 };
    });
    grid = '<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(235px,1fr));gap:6px;max-height:220px;overflow-y:auto;padding-right:2px">';
        enriched.forEach(({ n, fullPath, hitCnt }) => {
      const isExact = !!st.selected[fullPath];
      const isPartial = !isExact && selKeys.some(k => k.startsWith(fullPath + ' > '));
      const checked = isExact ? 'checked' : '';
      const indetAttr = isPartial ? ' data-srch-indet="1"' : '';
      const hasHit = st.query.trim() && hitCnt > 0;
      const hitBadge = hasHit ? '<span style="background:#065f46;color:#6ee7b7;border:1px solid #10b981;border-radius:4px;padding:0 5px;font-size:10px;font-weight:700;flex-shrink:0">+' + hitCnt.toLocaleString('ru-RU') + '</span>' : '';
      const subTag = n.sub_count > 0 ? (' • ' + n.sub_count + ' подразд.') : '';
      const brd = isExact ? '#2563eb' : (isPartial ? '#f59e0b' : (hasHit ? '#10b981' : '#2a303c'));
      const bg = isExact ? '#172554' : (isPartial ? '#271a0c' : (hasHit ? '#0f2922' : '#161b26'));
      const chkAccent = isPartial ? '#f59e0b' : '#2563eb';
      const titleColor = isPartial ? '#fcd34d' : (hasHit ? '#ecfdf5' : '#e6e8ee');
      grid +=
        '<div data-srch-path="' + encodeURIComponent(fullPath) + '" data-srch-sub="' + (n.sub_count || 0) + '" style="background:' + bg + ';border:1px solid ' + brd + ';border-radius:5px;padding:5px 8px;display:flex;align-items:center;gap:6px;cursor:pointer">' +
          '<input type="checkbox" data-srch-chk="' + encodeURIComponent(fullPath) + '"' + indetAttr + ' ' + checked + ' style="cursor:pointer;accent-color:' + chkAccent + ';flex-shrink:0">' +
          '<span style="flex:1;font-size:11.5px;color:' + titleColor + ';font-weight:' + (isExact || isPartial || hasHit ? '600' : '400') + ';overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="' + escCardHtml(fullPath) + '">' + escCardHtml(n.name) + '<span style="color:#60a5fa;font-size:10.5px">' + subTag + '</span></span>' +
          hitBadge + '<span style="font-size:10.5px;color:#60a5fa;flex-shrink:0">' + (n.count || 0).toLocaleString('ru-RU') + '</span>' +
        '</div>';
    });
    grid += '</div>';
  }

  return (
    '<div style="background:#131722;border:1px solid #232a38;border-radius:8px;padding:8px 10px;">' +
      '<div style="display:flex;justify-content:space-between;align-items:center;gap:8px;margin-bottom:8px;border-bottom:1px solid #232a38;padding-bottom:6px">' +
        '<div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap">' + backBtn + '<span style="font-size:12px;font-weight:600;color:#e6e8ee">' + crumb + '</span>' + clearBtn + '</div>' +
        '<span style="font-size:11px;color:#94a3b8;flex-shrink:0">Записей: ' + (st.total || 0).toLocaleString('ru-RU') + '</span>' +
      '</div>' + grid +
    '</div>'
  );
}

function bindSearchTreeEvents(rootEl) {
  const bBtn = document.getElementById('btn-srch-back');
  if (bBtn) bBtn.onclick = () => { window.SearchState.path.pop(); runBaseSearch(false); };
  const cBtn = document.getElementById('btn-srch-clear-sel');
  if (cBtn) cBtn.onclick = () => { window.SearchState.selected = {}; runBaseSearch(false); };
  rootEl.querySelectorAll('[data-srch-crumb]').forEach(el => {
    el.onclick = () => { window.SearchState.path = window.SearchState.path.slice(0, Number(el.dataset.srchCrumb)); runBaseSearch(false); };
  });
    rootEl.querySelectorAll('input[data-srch-chk]').forEach(cb => {
    if (cb.dataset.srchIndet === '1') cb.indeterminate = true;
    cb.onclick = (e) => e.stopPropagation();
    cb.onchange = () => { toggleSearchBranchSelect(decodeURIComponent(cb.dataset.srchChk)); runBaseSearch(false); };
  });
  rootEl.querySelectorAll('div[data-srch-path]').forEach(card => {
    card.onclick = () => {
      const fullPath = decodeURIComponent(card.dataset.srchPath);
      if (Number(card.dataset.srchSub || 0) > 0) { window.SearchState.path = fullPath.split(' > ').filter(Boolean); runBaseSearch(false); }
      else { toggleSearchBranchSelect(fullPath); runBaseSearch(false); }
    };
  });
}
