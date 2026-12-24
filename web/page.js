const app = document.getElementById('app'), api = app.dataset.api, max = Number(app.dataset.max);
const $ = id => document.getElementById(id);
const size = n => n < 1024 ? n + ' B' : n < 1048576 ? (n / 1024).toFixed(0) + ' KB' : Number((n / 1048576).toFixed(1)) + ' MB';

// el: makes an element, text is never read as HTML.
function el(tag, props = {}, ...children) {
  const node = Object.assign(document.createElement(tag), props);
  node.append(...children);
  return node;
}

function note(text, bad = false) {
  $('note').textContent = text;
  $('note').hidden = !text;
  $('note').classList.toggle('bad', bad);
}

function signedOut() {
  $('login').hidden = false;
  $('signed-in').hidden = true;
}

async function answer(response) {
  if (response.status === 401) signedOut();
  if (response.status === 204) return null;
  const body = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(body.error || 'Something went wrong. Please try again.');
  return body;
}

function button(text, label, run) {
  const node = el('button', { type: 'button', textContent: text });
  node.setAttribute('aria-label', label);
  node.onclick = async () => {
    node.disabled = true;
    try { await run(node); } catch (err) { note(err.message, true); }
    node.disabled = false;
  };
  return node;
}

function row(file) {
  const thumb = el('a', { className: 'thumb', href: file.url, target: '_blank', rel: 'noopener', tabIndex: -1 });
  thumb.setAttribute('aria-hidden', 'true');
  thumb.append(file.type.startsWith('image/') ? el('img', { src: file.url, alt: '', loading: 'lazy' }) : file.type.split('/').pop().slice(0, 5).toUpperCase());
  const info = el('span', { className: 'info' }, ...[size(file.size), new Date(file.created_at).toLocaleDateString()].map(text => el('span', { textContent: text })));
  if (file.public) info.append(el('span', { className: 'public', textContent: 'Anyone with the link' }));
  const actions = el('span', { className: 'actions' });
  if (file.public) actions.append(button('Copy link', 'Copy link of ' + file.name, async node => {
    await navigator.clipboard.writeText(new URL(file.url, location.href).href);
    node.textContent = 'Copied';
    setTimeout(() => { node.textContent = 'Copy link'; }, 1500);
  }));
  const item = el('li', {}, thumb, el('span', { className: 'name' }, el('a', { href: file.url, target: '_blank', rel: 'noopener', textContent: file.name }), info), actions);
  actions.append(button('Delete', 'Delete ' + file.name, async () => {
    if (!confirm('Delete "' + file.name + '"?')) return;
    await answer(await fetch(file.url, { method: 'DELETE', headers: { Accept: 'application/json' } }));
    item.remove();
    $('empty').hidden = $('files').childElementCount > 0;
    note('');
  }));
  return item;
}

function upload(file) {
  const bar = el('progress', { max: 1, value: 0 }), state = el('span', { textContent: '' });
  bar.setAttribute('aria-label', 'Upload of ' + file.name);
  const item = el('li', {}, el('span', { className: 'name', textContent: file.name }), bar, state);
  $('uploads').append(item);
  return new Promise(done => {
    const stop = text => {
      bar.remove();
      state.textContent = text;
      state.className = 'bad';
      state.setAttribute('role', 'alert');
      item.append(button('Close', 'Close message for ' + file.name, () => item.remove()));
      done();
    };
    if (max && file.size > max) return stop('Too big, the limit is ' + size(max));
    const form = new FormData(), request = new XMLHttpRequest();
    form.append('file', file);
    request.open('POST', api + ($('public').checked ? '?public=1' : ''));
    request.setRequestHeader('Accept', 'application/json');
    request.upload.onprogress = e => { if (e.lengthComputable) bar.value = e.loaded / e.total; };
    request.onerror = () => stop('Could not reach the server');
    request.onload = () => {
      let body = {};
      try { body = JSON.parse(request.responseText); } catch {}
      if (request.status === 401) signedOut();
      if (request.status !== 201) return stop(body.error || 'Upload failed');
      item.remove();
      $('files').prepend(row(body));
      $('empty').hidden = true;
      done();
    };
    request.send(form);
  });
}

// One after the other, so the limit of files gives a clear answer.
let last = Promise.resolve();
function uploadAll(files) {
  note('');
  for (const file of files) last = last.then(() => upload(file));
}

$('pick').onchange = e => { uploadAll([...e.target.files]); e.target.value = ''; };
// Takes files on the whole page.
document.ondragover = e => { e.preventDefault(); app.classList.add('over'); };
document.ondragleave = e => { if (!e.relatedTarget) app.classList.remove('over'); };
document.ondrop = e => {
  e.preventDefault();
  app.classList.remove('over');
  if (!$('signed-in').hidden) uploadAll([...e.dataTransfer.files]);
};
$('drop').onsubmit = e => e.preventDefault();

const kinds = $('pick').accept.split(',').filter(Boolean).map(t => t.split('/').pop().toUpperCase()).join(', ');
$('limit').textContent = [kinds, max ? 'up to ' + size(max) : ''].filter(Boolean).join(', ');

try {
  const files = await answer(await fetch(api, { headers: { Accept: 'application/json' } }));
  $('signed-in').hidden = false;
  $('files').append(...files.map(row));
  $('empty').hidden = files.length > 0;
} catch (err) {
  if ($('login').hidden) note(err.message, true);
}
