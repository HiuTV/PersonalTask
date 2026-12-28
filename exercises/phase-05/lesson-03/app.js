const wait = ms => new Promise(resolve => setTimeout(resolve, ms));
const clock = () => performance.now();

async function order() {
  const events = ['Bắt đầu'];
  const timer = wait(0).then(() => events.push('Timer'));
  Promise.resolve().then(() => events.push('Promise'));
  events.push('Cuối đoạn đồng bộ');
  await timer;
  return events.join(' → ');
}

async function typing() {
  const calls = {direct: [], debounce: [], throttle: []};
  let timer;
  let nextAllowed = 0;
  for (const letter of 'Router') {
    const term = (calls.direct.at(-1) || '') + letter;
    calls.direct.push(term);
    clearTimeout(timer);
    timer = setTimeout(() => calls.debounce.push(term), 300);
    if (clock() >= nextAllowed) {
      calls.throttle.push(term);
      nextAllowed = clock() + 300;
    }
    await wait(100);
  }
  await wait(320);
  return Object.entries(calls).map(([mode, terms]) =>
    mode + ' · ' + terms.length + ' lần · ' + terms.join(', ')).join('\n');
}

async function scenario(mode) {
  let latest = 0;
  let controller;
  let displayed = '';
  const log = [];
  const start = clock();
  async function search(term) {
    const id = ++latest;
    if (mode === 'abort') {
      controller?.abort();
      controller = new AbortController();
    }
    try {
      const response = await fetch('/search?q=' + encodeURIComponent(term),
        {signal: controller?.signal, cache: 'no-store'});
      if (!response.ok) throw new Error('HTTP ' + response.status);
      const data = await response.json();
      log.push(data.term + ' +' + Math.round(clock() - start) + ' ms');
      if (mode === 'unsafe' || id === latest) displayed = data.term;
    } catch (error) {
      if (error.name !== 'AbortError') throw error;
      log.push('Hủy ' + term);
    }
  }
  const first = search('Router');
  await wait(100);
  await Promise.all([first, search('Router WAN')]);
  return log.join(' → ') + '\nHiển thị: ' + displayed;
}

async function race() {
  const lines = [];
  for (const [mode, name] of Object.entries({
    unsafe: 'Ghi mọi kết quả', latest: 'Kiểm tra phiên bản', abort: 'Hủy và kiểm tra'
  })) {
    lines.push(name + '\n' + await scenario(mode));
    document.querySelector('#race').textContent = lines.join('\n\n');
  }
  return lines.join('\n\n');
}

async function measure(yieldOften) {
  const start = clock();
  const timer = wait(0).then(() => Math.round(clock() - start));
  for (let i = 0; i < 40; i++) {
    const until = clock() + 5;
    while (clock() < until) { /* Deliberately block only in this bounded lab. */ }
    if (yieldOften) await wait(0);
  }
  const elapsed = Math.round(clock() - start);
  return 'timer ' + await timer + ' ms · tổng ' + elapsed + ' ms';
}

async function blocking() {
  return 'Chạy liền: ' + await measure(false) + '\nChia nhỏ: ' + await measure(true);
}

const tests = {order, typing, race, blocking};
const buttons = document.querySelectorAll('button');
async function run(names) {
  buttons.forEach(b => b.disabled = true);
  try {
    for (const name of names) {
      const output = document.getElementById(name);
      output.textContent = 'Đang chạy…';
      try {
        output.textContent = await tests[name]();
      } catch (error) {
        output.textContent = 'Lỗi: ' + error.message + '. Kiểm tra server.py.';
      }
    }
  } finally {
    buttons.forEach(b => b.disabled = false);
  }
}
buttons.forEach(b => b.onclick = () => run(b.id === 'all' ? Object.keys(tests) : [b.dataset.test]));
