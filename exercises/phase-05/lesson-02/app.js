const $ = selector => document.querySelector(selector);
const statuses = {todo: 'Cần làm', in_progress: 'Đang làm', done: 'Đã xong'};
const priorities = {high: 'Cao', medium: 'Trung bình', low: 'Thấp'};
const tasks = [
  {title: 'Kiểm tra kết nối WAN', status: 'in_progress', priority: 'high'},
  {title: 'Cấu hình DNS dự phòng', status: 'todo', priority: 'high'},
  {title: 'Đo độ trễ API danh sách task', status: 'todo', priority: 'medium'},
  {title: 'Cập nhật sơ đồ mạng', status: 'todo', priority: 'low'},
  {title: 'Kiểm tra bản sao lưu PostgreSQL', status: 'done', priority: 'medium'},
  {title: 'Tạo môi trường WSL', status: 'done', priority: 'low'}
];
let filter = 'all';

function taskRow(task) {
  const row = $('#row').content.firstElementChild.cloneNode(true);
  const check = row.querySelector('input');
  const select = row.querySelector('select');
  row.querySelector('.task span').textContent = task.title;
  row.dataset.status = task.status;
  row.dataset.priority = task.priority;
  row.querySelector('.priority span').textContent = priorities[task.priority];
  check.checked = task.status === 'done';
  select.setAttribute('aria-label', 'Trạng thái ' + task.title);
  for (const [value, label] of Object.entries(statuses)) {
    select.add(new Option(label, value));
  }
  select.value = task.status;
  function update(status, control) {
    task.status = status;
    render();
    const index = visibleTasks().indexOf(task);
    const target = index < 0 ? $('#filters [aria-pressed=true]') :
      $('#list').children[index].querySelector(control);
    target.focus({preventScroll: true});
  }
  check.onchange = () => update(check.checked ? 'done' : 'todo', 'input');
  select.onchange = () => update(select.value, 'select');
  return row;
}

function visibleTasks() {
  const q = $('#query').value.trim().toLowerCase();
  return tasks.filter(t => (filter === 'all' || t.status === filter)
    && t.title.toLowerCase().includes(q));
}

for (const [key, label] of Object.entries({all: 'Tất cả', ...statuses})) {
  const button = document.createElement('button');
  button.dataset.filter = key;
  button.append(label, document.createElement('span'));
  button.onclick = () => { filter = key; render(); };
  $('#filters').append(button);
}

function render() {
  const done = tasks.filter(t => t.status === 'done').length;
  const percentage = Math.round(done * 100 / tasks.length);
  $('#percent').textContent = percentage + '%';
  $('#ratio').textContent = done + ' / ' + tasks.length + ' công việc';
  $('progress').value = percentage;
  for (const button of $('#filters').children) {
    const key = button.dataset.filter;
    button.setAttribute('aria-pressed', key === filter);
    button.firstElementChild.textContent = tasks.filter(t => key === 'all' || t.status === key).length;
  }
  const visible = visibleTasks();
  $('#list').replaceChildren(...visible.map(taskRow));
  $('#empty').hidden = visible.length > 0;
}

function resetFilters() {
  filter = 'all';
  $('#query').value = '';
  render();
}
$('#clear').onclick = resetFilters;
$('#query').oninput = render;
const dialog = $('dialog');
const form = $('form');
const titleInput = form.elements.namedItem('title');
$('#add').onclick = () => {
  form.reset();
  titleInput.setCustomValidity('');
  dialog.showModal();
};
$('#cancel').onclick = () => dialog.close();
titleInput.oninput = () => titleInput.setCustomValidity('');
form.onsubmit = event => {
  event.preventDefault();
  const title = titleInput.value.trim();
  if (!title) {
    titleInput.setCustomValidity('Hãy nhập tên công việc.');
    titleInput.reportValidity();
    return;
  }
  tasks.unshift({title, priority: form.elements.priority.value, status: 'todo'});
  dialog.close();
  resetFilters();
};
render();
