function openTorrentFilesModal(hash, title, forum) {
  let ov = document.getElementById('xml-files-modal');
  if (!ov) {
    ov = document.createElement('div');
    ov.id = 'xml-files-modal';
    ov.style.cssText = 'position:fixed;inset:0;background:rgba(6,8,13,0.82);z-index:9999;display:flex;align-items:center;justify-content:center;padding:18px;';
    ov.onclick = (e) => { if (e.target === ov) ov.remove(); };
    document.body.appendChild(ov);
  }
  ov.innerHTML =
    '<div style="background:#131722;border:1px solid #334155;border-radius:10px;width:100%;max-width:860px;max-height:84vh;display:flex;flex-direction:column;overflow:hidden;box-shadow:0 20px 50px rgba(0,0,0,0.65);">' +
      '<div style="padding:10px 14px;background:#0f131a;border-bottom:1px solid #1e293b;display:flex;justify-content:space-between;align-items:center;gap:10px;">' +
        '<div style="font-size:13px;font-weight:600;color:#e2e8f0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">Файлы: ' + escCardHtml(title || hash) + '</div>' +
        '<button id="btn-close-filesmodal" style="background:#3b1519;color:#fca5a5;border:1px solid #7f1d1d;border-radius:5px;padding:3px 9px;font-size:11px;cursor:pointer;flex-shrink:0;">✕ Закрыть</button>' +
      '</div>' +
      '<div id="filesmodal-body" style="padding:14px;overflow-y:auto;font-size:12px;color:#cbd5e1;">⏳ Чтение списка файлов из архива...</div>' +
    '</div>';
  document.getElementById('btn-close-filesmodal').onclick = () => ov.remove();

  fetch('/api/xml/item?hash=' + encodeURIComponent(hash || '') + '&forum=' + encodeURIComponent(forum || ''))
    .then(r => r.json().then(d => ({ ok: r.ok, d })))
    .then(({ ok, d }) => {
      const body = document.getElementById('filesmodal-body');
      if (!body) return;
      if (!ok || d.error) {
        body.innerHTML = '<div style="color:#fca5a5;">' + escCardHtml(d.error || 'Не удалось загрузить файлы') + '</div>';
        return;
      }
      const files = Array.isArray(d.files) ? d.files : [];
      const fCount = d.files_total || files.length;
      if (files.length === 0) {
        body.innerHTML = '<div style="color:#94a3b8;">Список файлов отсутствует в XML-описании этой раздачи.</div>';
        return;
      }
      body.innerHTML =
        '<div style="display:flex;justify-content:space-between;align-items:center;gap:8px;padding-bottom:8px;border-bottom:1px solid #1e293b;margin-bottom:10px;">' +
          '<span>Всего файлов: <b style="color:#f1f5f9;">' + fCount + '</b> • Общий размер: <b style="color:#34d399;">' + escCardHtml(d.size || '') + '</b></span>' +
          '<button id="btn-copy-fileslist" style="background:#1e293b;color:#cbd5e1;border:1px solid #334155;border-radius:4px;padding:3px 9px;font-size:11px;cursor:pointer;">Копировать список</button>' +
        '</div>' +
        '<pre style="margin:0;font-size:11.5px;color:#cbd5e1;white-space:pre-wrap;word-break:break-word;font-family:Consolas,monospace;line-height:1.45;">' + escCardHtml(files.join('\n')) + '</pre>';
      const cBtn = document.getElementById('btn-copy-fileslist');
      if (cBtn) cBtn.onclick = () => { navigator.clipboard.writeText(files.join('\n')); cBtn.textContent = '✓ Скопировано'; };
    })
    .catch(err => {
      const body = document.getElementById('filesmodal-body');
      if (body) body.innerHTML = '<div style="color:#fca5a5;">' + escCardHtml(String(err)) + '</div>';
    });
}
