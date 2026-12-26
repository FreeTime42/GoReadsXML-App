window.AppStore.archive = { ready: false };
window.AppStore.xmlArchive = window.AppStore.archive;

function renderArchiveSlot() {
  const a = window.AppStore.archive || {};
  renderSlotCard(1, {
    state: a.ready ? 'green' : 'red',
    btnId: 'btn-xml-arc-state',
    btnLbl: a.ready ? '✔ Архив готов' : 'Нет .xml.xz',
    enabled: true,
    onMain: loadArchiveStatus,
    updatedAt: a.ready ? a.updated_at : '-',
    value: a.ready ? (a.file_name + ' (' + a.size_gb + ' ГБ)') : 'нет',
    desc: a.ready ? ('Распаковщик: ' + (a.tool || '-')) : (a.error || 'Исходный сжатый дамп раздач (4 ГБ)'),
    footerBtn: { id: 'btn-xml-arc-folder', lbl: 'Папка', onClick: openArchiveFolder }
  });
}

function openArchiveFolder() {
  fetch('/api/xml/archive/open', { method: 'POST' }).catch(() => {});
}

function loadArchiveStatus() {
  fetch('/api/xml/archive')
    .then(r => r.json())
    .then(d => {
      window.AppStore.archive = d || {};
      window.AppStore.xmlArchive = window.AppStore.archive;
      renderArchiveSlot();
      if (typeof renderXMLIndexSlot === 'function') renderXMLIndexSlot();
      if (typeof renderXMLInfoSlot === 'function') renderXMLInfoSlot();
    })
    .catch(() => renderArchiveSlot());
}

loadArchiveStatus();
