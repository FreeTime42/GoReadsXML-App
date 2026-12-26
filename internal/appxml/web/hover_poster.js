window.PosterPreviewCache = window.PosterPreviewCache || {};
window.PosterPreviewFull = window.PosterPreviewFull || {};
window.PosterWarmupInFlight = window.PosterWarmupInFlight || {};
window.PosterHoverTimer = null;
window.PosterHoverHash = '';
window.PosterLastMouse = { x: 0, y: 0 };

window.invalidatePosterPreviewCache = function(hash) {
  const h = String(hash || '').trim().toUpperCase();
  if (!h) return;
  delete window.PosterPreviewCache[h];
  delete window.PosterPreviewFull[h];
};

function ensurePosterTooltip() {
  let el = document.getElementById('xml-hover-poster');
  if (!el) {
    el = document.createElement('div');
    el.id = 'xml-hover-poster';
    el.style.cssText = 'position:fixed;z-index:9998;pointer-events:none;display:none;flex-direction:column;justify-content:space-between;background:#0f131a;border:1px solid #334155;border-radius:8px;padding:8px;box-shadow:0 14px 36px rgba(0,0,0,0.75);min-width:320px;max-width:460px;min-height:33vh;max-height:calc(100vh - 24px);overflow:hidden;box-sizing:border-box;';
    document.body.appendChild(el);
  }
  return el;
}

function positionPosterTooltip(el, clientX, clientY) {
  if (!el || el.style.display === 'none') return;
  const cx = typeof clientX === 'number' ? clientX : window.PosterLastMouse.x;
  const cy = typeof clientY === 'number' ? clientY : window.PosterLastMouse.y;
  window.PosterLastMouse = { x: cx, y: cy };
  const pad = 16;
  const margin = 12;
  const rect = el.getBoundingClientRect();
  const w = rect.width || el.offsetWidth || 280;
  const h = rect.height || el.offsetHeight || 320;
  let x = cx + pad;
  let y = cy + pad;
  if (x + w > window.innerWidth - margin) x = cx - w - pad;
  if (y + h > window.innerHeight - margin) y = cy - h - pad;
  x = Math.max(margin, Math.min(x, window.innerWidth - w - margin));
  y = Math.max(margin, Math.min(y, window.innerHeight - h - margin));
  el.style.left = Math.round(x) + 'px';
  el.style.top = Math.round(y) + 'px';
}

function proxyHostImageURL(u, topicId, hash) {
  const s = String(u || '').trim();
  if (/^https?:\/\/(?:[a-z0-9-]+\.)*(?:fastpic\.(?:ru|org)|imageban\.ru)\//i.test(s)) {
    return '/api/xml/img_proxy?id=' + encodeURIComponent(topicId || '') + '&hash=' + encodeURIComponent(hash || '') + '&url=' + encodeURIComponent(s);
  }
  return s;
}

function isBrokenOrSolidImage(im) {
  if (!im || !im.naturalWidth || !im.naturalHeight) return true;
  if (im.naturalWidth < 80 || im.naturalHeight < 60) return true;
  const ratio = im.naturalWidth / im.naturalHeight;
  if (ratio < 0.4 || ratio > 3.0) return true;
  try {
    const c = document.createElement('canvas');
    c.width = 16;
    c.height = 16;
    const ctx = c.getContext('2d', { willReadFrequently: true });
    if (!ctx) return false;
    ctx.drawImage(im, 0, 0, 16, 16);
    const data = ctx.getImageData(0, 0, 16, 16).data;
    const r0 = data[0], g0 = data[1], b0 = data[2], a0 = data[3];
    for (let i = 4; i < data.length; i += 4) {
      if (Math.abs(data[i] - r0) > 4 || Math.abs(data[i + 1] - g0) > 4 || Math.abs(data[i + 2] - b0) > 4 || Math.abs(data[i + 3] - a0) > 4) {
        return false;
      }
    }
    return true;
  } catch (e) {
    return false;
  }
}

function renderPosterImages(el, imgs, clientX, clientY, hash, topicId) {
  if (!Array.isArray(imgs) || imgs.length === 0) { el.style.display = 'none'; return; }
  const minMainH = Math.max(180, Math.round(window.innerHeight * 0.33) - 96);
  const maxMainH = Math.max(280, Math.min(520, Math.round(window.innerHeight * 0.48)));
  const readyImgs = [];
  const total = imgs.length;
  let checked = 0;

  const paintReady = () => {
    if (hash && window.PosterHoverHash && window.PosterHoverHash !== hash) return;
    if (readyImgs.length === 0) {
      if (checked >= total) {
        if (hash) {
          window.PosterPreviewCache[hash] = [];
          window.PosterPreviewFull[hash] = true;
        }
        el.style.display = 'none';
      } else {
        el.innerHTML = '<div style="font-size:11px;color:#94a3b8;padding:4px 8px;margin:auto;">⏳ Проверка фото: ' + checked + ' / ' + total + '</div>';
        el.style.display = 'flex';
        positionPosterTooltip(el, clientX, clientY);
      }
      return;
    }
    if (hash && checked >= total) {
      window.PosterPreviewCache[hash] = readyImgs.slice();
      window.PosterPreviewFull[hash] = true;
    }
    const thumbs = readyImgs.slice(1, 5).map(u => '<img src="' + u + '" referrerpolicy="no-referrer" style="width:102px;height:68px;object-fit:cover;border-radius:4px;border:1px solid #1e293b;">').join('');
    const strip = thumbs ? ('<div style="display:flex;justify-content:center;gap:6px;margin-top:8px;overflow:hidden;">' + thumbs + '</div>') : '';
    const statusTxt = checked < total
      ? ('Живых: ' + readyImgs.length + ' • Проверено: ' + checked + ' / ' + total)
      : ('Живых фото: ' + readyImgs.length + ' из ' + total);
    el.innerHTML =
      '<div style="flex:1;display:flex;align-items:center;justify-content:center;min-height:' + minMainH + 'px"><img src="' + readyImgs[0] + '" referrerpolicy="no-referrer" style="display:block;max-width:440px;min-height:' + minMainH + 'px;max-height:' + maxMainH + 'px;border-radius:5px;object-fit:contain;margin:0 auto;"></div>' +
      strip + '<div style="font-size:10.5px;color:#64748b;margin-top:5px;text-align:right;">' + statusTxt + '</div>';
    el.style.display = 'flex';
    positionPosterTooltip(el, clientX, clientY);
  };

  paintReady();

  imgs.forEach(rawU => {
    const u = proxyHostImageURL(rawU, topicId, hash);
    const probe = new Image();
    probe.referrerPolicy = 'no-referrer';
    probe.onload = () => {
      checked++;
      if (!isBrokenOrSolidImage(probe) && readyImgs.indexOf(u) === -1) {
        readyImgs.push(u);
      }
      paintReady();
    };
    probe.onerror = () => {
      checked++;
      paintReady();
    };
    probe.src = u;
  });
}

