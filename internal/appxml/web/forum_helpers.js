function sortCategoryNodesByName(nodes) {
  return (nodes || []).slice().sort((a, b) => {
    const an = String(a && a.name || '').trim();
    const bn = String(b && b.name || '').trim();
    const aNew = an.toLowerCase() === 'новинки';
    const bNew = bn.toLowerCase() === 'новинки';
    if (aNew && !bNew) return -1;
    if (!aNew && bNew) return 1;
    return an.localeCompare(bn, 'ru', { sensitivity: 'base' });
  });
}

function buildForumRowBtnsHTML(r, idx, hasXML, isOld) {
  const hasHash = !!String(r && r.hash || '').trim();
  const canInfo = hasXML || hasHash || !!(r && (r.url || r.id));
  const szLbl = escCardHtml((r && r.size) || 'Файлы');
    const infoBg = isOld ? '#1d4ed8' : (r && r.info_ready ? '#15803d' : '#d97706');
  const infoLbl = isOld ? 'old' : 'Info';
  const greenBg = r && r.info_ready ? '#15803d' : '#1d4ed8';
  const infoBtn = canInfo
    ? '<button data-f-info="' + idx + '" style="background:' + infoBg + ';color:#fff;border:1px solid transparent;border-radius:4px;padding:3px 0;width:44px;text-align:center;font-size:11px;font-weight:600;cursor:pointer;flex-shrink:0">' + infoLbl + '</button>'
    : '<button disabled style="background:#1e293b;color:#64748b;border:1px solid #334155;border-radius:4px;padding:3px 0;width:44px;text-align:center;font-size:11px;font-weight:600;cursor:default;flex-shrink:0">Info</button>';
  const filesBtn = (hasXML && hasHash)
    ? '<button data-f-files="' + idx + '" style="background:' + greenBg + ';color:#fff;border:1px solid transparent;border-radius:4px;padding:3px 6px;width:78px;text-align:center;font-size:11px;font-weight:600;cursor:pointer;flex-shrink:0;font-variant-numeric:tabular-nums">' + szLbl + '</button>'
    : '<span style="background:#1e293b;color:#94a3b8;border:1px solid #334155;border-radius:4px;padding:3px 6px;width:78px;text-align:center;font-size:11px;font-weight:600;flex-shrink:0;font-variant-numeric:tabular-nums">' + szLbl + '</span>';
  const magBox = hasHash
    ? '<div style="display:inline-flex;align-items:stretch;width:82px;flex-shrink:0"><a href="' + buildRowMagnetHref(r) + '" style="flex:1;justify-content:center;background:#6b21a8;color:#fff;border-radius:4px 0 0 4px;padding:3px 6px;font-size:11px;font-weight:600;text-decoration:none;display:inline-flex;align-items:center">Magnet</a><button data-f-mag="' + idx + '" style="width:26px;background:#1d4ed8;color:#fff;border:none;border-left:1px solid rgba(255,255,255,0.2);border-radius:0 4px 4px 0;padding:3px 0;font-size:11px;font-weight:600;cursor:pointer">📋</button></div>'
    : '<div style="display:inline-flex;align-items:stretch;width:82px;flex-shrink:0"><button disabled title="Нет Magnet-ссылки" style="flex:1;background:#1e293b;color:#64748b;border:1px solid #334155;border-radius:4px 0 0 4px;padding:3px 6px;font-size:11px;font-weight:600;cursor:default">Magnet</button><button disabled style="width:26px;background:#1e293b;color:#64748b;border:1px solid #334155;border-left:none;border-radius:0 4px 4px 0;padding:3px 0;font-size:11px;cursor:default">📋</button></div>';
  return infoBtn + filesBtn + magBox;
}
