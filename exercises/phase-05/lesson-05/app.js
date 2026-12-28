const cases = [
  ['GET thiếu CORS', 'plain', 'GET', 1],
  ['PATCH thiếu CORS', 'plain', 'PATCH', 1],
  ['GET có CORS', 'cors', 'GET', 1],
  ['PATCH có CORS', 'cors', 'PATCH', 1],
  ['GET task không tồn tại', 'cors', 'GET', 999]
];

async function probe([, path, method, id], output) {
  const options = {method};
  if (method === 'PATCH') {
    options.headers = {'Content-Type': 'application/json'};
    options.body = JSON.stringify({status: 'done'});
  }
  output.textContent = 'Đang chờ…';
  try {
    const response = await fetch('http://127.0.0.1:8085/' + path + '/api/tasks/' + id, options);
    const body = await response.json();
    const info = response.ok ? body.title + ' · ' + body.status : body.error.code;
    output.textContent = 'HTTP ' + response.status + ' · ' + info
      + '\nRequest ID: ' + response.headers.get('X-Request-ID');
  } catch (error) {
    output.textContent = error.name + ' · ' + error.message + '\nĐối chiếu Console, Network và log Go.';
  }
}

const outputs = cases.map((item, index) => {
  const card = document.createElement('article');
  const title = document.createElement('h2');
  title.textContent = (index + 1) + '. ' + item[0];
  const output = document.createElement('output');
  output.textContent = 'Chưa chạy';
  const button = document.createElement('button');
  button.textContent = 'Thử riêng';
  button.onclick = () => run([index]);
  card.append(title, button, output);
  document.querySelector('#cases').append(card);
  return output;
});

async function run(indices) {
  const buttons = document.querySelectorAll('button');
  buttons.forEach(button => button.disabled = true);
  try {
    for (const i of indices) await probe(cases[i], outputs[i]);
  } finally {
    buttons.forEach(button => button.disabled = false);
  }
}
document.querySelector('#run').onclick = () => run(cases.keys());
