function decodeSafeEntities(raw) {
  let s = String(raw || '').replace(/&amp;#/g, '&#');
  s = s.replace(/&#(\d+);/g, (_, dec) => {
    const code = Number(dec);
    if (code === 60) return '&lt;';
    if (code === 62) return '&gt;';
    if (code === 38) return '&amp;';
    return (code >= 32 && code <= 1114111) ? String.fromCodePoint(code) : '';
  });
  s = s.replace(/&#x([0-9a-f]+);/gi, (_, hex) => {
    const code = parseInt(hex, 16);
    if (code === 60) return '&lt;';
    if (code === 62) return '&gt;';
    if (code === 38) return '&amp;';
    return (code >= 32 && code <= 1114111) ? String.fromCodePoint(code) : '';
  });
  return s;
}

function formatBBCodePreview(raw) {
  let s = String(raw || '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  s = decodeSafeEntities(s);
    s = s.replace(/\[img=right\](https?:\/\/[^\s\[]+)\[\/img\]/gi, '<img src="$1" loading="lazy" style="float:right;max-width:260px;width:auto;height:auto;max-height:340px;object-fit:contain;border-radius:6px;margin:0 0 10px 14px;border:1px solid #334155;">');
  s = s.replace(/\[img=left\](https?:\/\/[^\s\[]+)\[\/img\]/gi, '<img src="$1" loading="lazy" style="float:left;max-width:260px;width:auto;height:auto;max-height:340px;object-fit:contain;border-radius:6px;margin:0 14px 10px 0;border:1px solid #334155;">');
  s = s.replace(/\[img\](https?:\/\/[^\s\[]+)\[\/img\]/gi, '<img src="$1" loading="lazy" style="max-width:100%;max-height:420px;border-radius:6px;margin:6px 0;display:block;border:1px solid #334155;">');
  s = s.replace(/\[spoiler(?:="([^"]*)")?\]/gi, (_, cap) => '<details style="margin:6px 0;background:#0f131a;border:1px solid #1e293b;border-radius:6px;padding:6px 10px;"><summary style="cursor:pointer;color:#60a5fa;font-weight:600;font-size:11.5px;">' + (cap || 'Спойлер') + '</summary><div style="margin-top:6px;font-family:Consolas,monospace;font-size:11px;line-height:1.2;overflow-x:auto;">');
  s = s.replace(/\[\/spoiler\]/gi, '</div></details>');
  s = s.replace(/\[b\]([\s\S]*?)\[\/b\]/gi, '<b style="color:#f1f5f9;">$1</b>');
  s = s.replace(/\[i\]([\s\S]*?)\[\/i\]/gi, '<i>$1</i>');
  s = s.replace(/\[u\]([\s\S]*?)\[\/u\]/gi, '<u>$1</u>');
  s = s.replace(/\[color=([#a-z0-9]+)\]([\s\S]*?)\[\/color\]/gi, '<span style="color:$1;">$2</span>');
  s = s.replace(/\[url=(https?:\/\/[^\]]+)\]([\s\S]*?)\[\/url\]/gi, '<a href="$1" target="_blank" rel="noopener" style="color:#60a5fa;text-decoration:underline;">$2</a>');
  s = s.replace(/\[url\](https?:\/\/[^\[]+)\[\/url\]/gi, '<a href="$1" target="_blank" rel="noopener" style="color:#60a5fa;text-decoration:underline;">$1</a>');
  s = s.replace(/\[hr\]/gi, '<hr style="border:none;border-top:1px solid #1e293b;margin:8px 0;">');
  s = s.replace(/\[[^\]]+\]/g, '');
  return s.trim();
}

function openTorrentInfoModal(hash, title, forum) {
  const evBtn = window.event && window.event.target && window.event.target.closest ? window.event.target.closest('button') : null;
    if (evBtn && (evBtn.dataset.hitInfo !== undefined || evBtn.dataset.fInfo !== undefined)) {
    const bg = (evBtn.style.backgroundColor || evBtn.style.background || '').toLowerCase();
    const isUnready = bg.indexOf('1d4ed8') !== -1 || bg.indexOf('29, 78, 216') !== -1 || bg.indexOf('d97706') !== -1 || bg.indexOf('217, 119, 6') !== -1;
    if (isUnready && evBtn.textContent.trim().toLowerCase() !== 'old') return;
  }
  let ov = document.getElementById('xml-info-modal');
    if (!ov) {
    ov = document.createElement('div');
    ov.id = 'xml-info-modal';
    ov.style.cssText = 'position:fixed;inset:0;background:rgba(6,8,13,0.82);z-index:9999;display:flex;align-items:center;justify-content:center;padding:18px;';
    ov.onclick = (e) => { if (e.target === ov) ov.remove(); };
    const st = document.createElement('style');
    st.textContent = '#xml-info-modal details img{display:inline-block!important;vertical-align:top;max-width:calc(33.33% - 8px)!important;min-width:190px;max-height:190px!important;margin:4px 8px 4px 0!important;object-fit:contain}';
    document.head.appendChild(st);
    document.body.appendChild(ov);
  }
  ov.innerHTML =
    '<div style="background:#131722;border:1px solid #334155;border-radius:10px;width:100%;max-width:920px;max-height:88vh;display:flex;flex-direction:column;overflow:hidden;box-shadow:0 20px 50px rgba(0,0,0,0.65);">' +
      '<div style="padding:10px 14px;background:#0f131a;border-bottom:1px solid #1e293b;display:flex;justify-content:space-between;align-items:center;gap:10px;">' +
        '<div style="font-size:13px;font-weight:600;color:#e2e8f0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">' + escCardHtml(title || hash) + '</div>' +
        '<button id="btn-close-infomodal" style="background:#3b1519;color:#fca5a5;border:1px solid #7f1d1d;border-radius:5px;padding:3px 9px;font-size:11px;cursor:pointer;flex-shrink:0;">✕ Закрыть</button>' +
      '</div>' +
      '<div id="infomodal-body" style="padding:14px;overflow-y:auto;font-size:12px;color:#cbd5e1;line-height:1.55;">⏳ Чтение карточки Info из архива...</div>' +
    '</div>';
  document.getElementById('btn-close-infomodal').onclick = () => ov.remove();

  fetch('/api/xml/item?hash=' + encodeURIComponent(hash || '') + '&forum=' + encodeURIComponent(forum || ''))
    .then(r => r.json().then(d => ({ ok: r.ok, d })))
    .then(({ ok, d }) => {
      const body = document.getElementById('infomodal-body');
      if (!body) return;
      if (!ok || d.error) { body.innerHTML = '<div style="color:#fca5a5;">' + escCardHtml(d.error || 'Не удалось прочитать Info') + '</div>'; return; }

      const srcTag = d.from_arc ? '<span style="background:#064e3b;color:#34d399;padding:2px 7px;border-radius:4px;font-size:10.5px;font-weight:600;">● Из архива ветки</span>' : '<span style="background:#1e3a8a;color:#93c5fd;padding:2px 7px;border-radius:4px;font-size:10.5px;">Из основного .xml.xz</span>';
      const topicLink = d.id ? '<a href="https://rutracker.org/forum/viewtopic.php?t=' + encodeURIComponent(d.id) + '" target="_blank" rel="noopener" style="background:#1e293b;color:#93c5fd;border:1px solid #334155;border-radius:4px;padding:3px 8px;font-size:11px;text-decoration:none;">Тема #' + escCardHtml(d.id) + '</a>' : '';
      const forumLink = d.forum_id ? '<a href="https://rutracker.org/forum/viewforum.php?f=' + encodeURIComponent(d.forum_id) + '" target="_blank" rel="noopener" style="color:#60a5fa;text-decoration:underline;">' + escCardHtml(d.forum || forum) + ' (#' + escCardHtml(d.forum_id) + ')</a>' : escCardHtml(d.forum || forum);
      const magHref = d.magnet_url || (d.hash ? ('magnet:?xt=urn:btih:' + encodeURIComponent(d.hash) + '&dn=' + encodeURIComponent(d.title || title || '')) : '#');
      const fCount = d.files_total || (d.files ? d.files.length : 0);
      const filesHtml = (d.files && d.files.length > 0) ? '<details style="margin-top:12px;padding:8px 10px;background:#0f131a;border:1px solid #1e293b;border-radius:6px;clear:both;"><summary style="font-size:11.5px;color:#94a3b8;cursor:pointer;font-weight:600;">Файлы в раздаче (' + fCount + ')</summary><pre style="margin:8px 0 0;font-size:11px;color:#cbd5e1;white-space:pre-wrap;font-family:Consolas,monospace;">' + escCardHtml(d.files.join('\n')) + '</pre></details>' : '';
            const olds = Array.isArray(d.old_versions) ? d.old_versions.slice().reverse() : [];
      const oldHtml = olds.length > 0 ? '<details style="margin-top:8px;padding:8px 10px;background:#0f131a;border:1px solid #1e293b;border-radius:6px;clear:both;"><summary style="font-size:11.5px;color:#fbbf24;cursor:pointer;font-weight:600;">Старые версии раздачи (' + olds.length + ')</summary><div style="margin-top:8px;display:flex;flex-direction:column;gap:6px;">' + olds.map((o, idx) => '<div style="display:flex;justify-content:space-between;align-items:center;gap:8px;padding:4px 8px;background:#131722;border-radius:4px;"><div style="min-width:0;"><div style="font-size:11px;color:#e2e8f0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">' + escCardHtml(o.title || o.hash) + '</div><div style="font-size:10px;color:#94a3b8;">' + escCardHtml(o.time || '-') + ' • ' + escCardHtml(o.hash) + '</div></div><button data-old-mag="' + idx + '" style="background:#334155;color:#fff;border:none;border-radius:4px;padding:3px 8px;font-size:10.5px;cursor:pointer;flex-shrink:0;">Magnet</button></div>').join('') + '</div></details>' : '';

      body.innerHTML =
        '<div style="display:flex;flex-wrap:wrap;gap:8px;align-items:center;padding-bottom:9px;border-bottom:1px solid #1e293b;margin-bottom:10px;">' +
          srcTag + '<span>Размер: <b style="color:#f1f5f9;">' + escCardHtml(d.size) + '</b></span><span>Дата: <b style="color:#f1f5f9;">' + escCardHtml(d.reg_date || '-') + '</b></span>' +
          '<div style="margin-left:auto;display:flex;gap:6px;align-items:center;">' + topicLink + '<a href="' + magHref + '" style="background:#6b21a8;color:#fff;border-radius:4px;padding:3px 9px;font-size:11px;text-decoration:none;font-weight:600;">Открыть Magnet</a><button id="btn-modal-magnet" style="background:#1d4ed8;color:#fff;border:none;border-radius:4px;padding:3px 9px;font-size:11px;font-weight:600;cursor:pointer;">Копировать Magnet</button></div>' +
        '</div>' +
        '<div style="font-size:11px;color:#60a5fa;margin-bottom:10px;">' + forumLink + '</div>' +
        '<div style="white-space:pre-wrap;word-break:break-word;overflow:hidden;">' + (formatBBCodePreview(d.content) || 'Описание отсутствует') + '</div>' +
        filesHtml + oldHtml;

                  const isModalImgBad = (im) => {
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
          const px = ctx.getImageData(0, 0, 16, 16).data;
          const r0 = px[0], g0 = px[1], b0 = px[2], a0 = px[3];
          for (let i = 4; i < px.length; i += 4) {
            if (Math.abs(px[i] - r0) > 4 || Math.abs(px[i + 1] - g0) > 4 || Math.abs(px[i + 2] - b0) > 4 || Math.abs(px[i + 3] - a0) > 4) {
              return false;
            }
          }
          return true;
        } catch (e) {
          return false;
        }
      };

      const cleanModalImg = (im) => {
        if (!isModalImgBad(im)) return;
        const det = im.closest('details');
        im.remove();
        if (det && det.querySelectorAll('img').length === 0) {
          const sum = det.querySelector('summary');
          if (sum && !sum.dataset.emptyMarked) {
            sum.dataset.emptyMarked = '1';
            sum.textContent += ' (нет живых изображений)';
            sum.style.color = '#64748b';
          }
        }
      };

                  body.querySelectorAll('img').forEach(im => {
        im.referrerPolicy = 'no-referrer';
        const origSrc = (im.getAttribute('src') || '').trim();
        if (/^https?:\/\/(?:[a-z0-9-]+\.)*(?:fastpic\.(?:ru|org)|imageban\.ru)\//i.test(origSrc)) {
          im.src = '/api/xml/img_proxy?id=' + encodeURIComponent(d.id || '') + '&hash=' + encodeURIComponent(hash || '') + '&url=' + encodeURIComponent(origSrc);
        }
        im.onerror = () => cleanModalImg(im);
        im.onload = () => cleanModalImg(im);
        if (im.complete) cleanModalImg(im);
      });

      const mBtn = document.getElementById('btn-modal-magnet');
      if (mBtn && d.hash) mBtn.onclick = () => { navigator.clipboard.writeText(magHref); mBtn.textContent = '✓ Скопировано'; };
      body.querySelectorAll('button[data-old-mag]').forEach(b => {
        b.onclick = () => { const o = olds[Number(b.dataset.oldMag)]; if (o && o.hash) { navigator.clipboard.writeText('magnet:?xt=urn:btih:' + o.hash + '&tr=' + encodeURIComponent(d.tracker_url || 'http://bt.t-ru.org/ann?magnet')); b.textContent = '✓ Скопировано'; } };
      });
    })
    .catch(err => { const body = document.getElementById('infomodal-body'); if (body) body.innerHTML = '<div style="color:#fca5a5;">' + escCardHtml(String(err)) + '</div>'; });
}
