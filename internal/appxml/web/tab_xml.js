function getCatSelMode(catPath, selected) {
  for (let len = 1; len <= catPath.length; len++) {
    if (selected[catPath.slice(0, len).join(' > ')]) return 'full';
  }
  const prefix = catPath.join(' > ') + ' > ';
  return Object.keys(selected).some(k => selected[k] && k.startsWith(prefix)) ? 'partial' : 'none';
}

function countPartialSubs(catPath, selected) {
  const prefix = catPath.join(' > ') + ' > ';
  const direct = new Set();
  Object.keys(selected).forEach(k => {
    if (selected[k] && k.startsWith(prefix)) {
      const rest = k.slice(prefix.length).split(' > ')[0];
      if (rest && rest !== '__root__') direct.add(rest);
    }
  });
  return direct.size;
}

function toggleCatSelection(targetKey, checked, cats, parentPath, selected) {
  const parts = targetKey.split(' > ');
  for (let len = 1; len < parts.length; len++) {
    const ancKey = parts.slice(0, len).join(' > ');
    if (selected[ancKey]) {
      delete selected[ancKey];
      cats.forEach(c => { selected[(c.path || []).join(' > ')] = true; });
      break;
    }
  }
  Object.keys(selected).forEach(k => { if (k.startsWith(targetKey + ' > ')) delete selected[k]; });
  if (checked) selected[targetKey] = true;
  else delete selected[targetKey];
  if (parentPath.length > 0 && cats.length > 0 && cats.every(c => selected[(c.path || []).join(' > ')])) {
    cats.forEach(c => delete selected[(c.path || []).join(' > ')]);
    selected[parentPath.join(' > ')] = true;
  }
}

function buildXMLCrumbHTML(pathArr) {
  const parts = ['<span data-xml-crumb="0" style="cursor:pointer;color:#60a5fa;text-decoration:underline;">Все разделы</span>'];
  for (let i = 0; i < pathArr.length; i++) {
    const isLast = i === pathArr.length - 1;
    const st = isLast ? 'color:#e2e8f0;cursor:pointer;' : 'color:#60a5fa;text-decoration:underline;cursor:pointer;';
    parts.push('<span data-xml-crumb="' + (i + 1) + '" style="' + st + '">' + escCardHtml(pathArr[i]) + '</span>');
  }
  return parts.join(' <span style="color:#64748b;">›</span> ');
}

