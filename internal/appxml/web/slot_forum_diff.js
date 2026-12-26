window.AppStore.forumDiff = { ready: false, orange: 0, blue: 0, green: 0, packed: 0, errors: 0, updated_at: '-', scope_label: '' };
let lastForumDiffSig = null;
let forumDiffBusy = false;
let forumDiffPaused = false;

function renderForumDiffSlot() {
  const st = window.AppStore.forumDiff || {};
  const orCnt = Number(st.orange) || 0, blCnt = Number(st.blue) || 0, grCnt = Number(st.green) || 0;
  const pkCnt = Number(st.packed) || 0, errCnt = Number(st.errors) || 0;
  const hasScope = Boolean(st.scope_label);
  const scope = hasScope ? ('Категория: ' + st.scope_label) : 'Вся база форума';
  const hasData = st.ready && (orCnt > 0 || blCnt > 0 || grCnt > 0 || pkCnt > 0);
  const grPart = hasScope ? (' / 🟢 ' + grCnt.toLocaleString('ru-RU') + ' база') : '';
  const valTxt = hasData
    ? ('🟠 ' + orCnt.toLocaleString('ru-RU') + ' новых / 🔵 ' + blCnt.toLocaleString('ru-RU') + ' old' + grPart + ' (готово: ' + pkCnt.toLocaleString('ru-RU') + ')')
    : 'нет данных (соберите карточки)';
    if (false) renderSlotCard(resolveModuleSlot('forum_diff', 6), {
    state: hasData ? 'green' : 'orange',
    btnId: 'btn-forum-diff-refresh',
    btnLbl: hasScope ? '✔ Собрать выбранное' : (hasData ? '✔ Новые и old (форум)' : 'Новые и old (форум)'),
    enabled: true,
    onMain: () => fetch('/api/forum/diff/launch', { method: 'POST' }),
    updatedAt: hasData ? (st.updated_at || '-') : '-',
    value: valTxt,
    desc: forumDiffPaused ? (scope + ' | Пауза (идёт сбор)') : (errCnt > 0 ? (scope + ' | Ошибок: ' + errCnt) : scope),
    footerBtn2: { id: 'btn-forum-diff-recalc', lbl: 'Обновить', onClick: () => loadForumDiffStatus(true) },
    footerBtn: { id: 'btn-forum-diff-folder', lbl: 'Папка', onClick: () => fetch('/api/forum/diff/open', { method: 'POST' }) }
  });
}

function loadForumDiffStatus(force) {
  if (forumDiffBusy && !force) return;
  forumDiffBusy = true;
  if (force) lastForumDiffSig = null;
  const req = force
    ? fetch('/api/forum/diff/status?force=1&_=' + Date.now()).then(r => r.json())
    : fetch('/api/forum/diff/stamp?_=' + Date.now()).then(r => r.json()).then(d => {
        if (d && d.paused) {
          if (!forumDiffPaused) { forumDiffPaused = true; renderForumDiffSlot(); }
          return null;
        }
        if (forumDiffPaused) { forumDiffPaused = false; lastForumDiffSig = null; }
        const sig = d && typeof d.sig === 'string' ? d.sig : '';
        if (sig === lastForumDiffSig) return null;
        lastForumDiffSig = sig;
        return fetch('/api/forum/diff/status?force=1&_=' + Date.now()).then(r => r.json());
      });
  req.then(st => { if (st) { window.AppStore.forumDiff = st; renderForumDiffSlot(); } })
    .catch(() => renderForumDiffSlot())
    .finally(() => { forumDiffBusy = false; });
}

renderForumDiffSlot();
