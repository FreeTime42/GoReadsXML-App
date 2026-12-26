window.ModuleSlotMap = Object.assign({
  archive: 1,
  index: 2,
  info: 3,
  forum: 4,
  forum_cards: 5,
    steam: 7,
  img_cache: 9
}, window.ModuleSlotMap || {});

function resolveModuleSlot(moduleId, fallbackSlot) {
  const n = Number(window.ModuleSlotMap && window.ModuleSlotMap[moduleId]);
  return (n >= 1 && n <= 9) ? n : fallbackSlot;
}

function escCardHtml(s) {
  return String(s || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function formatButtonEta(pct, startedAt) {
  const p = Number(pct) || 0;
  if (p < 1.5 || !startedAt) return Math.round(p) + '%';
  const elapsedSec = (Date.now() - startedAt) / 1000;
  if (elapsedSec < 1) return Math.round(p) + '%';
  const remSec = Math.max(1, Math.round(elapsedSec * (100 - p) / p));
  const m = Math.floor(remSec / 60);
  const s = remSec % 60;
  const etaTxt = m > 0 ? (m + 'м ' + s + 'с') : (s + 'с');
  return Math.round(p) + '% • ~' + etaTxt;
}

function buildMainBtnInnerHtml(cfg) {
  const lCol = cfg.btnLeftColor ? ('color:' + cfg.btnLeftColor + ';opacity:1;font-weight:700;') : 'opacity:0.9;font-weight:500;';
  const lTxt = cfg.btnLeft ? ('<span data-btn-part="left" style="font-size:10.5px;' + lCol + 'overflow:hidden;text-overflow:ellipsis;text-align:left">' + escCardHtml(cfg.btnLeft) + '</span>') : '';
  const rTxt = cfg.btnRight ? ('<span data-btn-part="right" style="font-size:10px;opacity:0.9;font-weight:500;overflow:hidden;text-overflow:ellipsis;text-align:right">' + escCardHtml(cfg.btnRight) + '</span>') : '';
  if (!lTxt && !rTxt) {
    return '<span data-btn-part="center" style="overflow:hidden;text-overflow:ellipsis">' + escCardHtml(cfg.btnLbl) + '</span>';
  }
  return '<span style="display:grid;grid-template-columns:1fr auto 1fr;align-items:center;gap:6px;width:100%">' +
    (lTxt || '<span></span>') +
    '<span data-btn-part="center" style="text-align:center">' + escCardHtml(cfg.btnLbl) + '</span>' +
    (rTxt || '<span></span>') +
  '</span>';
}

function renderSlotCard(slotNum, cfg) {
  const slot = document.querySelector('.module-slot[data-slot="' + slotNum + '"]');
  if (!slot) return;

  const state = cfg.state || 'red';
  const hasProg = typeof cfg.progress === 'number';
  const pctClamped = hasProg ? Math.max(0, Math.min(100, Math.round(cfg.progress))) : 0;
  const stCol = state === 'green' ? '#15803d' : (state === 'orange' ? '#d97706' : '#b91c1c');
  const brdCol = state === 'green' ? '#1d5c43' : (state === 'orange' ? '#78350f' : '#7f1d1d');
  const btnBg = hasProg
    ? ('linear-gradient(90deg, #ea580c ' + pctClamped + '%, #7c2d12 ' + pctClamped + '%)')
    : (cfg.enabled ? stCol : '#1e293b');
  const btnFg = (cfg.enabled || hasProg) ? '#fff' : (state === 'green' ? '#4ade80' : '#f87171');

    const sig = [state, cfg.btnId, cfg.btnLbl, cfg.btnLeft || '', cfg.btnLeftColor || '', cfg.btnRight || '', cfg.enabled ? 1 : 0, hasProg ? pctClamped : -1, cfg.updatedAt, cfg.value, cfg.resetId, cfg.desc, cfg.extraBtn ? (cfg.extraBtn.id + ':' + cfg.extraBtn.lbl + ':' + (cfg.extraBtn.fg || '') + ':' + (cfg.extraBtn.disabled ? 1 : 0)) : '', cfg.footerBtn ? cfg.footerBtn.lbl : ''].join('|');
  const existingBtn = document.getElementById(cfg.btnId);
  if (existingBtn && slot.dataset.sig === sig) {
    if (cfg.onMain) existingBtn.onclick = cfg.onMain;
    return;
  }

  const structSig = [cfg.btnId, cfg.extraBtn ? cfg.extraBtn.id : '', cfg.resetId || '', cfg.footerBtn ? cfg.footerBtn.id : ''].join('|');
  if (existingBtn && slot.dataset.structSig === structSig) {
    slot.dataset.sig = sig;
    slot.style.borderColor = brdCol;
    existingBtn.disabled = !cfg.enabled;
    existingBtn.style.background = btnBg;
    existingBtn.style.color = btnFg;
    existingBtn.style.cursor = cfg.enabled ? 'pointer' : (hasProg ? 'default' : 'not-allowed');
    existingBtn.style.opacity = (cfg.enabled || hasProg) ? '1' : '0.88';
    existingBtn.innerHTML = buildMainBtnInnerHtml(cfg);
    if (cfg.onMain) existingBtn.onclick = cfg.onMain;
        if (cfg.extraBtn) {
      const eb = document.getElementById(cfg.extraBtn.id);
      if (eb) {
        eb.disabled = !!cfg.extraBtn.disabled;
        eb.style.background = cfg.extraBtn.bg;
        eb.style.color = cfg.extraBtn.fg || '#fff';
        eb.style.opacity = cfg.extraBtn.fg ? '1' : (cfg.extraBtn.disabled ? '0.75' : '1');
        eb.textContent = cfg.extraBtn.lbl;
        if (cfg.extraBtn.onClick) eb.onclick = cfg.extraBtn.onClick;
      }
    }
    slot.querySelectorAll('[data-slot-field]').forEach(sp => {
      const k = sp.getAttribute('data-slot-field');
      if (k === 'date') sp.textContent = cfg.updatedAt || '-';
      if (k === 'val') { sp.textContent = cfg.value || 'нет'; sp.title = cfg.value || 'нет'; }
      if (k === 'desc') sp.textContent = cfg.desc || '';
    });
    return;
  }

  slot.dataset.sig = sig;
  slot.dataset.structSig = structSig;
  const disAttr = cfg.enabled ? '' : ' disabled';
  const curAttr = cfg.enabled ? 'cursor:pointer;' : (hasProg ? 'cursor:default;opacity:1;' : 'cursor:not-allowed;opacity:0.88;');
  const mainBtn = '<button id="' + cfg.btnId + '"' + disAttr + ' style="flex:1;min-width:0;background:' + btnBg + ';color:' + btnFg + ';border:none;border-radius:5px;padding:5px 8px;font-size:11px;font-weight:600;' + curAttr + 'white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + buildMainBtnInnerHtml(cfg) + '</button>';
      const exDis = cfg.extraBtn && cfg.extraBtn.disabled ? ' disabled' : '';
  const exOp = cfg.extraBtn && cfg.extraBtn.fg ? 'opacity:1;' : (cfg.extraBtn && cfg.extraBtn.disabled ? 'opacity:0.75;' : '');
  const exCur = (cfg.extraBtn && cfg.extraBtn.disabled ? 'cursor:not-allowed;' : 'cursor:pointer;') + exOp;
  const exFg = (cfg.extraBtn && cfg.extraBtn.fg) ? cfg.extraBtn.fg : '#fff';
  const exFlex = (cfg.extraBtn && cfg.extraBtn.flex) ? cfg.extraBtn.flex : '0 0 auto';
  const extraBtn = cfg.extraBtn ? '<button id="' + cfg.extraBtn.id + '"' + exDis + ' style="flex:' + exFlex + ';min-width:0;background:' + cfg.extraBtn.bg + ';color:' + exFg + ';border:none;border-radius:5px;padding:5px 10px;font-size:11px;font-weight:700;' + exCur + 'white-space:nowrap;overflow:hidden;text-overflow:ellipsis">' + escCardHtml(cfg.extraBtn.lbl) + '</button>' : '';
    const resetHtml = cfg.resetId ? '<button id="' + cfg.resetId + '" style="background:#3b1519;color:#fca5a5;border:1px solid #7f1d1d;border-radius:4px;padding:1px 6px;font-size:10px;cursor:pointer;flex-shrink:0">Сбросить</button>' : '';
    const fBtn2Html = cfg.footerBtn2 ? (cfg.footerBtn2.html || ('<button id="' + cfg.footerBtn2.id + '" style="background:#1e293b;color:#cbd5e1;border:1px solid #334155;border-radius:4px;padding:1px 7px;font-size:10px;cursor:pointer;flex-shrink:0">' + escCardHtml(cfg.footerBtn2.lbl) + '</button>')) : '';
  const footerBtnHtml = cfg.footerBtn ? '<button id="' + cfg.footerBtn.id + '" style="background:#1e293b;color:#cbd5e1;border:1px solid #334155;border-radius:4px;padding:1px 7px;font-size:10px;cursor:pointer;flex-shrink:0">' + escCardHtml(cfg.footerBtn.lbl) + '</button>' : '';
  const footRight = (fBtn2Html || footerBtnHtml) ? ('<div style="display:flex;align-items:center;gap:4px;flex-shrink:0">' + fBtn2Html + footerBtnHtml + '</div>') : '';

  slot.style.borderColor = brdCol;
  slot.style.background = '#131722';
  slot.innerHTML =
    '<div style="padding:6px 8px;display:flex;flex-direction:column;gap:4px;height:100%;justify-content:space-between;">' +
      '<div style="display:flex;gap:5px;width:100%">' + mainBtn + extraBtn + '</div>' +
      '<div style="display:flex;justify-content:space-between;align-items:center;font-size:10.5px;color:#94a3b8"><span>Дата:</span><span data-slot-field="date" style="color:#e6e8ee;font-weight:500">' + escCardHtml(cfg.updatedAt || '-') + '</span></div>' +
      '<div style="display:flex;justify-content:space-between;align-items:center;gap:6px;min-height:18px"><span data-slot-field="val" style="font-size:11px;color:#cbd5e1;font-weight:500;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="' + escCardHtml(cfg.value || 'нет') + '">' + escCardHtml(cfg.value || 'нет') + '</span>' + resetHtml + '</div>' +
      '<div style="display:flex;justify-content:space-between;align-items:center;gap:6px;font-size:10px;color:#64748b;border-top:1px solid #1e2433;padding-top:3px"><span data-slot-field="desc" style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + escCardHtml(cfg.desc || '') + '</span>' + footRight + '</div>' +
    '</div>';

    if (cfg.onMain && document.getElementById(cfg.btnId)) document.getElementById(cfg.btnId).onclick = cfg.onMain;
  if (cfg.extraBtn && cfg.extraBtn.onClick && document.getElementById(cfg.extraBtn.id)) document.getElementById(cfg.extraBtn.id).onclick = cfg.extraBtn.onClick;
  if (cfg.resetId && cfg.onReset && document.getElementById(cfg.resetId)) bindThreeClickReset(document.getElementById(cfg.resetId), cfg.onReset);
  if (cfg.footerBtn2 && cfg.footerBtn2.onClick && document.getElementById(cfg.footerBtn2.id)) document.getElementById(cfg.footerBtn2.id).onclick = cfg.footerBtn2.onClick;
  if (cfg.footerBtn && cfg.footerBtn.onClick && document.getElementById(cfg.footerBtn.id)) document.getElementById(cfg.footerBtn.id).onclick = cfg.footerBtn.onClick;
}

function bindThreeClickReset(btn, onReset) {
  let clicks = 0;
  let timer = null;
  const restore = () => {
    clicks = 0;
    btn.textContent = 'Сбросить';
    btn.style.background = '#3b1519';
    btn.style.color = '#fca5a5';
    btn.style.borderColor = '#7f1d1d';
  };
  btn.onclick = () => {
    clicks++;
    if (timer) clearTimeout(timer);
    if (clicks === 1) {
      btn.textContent = 'Сбросить (1/3)';
      btn.style.background = '#7c2d12';
      btn.style.color = '#fed7aa';
      btn.style.borderColor = '#ea580c';
      timer = setTimeout(restore, 4000);
      return;
    }
    if (clicks === 2) {
      btn.textContent = 'Сбросить (2/3)';
      btn.style.background = '#991b1b';
      btn.style.color = '#fff';
      btn.style.borderColor = '#ef4444';
      timer = setTimeout(restore, 4000);
      return;
    }
        restore();
    onReset();
  };
}

function buildRowMagnetHref(r) {
  if (!r || !r.hash) return '#';
  return 'magnet:?xt=urn:btih:' + encodeURIComponent(r.hash) + '&dn=' + encodeURIComponent(r.title || '') + '&tr=' + encodeURIComponent('http://bt.t-ru.org/ann?magnet');
}

function renderAltStatsBadgesHTML(row, hasStats) {
  if (!hasStats) {
    return '<div style="display:flex;align-items:center;gap:4px;flex-shrink:0;font-size:11px;font-weight:700;font-variant-numeric:tabular-nums">' +
      '<span style="display:inline-flex;align-items:center;justify-content:center;width:62px;white-space:nowrap;background:#0f172a;color:#475569;border:1px solid #1e293b;border-radius:4px;padding:2px 4px">—</span>' +
      '<span style="display:inline-flex;align-items:center;justify-content:center;width:62px;white-space:nowrap;background:#0f172a;color:#475569;border:1px solid #1e293b;border-radius:4px;padding:2px 4px">—</span>' +
      '<span style="display:inline-flex;align-items:center;justify-content:center;width:74px;white-space:nowrap;background:#0f172a;color:#475569;border:1px solid #1e293b;border-radius:4px;padding:2px 4px">—</span>' +
    '</div>';
  }
  return '<div style="display:flex;align-items:center;gap:4px;flex-shrink:0;font-size:11px;font-weight:700;font-variant-numeric:tabular-nums">' +
    '<span title="Сиды" style="display:inline-flex;align-items:center;justify-content:center;width:62px;white-space:nowrap;background:#052e16;color:#4ade80;border:1px solid #166534;border-radius:4px;padding:2px 4px">▲ ' + (row.seeders || 0) + '</span>' +
    '<span title="Пиры" style="display:inline-flex;align-items:center;justify-content:center;width:62px;white-space:nowrap;background:#450a0a;color:#f87171;border:1px solid #991b1b;border-radius:4px;padding:2px 4px">▼ ' + (row.leechers || 0) + '</span>' +
    '<span title="Скачано" style="display:inline-flex;align-items:center;justify-content:center;width:74px;white-space:nowrap;background:#0f172a;color:#93c5fd;border:1px solid #1e3a8a;border-radius:4px;padding:2px 4px">⬇ ' + (row.downloads || 0) + '</span>' +
  '</div>';
}

function fmtCardShortBranchSub(row, idColor, brColor) {
  if (!row) return '';
  const bits = [];
  if (row.id) {
    const href = row.url || ('https://rutracker.org/forum/viewtopic.php?t=' + row.id);
    bits.push('<a href="' + escCardHtml(href) + '" target="_blank" rel="noopener" style="color:' + idColor + ';text-decoration:none;font-weight:600">#' + row.id + '</a>');
  }
  const parts = String(row.forum || '').split(/\s*(?:>| - |\\|\/)\s*/).map(s => s.trim()).filter(Boolean);
  const bLast = parts.length > 0 ? parts[parts.length - 1] : '';
  if (row.forum_id && bLast) {
    bits.push('<span style="color:' + brColor + '">#' + row.forum_id + '_' + escCardHtml(bLast) + '</span>');
  } else if (row.forum_id) {
    bits.push('<span style="color:' + brColor + '">#' + row.forum_id + '</span>');
  } else if (bLast) {
    bits.push('<span style="color:' + brColor + '">' + escCardHtml(bLast) + '</span>');
  }
  return bits.join(' ');
}

function renderVersionsBoxHTML(alts, idx, opts) {
  if (!Array.isArray(alts) || alts.length === 0) return '';
  const cfg = opts || {};
  const st = cfg.state || null;
  const cur = (st && st.rows && st.rows[idx]) || null;
  const fSz = cur ? escCardHtml(cur.size || '—') : '—';
  const padEnd = cfg.padRight ? '<span style="width:27px;flex-shrink:0"></span>' : '';
  const fLink = cur && cur.url
    ? '<a href="' + escCardHtml(cur.url) + '" target="_blank" rel="noopener" style="display:inline-flex;align-items:center;justify-content:center;background:#1e3a8a;color:#93c5fd;border:1px solid #2563eb;text-decoration:none;border-radius:4px;padding:3px 0;width:82px;font-size:11px;font-weight:600;flex-shrink:0">Тема ↗</a>'
    : '<button disabled style="background:#1e293b;color:#64748b;border:1px solid #334155;border-radius:4px;padding:3px 0;width:82px;text-align:center;font-size:11px;font-weight:600;cursor:default;flex-shrink:0">Тема</button>';
  const fInfoBtn = cur && cur.hash
    ? '<button ' + cfg.infoAttr + '="' + idx + '" style="background:#1d4ed8;color:#fff;border:1px solid transparent;border-radius:4px;padding:3px 0;width:44px;text-align:center;font-size:11px;font-weight:600;cursor:pointer;flex-shrink:0">Info</button>'
    : (cur && cur.url
      ? '<a href="' + escCardHtml(cur.url) + '" target="_blank" rel="noopener" style="display:inline-flex;align-items:center;justify-content:center;background:#1d4ed8;color:#fff;border-radius:4px;padding:3px 0;width:44px;font-size:11px;font-weight:600;text-decoration:none;flex-shrink:0">Info</a>'
      : '<button disabled style="background:#1e293b;color:#64748b;border:1px solid #334155;border-radius:4px;padding:3px 0;width:44px;text-align:center;font-size:11px;font-weight:600;cursor:default;flex-shrink:0">Info</button>');
  const forumTag = '<span style="display:inline-flex;align-items:center;justify-content:center;width:54px;background:#172554;color:#60a5fa;border:1px solid #1d4ed8;border-radius:4px;padding:2px 4px;font-size:10.5px;font-weight:700;flex-shrink:0">форум</span>';
  const forumBlock = cur
    ? '<div style="background:#0d1320;border:1px solid #1e3a5f;border-left:3px solid #3b82f6;border-radius:5px;padding:6px 10px;display:flex;align-items:center;gap:8px">' +
        '<div style="flex:1;min-width:0">' +
          '<div style="font-size:11.5px;color:#f1f5f9;line-height:1.35;word-break:break-word">' + escCardHtml(cur.title || '') + '</div>' +
          '<div style="font-size:10.5px;margin-top:2px">' + fmtCardShortBranchSub(cur, '#93c5fd', '#60a5fa') + '</div>' +
        '</div>' +
        forumTag +
        renderAltStatsBadgesHTML(cur, true) +
        fInfoBtn +
        '<span style="background:#1e293b;color:#94a3b8;border:1px solid #334155;border-radius:4px;padding:3px 6px;width:78px;text-align:center;font-size:11px;font-weight:600;flex-shrink:0;font-variant-numeric:tabular-nums">' + fSz + '</span>' +
        fLink + padEnd +
      '</div>'
    : '';
  const items = alts.map((ar, aIdx) => {
    const bg = ar.info_ready ? '#15803d' : '#1d4ed8';
    const sz = escCardHtml(ar.size || '—');
    const mag = buildRowMagnetHref(ar);
    const hasXmlStats = (ar.seeders || 0) > 0 || (ar.leechers || 0) > 0 || (ar.downloads || 0) > 0;
    const arcTag = '<span style="display:inline-flex;align-items:center;justify-content:center;width:54px;background:#052e16;color:#34d399;border:1px solid #15803d;border-radius:4px;padding:2px 4px;font-size:10.5px;font-weight:700;flex-shrink:0">архив</span>';
    return '<div style="background:#0b1116;border:1px solid #1e293b;border-left:3px solid #15803d;border-radius:5px;padding:6px 10px;display:flex;align-items:center;gap:8px">' +
      '<div style="flex:1;min-width:0">' +
        '<div style="font-size:11.5px;color:#cbd5e1;line-height:1.35;word-break:break-word">' + escCardHtml(ar.title) + '</div>' +
        '<div style="font-size:10.5px;margin-top:2px">' + fmtCardShortBranchSub(ar, '#6ee7b7', '#34d399') + '</div>' +
      '</div>' +
      arcTag +
      renderAltStatsBadgesHTML(ar, hasXmlStats) +
      '<button ' + cfg.altPrefix + 'info="' + idx + ':' + aIdx + '" style="background:' + bg + ';color:#fff;border:1px solid transparent;border-radius:4px;padding:3px 0;width:44px;text-align:center;font-size:11px;font-weight:600;cursor:pointer;flex-shrink:0">Info</button>' +
      '<button ' + cfg.altPrefix + 'files="' + idx + ':' + aIdx + '" style="background:' + bg + ';color:#fff;border:1px solid transparent;border-radius:4px;padding:3px 6px;width:78px;text-align:center;font-size:11px;font-weight:600;cursor:pointer;flex-shrink:0;font-variant-numeric:tabular-nums">' + sz + '</button>' +
      '<div style="display:inline-flex;align-items:stretch;width:82px;flex-shrink:0"><a href="' + mag + '" style="flex:1;justify-content:center;background:#6b21a8;color:#fff;border-radius:4px 0 0 4px;padding:3px 6px;font-size:11px;font-weight:600;text-decoration:none;display:inline-flex;align-items:center">Magnet</a><button ' + cfg.altPrefix + 'mag="' + idx + ':' + aIdx + '" style="width:26px;background:#1d4ed8;color:#fff;border:none;border-left:1px solid rgba(255,255,255,0.2);border-radius:0 4px 4px 0;padding:3px 0;font-size:11px;font-weight:600;cursor:pointer">📋</button></div>' +
      padEnd +
    '</div>';
  }).join('');
  return '<div id="' + cfg.boxPrefix + idx + '" style="display:none;flex-direction:column;gap:4px;margin:4px 0 2px 18px;padding-left:8px;border-left:1px dashed #334155">' + forumBlock + items + '</div>';
}