function resolvePosterSource(r) {
  if (!r || !r.info_ready) return { hash: '', forum: '' };
  const alt = Array.isArray(r.alt_versions) && r.alt_versions.length > 0 ? r.alt_versions[0] : null;
  const rawHash = r.hash || (alt && alt.hash) || '';
  const useForum = (alt && alt.forum) || r.forum || '';
  return { hash: String(rawHash).trim().toUpperCase(), forum: useForum };
}

function warmupPosterRow(r) {
  const src = resolvePosterSource(r);
  if (!src.hash) return;
  const hash = src.hash;
  if (window.PosterPreviewFull[hash] || window.PosterWarmupInFlight[hash]) return;
  window.PosterWarmupInFlight[hash] = true;
  const topicId = r.id ? String(r.id) : '';
  fetch('/api/xml/poster?id=' + encodeURIComponent(topicId) + '&hash=' + encodeURIComponent(hash) + '&forum=' + encodeURIComponent(src.forum))
    .then(res => res.json())
    .then(d => {
      const imgs = Array.isArray(d.images) ? d.images : [];
      imgs.slice(0, 5).forEach(rawU => {
        const pre = new Image();
        pre.referrerPolicy = 'no-referrer';
        pre.src = proxyHostImageURL(rawU, topicId, hash);
      });
    })
    .catch(() => {})
    .finally(() => { delete window.PosterWarmupInFlight[hash]; });
}

function hidePosterTooltip() {
  if (window.PosterHoverTimer) { clearTimeout(window.PosterHoverTimer); window.PosterHoverTimer = null; }
  window.PosterHoverHash = '';
  const el = document.getElementById('xml-hover-poster');
  if (el) el.style.display = 'none';
}

function bindHoverPosterRows(rootEl, rows) {
  if (!rootEl || !Array.isArray(rows)) return;
  rootEl.querySelectorAll('[data-hover-idx]').forEach(rowEl => {
    rowEl.onmouseenter = (e) => {
      const idx = Number(rowEl.dataset.hoverIdx);
      const r = rows[idx];
      const src = resolvePosterSource(r);
      if (!src.hash) return;
      const hash = src.hash;
      const topicId = r.id ? String(r.id) : '';
      window.PosterHoverHash = hash;
      window.PosterLastMouse = { x: e.clientX, y: e.clientY };
      if (window.PosterHoverTimer) clearTimeout(window.PosterHoverTimer);
      window.PosterHoverTimer = setTimeout(() => {
        if (window.PosterHoverHash !== hash) return;
        setTimeout(() => {
          warmupPosterRow(rows[idx + 1]);
          warmupPosterRow(rows[idx + 2]);
        }, 250);
        const tip = ensurePosterTooltip();
        if (window.PosterPreviewFull[hash] && window.PosterPreviewCache[hash]) {
          renderPosterImages(tip, window.PosterPreviewCache[hash], undefined, undefined, hash, topicId);
          return;
        }
        tip.innerHTML = '<div style="font-size:11px;color:#94a3b8;padding:4px 8px;">⏳ Проверка фото...</div>';
        tip.style.display = 'block';
        positionPosterTooltip(tip);
        fetch('/api/xml/poster?id=' + encodeURIComponent(topicId) + '&hash=' + encodeURIComponent(hash) + '&forum=' + encodeURIComponent(src.forum))
          .then(res => res.json()).then(d => {
            const imgs = Array.isArray(d.images) ? d.images : [];
            if (imgs.length === 0) {
              window.PosterPreviewCache[hash] = [];
              window.PosterPreviewFull[hash] = true;
            }
            if (window.PosterHoverHash === hash) renderPosterImages(tip, imgs, undefined, undefined, hash, topicId);
          }).catch(() => { if (window.PosterHoverHash === hash) tip.style.display = 'none'; });
      }, 140);
    };
    rowEl.onmousemove = (e) => {
      window.PosterLastMouse = { x: e.clientX, y: e.clientY };
      const tip = document.getElementById('xml-hover-poster');
      if (tip && tip.style.display === 'block') positionPosterTooltip(tip, e.clientX, e.clientY);
    };
    rowEl.onmouseleave = () => hidePosterTooltip();
  });
}