function renderXMLTab() {
  const canvas = document.getElementById('tab-canvas');
  if (!canvas) return;
  const idx = window.AppStore.xmlIndex || {};
  const rawCats = idx.categories || [], path = idx.path || [], selected = idx.selected || {};
  const cats = typeof sortCategoryNodesByName === 'function' ? sortCategoryNodesByName(rawCats) : rawCats;
  const selCount = Object.keys(selected).filter(k => selected[k]).length;
  const rootCat = cats.find(c => Array.isArray(c.path) && c.path[c.path.length - 1] === '__root__');
  const backBtn = path.length > 0 ? '<button id="btn-xml-back" style="padding:3px 9px;border-radius:5px;border:1px solid var(--border);background:var(--panel);color:var(--text);font-size:11.5px;cursor:pointer;">← Назад</button>' : '';
  const rootBtn = rootCat ? '<button id="btn-xml-dl-root" style="padding:3px 9px;border-radius:5px;border:none;background:#059669;color:#fff;font-size:11px;font-weight:600;cursor:pointer;">⬇ Скачать темы папки (' + (rootCat.count || 0).toLocaleString('ru-RU') + ')</button>' : '';
  const actBtns = '<div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;">' + rootBtn + '<button id="btn-xml-downloaded" style="padding:3px 9px;border-radius:5px;border:none;background:#047857;color:#fff;font-size:11px;font-weight:600;cursor:pointer;">Выбрать скачанные</button><button id="btn-xml-selall" style="padding:3px 9px;border-radius:5px;border:none;background:#1d4ed8;color:#fff;font-size:11px;font-weight:600;cursor:pointer;">Выбрать все (' + cats.length + ')</button><button id="btn-xml-clear" style="padding:3px 9px;border-radius:5px;border:none;background:#991b1b;color:#fff;font-size:11px;font-weight:600;cursor:pointer;">Снять выбор (' + selCount + ')</button></div>';

  let gridHTML = cats.length === 0 ? '<div style="color:var(--muted);font-size:12.5px;padding:8px 0;">Нет данных разделов. Нажмите «Ускорить» в Слоте 2.</div>' : '<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(255px,1fr));gap:6px;margin-top:8px;">';
  cats.forEach((c, i) => {
    const key = (c.path || []).join(' > '), mode = getCatSelMode(c.path || [], selected);
    const brd = mode === 'full' ? '#15803d' : (mode === 'partial' ? '#d97706' : '#1e293b');
    const bg = mode === 'full' ? '#0f2419' : (mode === 'partial' ? '#1c1917' : '#131722');
    const subTxt = c.sub_count > 0 ? (mode === 'partial' ? (' • ' + countPartialSubs(c.path || [], selected) + '/' + c.sub_count + ' подразд.') : (' • ' + c.sub_count + ' подразд.')) : '';
    const fSaved = Number(c.forum_saved_pages) || 0, fTot = Number(c.forum_total_pages) || 0;
    let grabBadge = '';
    if (fSaved > 0) {
      const isFull = c.sub_count === 0 && fTot > 0 && fSaved >= fTot;
      const bCol = isFull ? '#4ade80' : '#fbbf24';
      const bBg = isFull ? '#052e16' : '#271a04';
      const bBrd = isFull ? '#166534' : '#78350f';
      const bTxt = c.sub_count === 0 ? (fSaved + '/' + (fTot || fSaved)) : (fSaved + ' стр.');
      const bTip = 'Проверено: ' + (c.forum_checked_at || '—') + (c.sub_count === 0 ? (' (страниц: ' + fSaved + ' из ' + (fTot || fSaved) + ')') : (' (скачано страниц: ' + fSaved + ')'));
      grabBadge = '<span title="' + bTip + '" style="font-size:10.5px;font-weight:600;color:' + bCol + ';background:' + bBg + ';border:1px solid ' + bBrd + ';border-radius:4px;padding:1px 5px;white-space:nowrap;">' + bTxt + '</span>';
    }
    gridHTML += '<div data-card-idx="' + i + '" style="background:' + bg + ';border:1px solid ' + brd + ';border-radius:6px;padding:6px 9px;display:flex;align-items:center;gap:8px;cursor:' + (c.sub_count > 0 ? 'pointer' : 'default') + ';"><input type="checkbox" data-cat-key="' + encodeURIComponent(key) + '" data-mode="' + mode + '" ' + (mode === 'full' ? 'checked' : '') + ' style="cursor:pointer;"><div style="flex:1;min-width:0;display:flex;justify-content:space-between;align-items:center;gap:6px;"><div style="font-size:12px;font-weight:500;color:#e2e8f0;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;">' + c.name + (subTxt ? '<span style="color:' + (mode === 'partial' ? '#fbbf24' : '#60a5fa') + ';font-size:11px;">' + subTxt + '</span>' : '') + '</div><div style="display:flex;align-items:center;gap:6px;flex-shrink:0;">' + grabBadge + '<span style="font-size:11px;color:#94a3b8;">' + (c.count || 0).toLocaleString('ru-RU') + '</span></div></div></div>';
  });
  if (cats.length > 0) gridHTML += '</div>';

  canvas.innerHTML = '<div style="display:flex;flex-direction:column;gap:10px;"><div style="border:1px solid #1e293b;border-radius:8px;padding:8px 10px;background:#0f131d;min-height:240px;max-height:52vh;overflow-y:auto;"><div style="display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;"><div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">' + backBtn + '<span style="font-size:12px;color:#94a3b8;font-weight:600;">Темы форума: ' + buildXMLCrumbHTML(path) + '</span></div>' + actBtns + '</div>' + gridHTML + '</div>' + buildXMLConsoleHTML() + '</div>';

  renderXMLConsoleLogs();
  bindXMLConsoleEvents();
  const syncAll = () => { renderXMLTab(); if (typeof renderXMLInfoSlot === 'function') renderXMLInfoSlot(); if (typeof syncForumAutoQueue === 'function') syncForumAutoQueue(); };
  if (document.getElementById('btn-xml-back')) document.getElementById('btn-xml-back').onclick = () => { window.AppStore.xmlIndex.path.pop(); loadXMLIndexState(); };
  canvas.querySelectorAll('[data-xml-crumb]').forEach(el => { el.onclick = () => { window.AppStore.xmlIndex.path = window.AppStore.xmlIndex.path.slice(0, Number(el.dataset.xmlCrumb)); loadXMLIndexState(); }; });
  if (document.getElementById('btn-xml-dl-root') && rootCat) document.getElementById('btn-xml-dl-root').onclick = () => { toggleCatSelection(rootCat.path.join(' > '), true, cats, path, selected); syncAll(); if (typeof startInfoExtract === 'function') startInfoExtract(); };
  if (document.getElementById('btn-xml-downloaded')) document.getElementById('btn-xml-downloaded').onclick = async () => { const res = await fetch('/api/forum/downloaded-branches'); if (!res.ok) return; const data = await res.json(); const next = {}; (data.branches || []).forEach(b => { next[b] = true; }); window.AppStore.xmlIndex.selected = next; syncAll(); };
  if (document.getElementById('btn-xml-selall')) document.getElementById('btn-xml-selall').onclick = () => { cats.forEach(c => toggleCatSelection((c.path || []).join(' > '), true, cats, path, selected)); syncAll(); };
  if (document.getElementById('btn-xml-clear')) document.getElementById('btn-xml-clear').onclick = () => { window.AppStore.xmlIndex.selected = {}; syncAll(); };
  canvas.querySelectorAll('input[data-cat-key]').forEach(cb => { cb.onclick = e => e.stopPropagation(); cb.onchange = () => { toggleCatSelection(decodeURIComponent(cb.dataset.catKey), cb.checked, cats, path, selected); syncAll(); }; });
  canvas.querySelectorAll('div[data-card-idx]').forEach(card => { card.onclick = () => { const c = cats[Number(card.dataset.cardIdx)]; if (c && c.sub_count > 0) { window.AppStore.xmlIndex.path = c.path.slice(); loadXMLIndexState(); } }; });
}
