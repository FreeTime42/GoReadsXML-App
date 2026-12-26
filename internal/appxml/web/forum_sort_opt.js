const FORUM_SORT_MODES = [
  { key: 'date_desc', short: 'Сорт: Дата ↓', full: 'Сорт: Время размещения ↓', sort: '2', order: '' },
  { key: 'date_asc', short: 'Сорт: Дата ↑', full: 'Сорт: Время размещения ↑', sort: '2', order: '1' },
  { key: 'post_desc', short: 'Сорт: Пост ↓', full: 'Сорт: Посл. сообщение ↓', sort: '', order: '' },
  { key: 'post_asc', short: 'Сорт: Пост ↑', full: 'Сорт: Посл. сообщение ↑', sort: '', order: '1' },
  { key: 'name_desc', short: 'Сорт: Имя ↓', full: 'Сорт: Название темы ↓', sort: '1', order: '2' },
  { key: 'name_asc', short: 'Сорт: Имя ↑', full: 'Сорт: Название темы ↑', sort: '1', order: '1' }
];

function getForumSortMode() {
  const saved = localStorage.getItem('forum_grab_sort_mode') || 'date_desc';
  return FORUM_SORT_MODES.find(m => m.key === saved) || FORUM_SORT_MODES[0];
}

function buildForumSortSelectHTML() {
  const cur = getForumSortMode();
  const opts = FORUM_SORT_MODES.map(m =>
    '<option value="' + m.key + '"' + (m.key === cur.key ? ' selected' : '') + ' style="background:#0f172a;color:#e2e8f0">' + m.full + '</option>'
  ).join('');
  return '<select id="btn-forum-sort" title="Порядок сортировки тем при автосборе с форума" style="background:#1e293b;color:#cbd5e1;border:1px solid #334155;border-radius:4px;padding:1px 4px;font-size:10px;height:18px;max-width:132px;cursor:pointer;outline:none">' + opts + '</select>';
}

document.addEventListener('change', (e) => {
  if (e.target && e.target.id === 'btn-forum-sort') {
    localStorage.setItem('forum_grab_sort_mode', e.target.value);
    if (typeof syncForumAutoQueue === 'function') syncForumAutoQueue();
  }
});
