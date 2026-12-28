const $ = selector => document.querySelector(selector);
const statuses = {todo: 'Cần làm', in_progress: 'Đang làm', done: 'Đã xong'};
const priorities = {high: 'Cao', medium: 'Trung bình', low: 'Thấp'};
const limit = 20;
const dialog = $('dialog');
const form = $('form');
const titleField = form.elements.namedItem('title');
let page = 1, filter = 'all', trash = false;
let controller, timer, editing, saving = false;

// Counts cover all active tasks, regardless of list filters.
let summary, expiresAt = 0;
const changes = typeof BroadcastChannel === 'function' ? new BroadcastChannel('taskflow-changes') : null;
let refreshPending = false;

function refresh() {
  summary = null;
  if (saving) refreshPending = true;
  else if (!document.hidden) load();
}

if (changes) changes.onmessage = refresh;
document.addEventListener('visibilitychange', () => {
  if (!document.hidden) refresh();
});

function notice(message, error = false) {
  $('#notice').dataset.error = String(error);
  $('#notice').textContent = message;
}

async function api(path, {method = 'GET', body, signal} = {}) {
  const response = await fetch('/api/' + path, {
    method, signal, cache: 'no-store',
    headers: body ? {'Content-Type': 'application/json'} : {},
    body: body ? JSON.stringify(body) : undefined
  });
  if (response.status === 204) return;
  const data = await response.json();
  if (!response.ok) {
    const messages = {
      incomplete_subtasks: 'Hãy hoàn thành các việc con trước.',
      active_subtasks: 'Vẫn còn việc con. Hãy xóa các việc con trước.',
      parent_deleted: 'Hãy khôi phục việc cha trước.',
      invalid_input: 'Dữ liệu không hợp lệ.',
      task_not_found: 'Công việc không còn ở đây. Hãy tải lại.',
      database_unavailable: 'Database chưa sẵn sàng. Hãy tải lại để kiểm tra.'
    };
    const message = messages[data.error?.code] || 'Thao tác thất bại.';
    throw new Error(message + ' HTTP ' + response.status + ' · ' + (data.error?.request_id || ''));
  }
  return data;
}

function taskRow(task) {
  const row = $('#row').content.firstElementChild.cloneNode(true);
  const check = row.querySelector('input');
  const select = row.querySelector('select');
  const edit = row.querySelector('.edit');
  const remove = row.querySelector('.remove');
  row.dataset.status = task.status;
  row.dataset.priority = task.priority;
  row.querySelector('.task span').textContent = task.title;
  row.querySelector('.priority span').textContent = priorities[task.priority];
  check.checked = task.status === 'done';
  select.setAttribute('aria-label', 'Trạng thái ' + task.title);
  for (const [key, label] of Object.entries(statuses)) select.add(new Option(label, key));
  select.value = task.status;
  check.disabled = select.disabled = edit.hidden = trash;
  const path = 'tasks/' + task.id;
  function update(status) {
    // Keep the last confirmed state until the API accepts the write.
    check.checked = task.status === 'done';
    select.value = task.status;
    save(path, 'PATCH', {status});
  }
  check.onchange = () => update(check.checked ? 'done' : 'todo');
  select.onchange = () => update(select.value);
  edit.onclick = () => showForm(task);
  remove.textContent = trash ? 'Khôi phục' : 'Xóa';
  remove.onclick = () => {
    if (trash) save(path + '/restore', 'POST');
    else if (confirm('Chuyển “' + task.title + '” vào thùng rác?')) save(path, 'DELETE');
  };
  return row;
}

function render(pageData, counts) {
  const pct = counts.total ? Math.round(100 * counts.done / counts.total) : 0;
  $('#percent').textContent = pct + '%';
  $('#ratio').textContent = counts.done + ' / ' + counts.total + ' công việc';
  $('progress').value = pct;
  for (const button of $('#filters').children) {
    const key = button.dataset.filter;
    button.setAttribute('aria-pressed', filter === key);
    button.firstElementChild.textContent = trash ? '' : counts[key === 'all' ? 'total' : key];
  }
  $('#list').replaceChildren(...pageData.tasks.map(taskRow));
  $('#empty').hidden = pageData.total > 0;
  const filtered = filter !== 'all' || $('#query').value.trim();
  $('#empty span').textContent = filtered ? 'Không có kết quả phù hợp.' :
    trash ? 'Thùng rác trống.' : 'Chưa có công việc. Bấm “Thêm việc” để bắt đầu.';
  $('#clear').hidden = !filtered;
  $('nav').hidden = pageData.total <= limit;
  $('#page').textContent = 'Trang ' + page + ' / ' + Math.ceil(pageData.total / limit);
  $('#prev').disabled = page === 1;
  $('#next').disabled = page * limit >= pageData.total;
}

function cancelRead() {
  clearTimeout(timer);
  controller?.abort();
}

async function load(afterWrite = false) {
  cancelRead();
  controller = new AbortController();
  const signal = controller.signal;
  const params = new URLSearchParams({page, limit, trash, sort: $('#sort').value});
  if (filter !== 'all') params.set('status', filter);
  if ($('#query').value.trim()) params.set('q', $('#query').value.trim());
  $('#trash').setAttribute('aria-pressed', trash);
  $('#trash').textContent = trash ? '‹ Trở về công việc' : 'Thùng rác';
  $('#list').hidden = $('nav').hidden = $('#empty').hidden = true;
  notice(afterWrite ? 'Đã lưu. Đang cập nhật…' : 'Đang tải…');
  try {
    const cached = performance.now() < expiresAt ? summary : null;
    const [data, counts] = await Promise.all([
      api('tasks?' + params, {signal}), cached ?? api('dashboard/summary', {signal})
    ]);
    if (signal.aborted) return;
    if (!Array.isArray(data.tasks) || !Number.isInteger(data.total) ||
        !Number.isInteger(counts.total) || counts.total !== counts.todo + counts.in_progress + counts.done ||
        data.tasks.some(t => !Number.isSafeInteger(t.id) || typeof t.title !== 'string' ||
          !Object.hasOwn(statuses,t.status) || !Object.hasOwn(priorities,t.priority))) {
      throw new Error('Dữ liệu API không đúng định dạng.');
    }
    if (!cached) {
      summary = counts;
      expiresAt = performance.now() + 30000;
    }
    const last = Math.max(1, Math.ceil(data.total / limit));
    if (page > last) { page = last; return load(afterWrite); }
    render(data, counts);
    $('#list').hidden = false;
    notice('');
  } catch (error) {
    if (!signal.aborted) notice((afterWrite ? 'Đã lưu nhưng chưa tải lại được. ' : 'Không tải được dữ liệu. ') + error.message, true);
  }
}

function showForm(task) {
  editing = task;
  form.reset();
  $('#formError').textContent = '';
  $('#createTitle').textContent = task ? 'Sửa công việc' : 'Thêm công việc';
  $('#save').textContent = task ? 'Lưu' : 'Thêm việc';
  titleField.value = task?.title || '';
  form.elements.priority.value = task?.priority || 'medium';
  dialog.showModal();
}

async function save(path, method, body) {
  if (saving) return;
  saving = true;
  summary = null;
  cancelRead();
  $('main').inert = form.inert = true;
  $('#reload').disabled = true;
  const inForm = dialog.open;
  if (inForm) $('#formError').textContent = 'Đang lưu…';
  else notice('Đang lưu…');
  try {
    await api(path, {method, body});
    changes?.postMessage('changed');
    if (inForm) dialog.close();
    if (path === 'tasks') {
      trash = false;
      filter = 'all';
      $('#query').value = '';
      $('#sort').value = '-created_at';
      page = 1;
    }
    await load(true);
  } catch (error) {
    const message = 'Chưa xác nhận lưu. ' + error.message + ' Kiểm tra danh sách trước khi thử lại.';
    if (inForm) $('#formError').textContent = message;
    else notice(message, true);
  } finally {
    saving = false;
    $('main').inert = form.inert = false;
    $('#reload').disabled = false;
    if (refreshPending) {
      refreshPending = false;
      refresh();
    }
  }
}

for (const [key, label] of Object.entries({all: 'Tất cả', ...statuses})) {
  const button = document.createElement('button');
  button.dataset.filter = key;
  button.append(label, document.createElement('span'));
  button.onclick = () => { filter = key; page = 1; load(); };
  $('#filters').append(button);
}
$('#add').onclick = () => showForm(null);
$('#cancel').onclick = () => dialog.close();
dialog.oncancel = event => { if (saving) event.preventDefault(); };
form.onsubmit = event => {
  event.preventDefault();
  const title = titleField.value.trim();
  if (!title) { $('#formError').textContent = 'Hãy nhập tên công việc.'; return; }
  save(editing ? 'tasks/' + editing.id : 'tasks', editing ? 'PATCH' : 'POST',
    {title, priority: form.elements.priority.value});
};
$('#reload').onclick = refresh;
$('#prev').onclick = () => { page--; load(); };
$('#next').onclick = () => { page++; load(); };
$('#sort').onchange = () => { page = 1; load(); };
$('#clear').onclick = () => { filter = 'all'; page = 1; $('#query').value = ''; load(); };
$('#trash').onclick = () => { trash = !trash; $('#clear').click(); };
$('#query').oninput = () => {
  cancelRead();
  page = 1;
  $('#list').hidden = $('nav').hidden = true;
  timer = setTimeout(() => load(), 300);
};
load();
