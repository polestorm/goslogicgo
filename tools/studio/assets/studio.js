'use strict';
// Edytor projektu slogic. Strona niczego nie wie o językach: kolory, błędy, listę plików i listę kontrolek
// daje serwer, a strona trzyma tylko teksty otwartych plików i układ paneli.

const $ = (selector, root = document) => root.querySelector(selector);

async function api(path, body) {
  const options = body === undefined ? {} :
    { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const response = await fetch(path, options);
  const data = await response.json().catch(() => ({ error: response.statusText }));
  if (!response.ok) throw new Error(data.error || response.statusText);
  return data;
}

const state = {
  project: null,
  buffers: new Map(),   // nazwa pliku -> { name, text, saved }
  selected: null,       // { form, script }: nazwy plików w panelach, każda może być pusta
  problems: [],
  mode: 'form',         // co pokazuje podgląd: 'form' albo 'program'
  shown: null,          // tekst formularza, z którego powstał pokazany podgląd
  nodes: {},            // klucz elementu w podglądzie -> wiersz jego znacznika w pliku
  chosen: '',           // klucz elementu zaznaczonego w podglądzie
  dragged: '',          // zapis kontrolki przeciąganej z palety
};

// Układ paneli pamięta przeglądarka.
const layout = JSON.parse(localStorage.getItem('studio-layout') || '{}');
layout.hidden = layout.hidden || {};
layout.sizes = layout.sizes || {};
const remember = () => localStorage.setItem('studio-layout', JSON.stringify(layout));

function status(text, bad) {
  const el = $('#status');
  el.textContent = text;
  el.classList.toggle('bad', !!bad);
}

// Ikony przycisków: proste rysunki własne, w siatce 24 × 24.
const ICONS = {
  save: '<path d="M4 4h12l4 4v12H4z"/><path d="M8 4v5h7V4"/><path d="M8 20v-6h8v6"/>',
  copy: '<rect x="9" y="9" width="11" height="11" rx="1"/><path d="M5 15V5h10"/>',
  refresh: '<path d="M20 12a8 8 0 1 1-2.6-5.9"/><path d="M20 4v5h-5"/>',
  external: '<path d="M14 4h6v6"/><path d="M20 4l-9 9"/><path d="M18 14v6H4V6h6"/>',
  play: '<path d="M7 4l13 8-13 8z"/>',
};
const icon = name => '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">' + ICONS[name] + '</svg>';
for (const el of document.querySelectorAll('[data-icon]')) el.innerHTML = icon(el.dataset.icon);

function tool(name, title, action) {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = 'tool';
  button.title = title;
  button.setAttribute('aria-label', title);
  button.innerHTML = icon(name);
  button.addEventListener('click', action);
  return button;
}

// --- Edytor -----------------------------------------------------------------------------------------------

class Editor {
  constructor(root, title) {
    this.root = root;
    this.title = title;
    this.buffer = null;
    this.seq = 0;
    this.count = 0;
    root.innerHTML = '<div class="ed-gutter" aria-hidden="true"><div class="ed-nums"></div></div><div class="ed-main">' +
      '<div class="ed-line" hidden></div><pre class="hl"><code></code></pre>' +
      '<textarea spellcheck="false" autocomplete="off" autocapitalize="off" wrap="off"></textarea></div>';
    this.gutter = $('.ed-nums', root);
    this.pre = $('pre', root);
    this.code = $('code', root);
    this.area = $('textarea', root);
    this.band = $('.ed-line', root);
    this.banded = 0; // wiersz zaznaczonego znacznika, od 1; zero, gdy nic nie jest zaznaczone
    this.area.addEventListener('input', () => this.changed());
    this.area.addEventListener('scroll', () => this.scrolled());
    this.area.addEventListener('keydown', event => this.key(event));
    // przyciski w pasku tytułu: zapis tego jednego pliku i skopiowanie całego tekstu
    const grow = document.createElement('span');
    grow.className = 'grow';
    this.saver = tool('save', 'Zapisz ten plik', () => this.buffer && saveAll([this.buffer]));
    this.copier = tool('copy', 'Skopiuj cały tekst pliku', () => this.copy());
    title.parentElement.append(grow, this.saver, this.copier);
    this.show(null);
  }

  show(buffer) {
    this.buffer = buffer;
    this.root.classList.toggle('empty', !buffer);
    this.area.disabled = !buffer;
    this.area.value = buffer ? buffer.text : '';
    this.area.setAttribute('aria-label', buffer ? buffer.name : '');
    this.code.textContent = this.area.value + '\n'; // od razu sam tekst; kolory przyjdą za chwilę
    this.area.scrollTop = this.area.scrollLeft = 0;
    this.scrolled();
    this.lines();
    this.paint();
    this.mark();
    this.retitle();
  }

  changed() {
    if (!this.buffer) return;
    this.buffer.text = this.area.value;
    this.lines();
    this.paint();
    this.retitle();
    edited(this.buffer);
  }

  retitle() {
    this.title.textContent = this.buffer ? this.buffer.name : '';
    const dirty = !!this.buffer && this.buffer.text !== this.buffer.saved;
    this.title.classList.toggle('dirty', dirty);
    this.saver.disabled = !dirty;
    this.copier.disabled = !this.buffer;
  }

  async copy() {
    if (!this.buffer) return;
    try {
      await navigator.clipboard.writeText(this.buffer.text);
      status('Skopiowano: ' + this.buffer.name);
    } catch (error) {
      status('Nie skopiowano: ' + error.message, true);
    }
  }

  async paint() {
    const buffer = this.buffer, seq = ++this.seq;
    if (!buffer) return;
    try {
      const { html } = await api('/api/highlight', { name: buffer.name, text: buffer.text });
      // odpowiedź na starszy tekst już nie pasuje do tego, co jest w polu
      if (seq === this.seq) this.code.innerHTML = html + '\n';
    } catch (error) {
      if (seq === this.seq) this.code.textContent = buffer.text + '\n';
    }
  }

  lines() {
    const count = this.area.value.split('\n').length;
    if (count === this.count) return;
    this.count = count;
    let html = '';
    for (let i = 1; i <= count; i++) html += '<div>' + i + '</div>';
    this.gutter.innerHTML = html;
    this.mark();
  }

  // mark zaznacza w numerach wierszy te, o których mówi lista problemów.
  mark() {
    for (const el of this.gutter.querySelectorAll('.err, .warn')) { el.className = ''; el.title = ''; }
    if (!this.buffer) return;
    for (const p of state.problems) {
      if (p.file !== this.buffer.name || p.line < 1) continue;
      const el = this.gutter.children[p.line - 1];
      if (!el) continue;
      if (!(p.warning && el.className === 'err')) el.className = p.warning ? 'warn' : 'err';
      el.title = (el.title ? el.title + '\n' : '') + p.message;
    }
  }

  scrolled() {
    // przesunięcie zamiast przewijania: pole z paskiem przewijania ma inny zakres niż warstwy pod nim
    const top = this.area.scrollTop, left = this.area.scrollLeft;
    this.gutter.style.transform = 'translateY(' + -top + 'px)';
    this.code.style.transform = 'translate(' + -left + 'px,' + -top + 'px)';
    this.highlightLine(this.banded);
  }

  lineHeight() { return parseFloat(getComputedStyle(this.area).lineHeight) || 20; }

  // highlightLine kładzie pasek pod wierszem zaznaczonego znacznika; zero go zdejmuje.
  highlightLine(line) {
    this.banded = line;
    this.band.hidden = !line;
    if (line) this.band.style.top = (6 + (line - 1) * this.lineHeight() - this.area.scrollTop) + 'px';
  }

  lineOf(offset) { return this.area.value.slice(0, offset).split('\n').length; }

  // reveal przewija do miejsca i stawia tam kursor bez zabierania fokusu: używa go kliknięcie w podglądzie.
  reveal(offset) {
    this.area.setSelectionRange(offset, offset);
    const top = (this.lineOf(offset) - 1) * this.lineHeight();
    if (top < this.area.scrollTop || top > this.area.scrollTop + this.area.clientHeight - 40) {
      this.area.scrollTop = Math.max(0, top - this.area.clientHeight / 3);
    }
    this.scrolled();
  }

  // replace podmienia kawałek tekstu jak wpisanie go przez autora, więc Ctrl+Z cofa także zmianę z listy właściwości.
  replace(start, end, text) {
    this.area.focus();
    this.area.setSelectionRange(start, end);
    this.insert(text);
  }

  // patch podmienia kawałek tekstu bez zabierania kursora z miejsca, w którym pracuje autor (edytor tabel).
  patch(start, end, text) {
    this.area.setRangeText(text, start, end, 'preserve');
    this.changed();
  }

  // insert wpisuje tekst tak, jak wpisałby go autor, więc cofanie (Ctrl+Z) działa.
  insert(text) {
    this.area.focus();
    if (!document.execCommand('insertText', false, text)) {
      this.area.setRangeText(text, this.area.selectionStart, this.area.selectionEnd, 'end');
      this.changed();
    }
  }

  key(event) {
    const area = this.area;
    if (event.key === 'Tab' && !event.ctrlKey && !event.metaKey && !event.altKey) {
      event.preventDefault();
      this.insert('    ');
    } else if (event.key === 'Enter' && !event.ctrlKey && !event.metaKey && !event.altKey) {
      // nowy wiersz zaczyna się takim samym wcięciem jak poprzedni
      const before = area.value.slice(0, area.selectionStart);
      const indent = /[ \t]*/.exec(before.slice(before.lastIndexOf('\n') + 1))[0];
      event.preventDefault();
      this.insert('\n' + indent);
    }
  }

  // goto stawia kursor w podanym wierszu i kolumnie (liczone od 1) i przewija do niego.
  goto(line, col) {
    const rows = this.area.value.split('\n');
    let offset = 0;
    for (let i = 0; i < Math.min(line - 1, rows.length); i++) offset += rows[i].length + 1;
    offset += Math.max(0, Math.min((col || 1) - 1, (rows[line - 1] || '').length));
    this.area.focus();
    this.area.setSelectionRange(offset, offset);
    this.area.scrollTop = Math.max(0, (line - 1) * this.lineHeight() - this.area.clientHeight / 3);
  }

  // insertLine dodaje wiersz pod wierszem z kursorem, z jego wcięciem.
  insertLine(text) {
    const area = this.area, value = area.value;
    let end = value.indexOf('\n', area.selectionStart);
    if (end < 0) end = value.length;
    const start = value.lastIndexOf('\n', end - 1) + 1;
    const indent = /[ \t]*/.exec(value.slice(start, end))[0];
    area.setSelectionRange(end, end);
    this.insert('\n' + indent + text);
  }
}

const formEditor = new Editor($('#formed'), $('#formname'));
const scriptEditor = new Editor($('#scripted'), $('#scriptname'));
const schemaEditor = new Editor($('#schemaed'), $('#schemaname'));

// --- Pliki ------------------------------------------------------------------------------------------------

async function buffer(name) {
  if (!name) return null;
  if (!state.buffers.has(name)) {
    const { text } = await api('/api/file?name=' + encodeURIComponent(name));
    state.buffers.set(name, { name, text, saved: text });
  }
  return state.buffers.get(name);
}

const dirty = () => [...state.buffers.values()].filter(b => b.text !== b.saved);

function tree() {
  const project = state.project, list = $('#tree');
  list.textContent = '';
  const changed = new Set(dirty().map(b => b.name));
  const group = text => {
    const li = document.createElement('li');
    li.className = 'group';
    li.textContent = text;
    list.append(li);
  };
  const row = (label, kind, selection, files) => {
    const li = document.createElement('li'), button = document.createElement('button');
    button.type = 'button';
    const current = state.selected && state.selected.form === selection.form && state.selected.script === selection.script;
    button.setAttribute('aria-current', current ? 'true' : 'false');
    const name = document.createElement('span');
    name.textContent = label;
    button.append(name);
    if (files.some(f => changed.has(f))) {
      const dot = document.createElement('span');
      dot.className = 'dot';
      dot.textContent = '●';
      dot.title = 'Niezapisane zmiany';
      button.append(dot);
    }
    const note = document.createElement('span');
    note.className = 'kind';
    note.textContent = kind;
    button.append(note);
    button.addEventListener('click', () => select(selection));
    li.append(button);
    list.append(li);
  };
  if (project.app) {
    group('Program');
    row('app.slogic', '', { form: '', script: 'app.slogic' }, ['app.slogic']);
  }
  group('Okna i pliki wspólne');
  for (const unit of project.units) {
    const kind = unit.form && unit.script ? 'formularz + skrypt' : unit.form ? 'sam formularz' : 'same funkcje';
    row(unit.name, kind, { form: unit.form || '', script: unit.script || '' }, [unit.form, unit.script]);
  }
  if (!project.units.length) {
    const li = document.createElement('li');
    li.className = 'group';
    li.textContent = 'Jeszcze nic. Utwórz pierwsze okno poniżej.';
    list.append(li);
  }
  if (project.others.length) {
    group('Baza');
    for (const name of project.others) row(name, '', { form: '', script: name }, [name]);
  }
  $('#save').disabled = changed.size === 0;
}

async function loadProject() {
  state.project = await api('/api/project');
  $('#dir').textContent = state.project.dir;
  const palette = $('#palette');
  if (!palette.children.length) {
    for (const [index, item] of state.project.palette.entries()) {
      const chip = document.createElement('button');
      chip.type = 'button';
      chip.textContent = item.name;
      chip.draggable = true;
      chip.title = 'Kliknij: wstaw pod kursorem w pliku. Przeciągnij: upuść w podglądzie.';
      if (index >= 11) chip.className = 'more';
      chip.addEventListener('click', () => {
        if (formEditor.buffer) formEditor.insertLine(unique(item.snippet));
      });
      chip.addEventListener('dragstart', event => {
        state.dragged = item.snippet;
        event.dataTransfer.effectAllowed = 'copy';
        event.dataTransfer.setData('text/plain', item.snippet);
      });
      chip.addEventListener('dragend', () => { state.dragged = ''; aim(null); });
      palette.append(chip);
    }
  }
  tree();
}

async function select(selection) {
  try {
    const [form, script] = await Promise.all([buffer(selection.form), buffer(selection.script)]);
    state.selected = selection;
    document.body.classList.toggle('no-form', !form);
    document.body.classList.toggle('no-script', !script);
    formEditor.show(form);
    scriptEditor.show(script);
    formEditor.highlightLine(0);
    inspect();
    state.shown = null;
    tree();
    check();
    preview();
  } catch (error) {
    status(error.message, true);
  }
}

function edited(changed) {
  tree();
  if (changed && changed === schemaEditor.buffer) describe();
  clearTimeout(edited.timer);
  edited.timer = setTimeout(check, 250);
}

// saveAll zapisuje zmienione pliki; z listą tylko podane.
async function saveAll(only) {
  const files = Array.isArray(only) ? only.filter(b => b.text !== b.saved) : dirty();
  if (!files.length) return true;
  try {
    for (const b of files) {
      const text = b.text;
      await api('/api/save', { name: b.name, text });
      b.saved = text;
    }
    status('Zapisano: ' + files.map(b => b.name).join(', '));
    formEditor.retitle();
    scriptEditor.retitle();
    schemaEditor.retitle();
    tree();
    if (state.mode === 'program') preview(true);
    return true;
  } catch (error) {
    status('Nie zapisano: ' + error.message, true);
    return false;
  }
}

// --- Sprawdzanie i podgląd --------------------------------------------------------------------------------

async function check() {
  const seq = check.seq = (check.seq || 0) + 1;
  const drafts = {};
  for (const b of dirty()) drafts[b.name] = b.text;
  const form = formEditor.buffer;
  const wanted = state.mode === 'form' && form && form.text !== state.shown ? form : null;
  try {
    const result = await api('/api/check', { drafts, form: wanted ? wanted.name : '' });
    if (seq !== check.seq) return;
    state.problems = result.problems;
    problems();
    formEditor.mark();
    scriptEditor.mark();
    schemaEditor.mark();
    if (state.mode === 'program') preview();
    if (wanted) {
      const note = $('#previewnote');
      if (result.preview) {
        state.shown = drafts[wanted.name] === undefined ? wanted.saved : drafts[wanted.name];
        state.nodes = result.nodes || {};
        $('#frame').src = result.preview;
        $('#popout').href = result.preview;
        note.hidden = true;
        stale('');
      } else if (result.previewError) {
        stale(result.previewError);
      }
    } else if (state.mode === 'form') {
      // tekst wrócił do pokazanej wersji (np. po cofnięciu błędnej zmiany): podgląd znów jest aktualny
      stale('');
    }
  } catch (error) {
    status(error.message, true);
  }
}

// stale mówi, że podgląd formularza pokazuje starszą wersję, bo plik ma błąd: zamiast paska z tekstem jest
// wykrzyknik na podglądzie, a treść błędu jest w jego podpowiedzi i na liście problemów. Pusty tekst zdejmuje znak.
function stale(message) {
  const mark = $('#stale');
  mark.hidden = !message;
  document.body.classList.toggle('stale', !!message);
  mark.title = message ? 'Plik formularza ma błąd; podgląd pokazuje ostatnią poprawną wersję.\n' + message : '';
  mark.setAttribute('aria-label', mark.title);
}
// kliknięcie wykrzyknika prowadzi do błędu w pliku
$('#stale').addEventListener('click', () => {
  const form = formEditor.buffer;
  const problem = state.problems.find(p => !p.warning && form && p.file === form.name) || state.problems.find(p => !p.warning);
  if (problem) jump(problem);
});

// preview ustawia ramkę według trybu: podgląd formularza powstaje przy sprawdzaniu, program ma stały adres.
function preview(reload) {
  const frame = $('#frame'), note = $('#previewnote');
  if (state.mode === 'program') {
    stale('');
    const broken = state.problems.some(p => !p.warning);
    note.hidden = dirty().length === 0 && !broken;
    note.textContent = broken ? 'Program ma błędy: działa ostatnia poprawna wersja z dysku.' :
      'Program działa z zapisanych plików. Zapisz zmiany (Ctrl+S), żeby je zobaczyć.';
    $('#popout').href = '/run/';
    if (reload || !frame.src.includes('/run/')) frame.src = '/run/';
  } else {
    note.hidden = true;
    if (!formEditor.buffer) {
      frame.removeAttribute('src');
      $('#popout').removeAttribute('href');
    } else if (reload) {
      state.shown = null;
      check();
    }
  }
}

for (const tab of document.querySelectorAll('#preview .tabs button')) {
  tab.addEventListener('click', () => {
    state.mode = tab.dataset.mode;
    document.body.classList.toggle('program', state.mode === 'program');
    for (const other of document.querySelectorAll('#preview .tabs button')) {
      other.setAttribute('aria-selected', other === tab ? 'true' : 'false');
    }
    state.shown = null;
    preview(true);
  });
}
$('#reload').addEventListener('click', () => preview(true));

function problems() {
  const list = $('#list');
  list.textContent = '';
  const errors = state.problems.filter(p => !p.warning).length;
  const warnings = state.problems.length - errors;
  $('#count').textContent = state.problems.length ? '(błędy: ' + errors + ', ostrzeżenia: ' + warnings + ')' : '';
  if (!state.problems.length) {
    const li = document.createElement('li');
    li.className = 'none';
    li.textContent = 'Program jest poprawny.';
    list.append(li);
    return;
  }
  for (const p of state.problems) {
    const li = document.createElement('li'), button = document.createElement('button');
    button.type = 'button';
    if (p.warning) li.className = 'warn';
    for (const [cls, text] of [['where', p.file + (p.line ? ':' + p.line + ':' + p.col : '')], ['code', p.code], ['what', p.message]]) {
      const span = document.createElement('span');
      span.className = cls;
      span.textContent = text;
      button.append(span);
    }
    button.addEventListener('click', () => jump(p));
    li.append(button);
    list.append(li);
  }
}

// Pasek listy problemów ma po prawej przycisk kopiujący całą listę jako tekst, po jednym problemie w wierszu.
{
  const grow = document.createElement('span');
  grow.className = 'grow';
  const copier = tool('copy', 'Skopiuj listę problemów', async () => {
    const lines = state.problems.map(p =>
      p.file + (p.line ? ':' + p.line + ':' + p.col : '') + ': ' + (p.warning ? 'warning' : 'error') + ' ' + p.code + ': ' + p.message);
    try {
      await navigator.clipboard.writeText(lines.length ? lines.join('\n') + '\n' : 'Program jest poprawny.\n');
      status(lines.length ? 'Skopiowano problemy: ' + lines.length : 'Skopiowano: program jest poprawny');
    } catch (error) {
      status('Nie skopiowano: ' + error.message, true);
    }
  });
  $('#problems > h2').append(grow, copier);
}

// jump otwiera plik problemu i stawia kursor w jego miejscu.
async function jump(p) {
  if (!p.file) return;
  const shown = () => [formEditor, scriptEditor].find(e => e.buffer && e.buffer.name === p.file);
  if (schemaEditor.buffer && schemaEditor.buffer.name === p.file) {
    area('database');
    if (p.line) schemaEditor.goto(p.line, p.col);
    return;
  }
  area('windows');
  if (!shown()) {
    const project = state.project;
    const unit = project.units.find(u => u.form === p.file || u.script === p.file);
    await select(unit ? { form: unit.form || '', script: unit.script || '' } : { form: '', script: p.file });
  }
  const editor = shown();
  if (editor && p.line) editor.goto(p.line, p.col);
}

// --- Lista właściwości ------------------------------------------------------------------------------------

// inspect pyta serwer o znacznik pod kursorem w pliku formularza i rysuje jego właściwości.
async function inspect() {
  const editor = formEditor, list = $('#proplist');
  if (!editor.buffer) return;
  const seq = inspect.seq = (inspect.seq || 0) + 1;
  const offset = editor.area.selectionStart;
  let found;
  try {
    found = await api('/api/element', { text: editor.buffer.text, offset });
  } catch (error) {
    return;
  }
  if (seq !== inspect.seq) return;
  $('#propname').textContent = found.found ? '<' + found.name + '>' : '';
  editor.highlightLine(found.found ? editor.lineOf(found.start) : 0);
  outline(found.found ? editor.lineOf(found.start) : 0);
  list.textContent = '';
  events(found);
  if (!found.found) {
    const p = document.createElement('p');
    p.className = 'hint pad';
    p.textContent = 'Postaw kursor na znaczniku w pliku formularza albo kliknij kontrolkę w podglądzie.';
    list.append(p);
    return;
  }
  const table = document.createElement('table');
  for (const property of found.properties) {
    const row = table.insertRow();
    row.className = (property.set ? 'set ' : '') + (property.required ? 'required' : '');
    row.insertCell().textContent = property.name;
    const cell = row.insertCell();
    let input;
    const options = property.type === 'bool' ? ['true', 'false'] : property.type === 'enum' ? property.values || [] : null;
    if (options) {
      input = document.createElement('select');
      input.add(new Option(property.default ? '(' + property.default + ')' : '', ''));
      for (const value of options) input.add(new Option(value, value));
      // wartość spoza listy, np. {IsDraft}, zostaje do wyboru, żeby lista jej nie zgubiła
      if (property.set && !options.includes(property.value)) input.add(new Option(property.value, property.value));
      input.value = property.set ? property.value : '';
    } else {
      input = document.createElement('input');
      input.value = property.value;
      input.spellcheck = false;
      if (property.default) input.placeholder = property.default;
      if (property.type === 'names' && property.values) input.title = 'Słowa oddzielone spacją: ' + property.values.join(', ');
    }
    input.setAttribute('aria-label', property.name);
    input.addEventListener('change', () => setProperty(offset, property.name, input.value));
    cell.append(input);
  }
  list.append(table);
}

// handlerAt szuka w skrypcie bloku on ZDARZENIE in [Kontrolka] i zwraca jego miejsce albo -1.
function handlerAt(text, event, control) {
  const escaped = control.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const match = new RegExp('^[ \\t]*on\\s+' + event + '\\s+in\\s+\\[' + escaped + '\\]', 'mi').exec(text);
  return match ? match.index : -1;
}

// events rysuje zdarzenia zaznaczonej kontrolki. Kliknięcie prowadzi do bloku w skrypcie, a gdy go nie ma,
// dopisuje pusty na końcu pliku: tak jak dwuklik na zdarzeniu w Delphi.
function events(found) {
  const bar = $('#events'), script = scriptEditor;
  bar.textContent = '';
  bar.hidden = !(found.found && found.events && found.events.length && script.buffer);
  if (bar.hidden) return;
  bar.append('Zdarzenia:');
  for (const event of found.events) {
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = event;
    const exists = handlerAt(script.buffer.text, event, found.control) >= 0;
    button.classList.toggle('has', exists);
    button.title = exists ? 'Przejdź do bloku w skrypcie' : 'Dopisz blok on ' + event + ' in [' + found.control + '] w skrypcie';
    button.addEventListener('click', () => {
      let at = handlerAt(script.buffer.text, event, found.control);
      if (at < 0) {
        const text = script.buffer.text, head = 'on ' + event + ' in [' + found.control + '] {\n    ';
        const lead = text.endsWith('\n\n') || text === '' ? '' : text.endsWith('\n') ? '\n' : '\n\n';
        script.replace(text.length, text.length, lead + head + '\n}\n');
        at = text.length + lead.length + head.length;
        button.classList.add('has');
      }
      script.area.focus();
      script.area.setSelectionRange(at, at);
      script.area.scrollTop = Math.max(0, (script.lineOf(at) - 1) * script.lineHeight() - script.area.clientHeight / 3);
    });
    bar.append(button);
  }
}

// setProperty zmienia atrybut w tekście pliku; podgląd i lista odświeżają się tak jak po wpisaniu z klawiatury.
async function setProperty(offset, name, value) {
  const editor = formEditor;
  try {
    const result = await api('/api/attribute', { text: editor.buffer.text, offset, name, value });
    if (editor.buffer.text.slice(result.start, result.end) !== result.tag) {
      editor.replace(result.start, result.end, result.tag);
    }
    editor.reveal(result.start + 1);
    inspect();
  } catch (error) {
    status(error.message, true);
  }
}

for (const type of ['keyup', 'click', 'focus']) {
  formEditor.area.addEventListener(type, () => {
    clearTimeout(inspect.timer);
    inspect.timer = setTimeout(inspect, 120);
  });
}

// outline obrysowuje w podglądzie element, którego znacznik jest zaznaczony w pliku.
function outline(line) {
  let doc;
  try {
    doc = $('#frame').contentDocument;
  } catch (error) {
    return;
  }
  if (!doc || !doc.body || state.mode !== 'form') return;
  for (const el of doc.querySelectorAll('[data-studio-chosen]')) el.removeAttribute('data-studio-chosen');
  state.chosen = '';
  if (!line) return;
  // w jednym wierszu bywa kilka znaczników; bierzemy pierwszy, który podgląd pokazuje
  for (const [key, at] of Object.entries(state.nodes)) {
    if (at.line !== line) continue;
    const el = doc.querySelector('[data-sf-node="' + CSS.escape(key) + '"]');
    if (!el || el === doc.body) continue;
    el.setAttribute('data-studio-chosen', '');
    state.chosen = key;
    return;
  }
}

// aim pokazuje w podglądzie, gdzie stanie upuszczana kontrolka; null zdejmuje znak.
function aim(spot) {
  let doc;
  try {
    doc = $('#frame').contentDocument;
  } catch (error) {
    return;
  }
  if (!doc) return;
  for (const el of doc.querySelectorAll('[data-studio-drop]')) el.removeAttribute('data-studio-drop');
  if (spot) spot.el.setAttribute('data-studio-drop', spot.where);
}

// Kliknięcie elementu w podglądzie formularza zaznacza jego znacznik w pliku. Podgląd działa dalej: w pole
// nadal da się pisać, a przycisk nadal się klika.
$('#frame').addEventListener('load', () => {
  let doc;
  try {
    doc = $('#frame').contentDocument;
  } catch (error) {
    return;
  }
  if (!doc || !doc.head || state.mode !== 'form') return;
  const style = doc.createElement('style');
  style.textContent = '[data-studio-chosen]{outline:2px solid #0b6aa2 !important;outline-offset:2px;}' +
    '[data-studio-drop="before"]{box-shadow:0 -3px 0 #0b6aa2 !important;}' +
    '[data-studio-drop="after"]{box-shadow:0 3px 0 #0b6aa2 !important;}' +
    '[data-studio-drop="inside"]{outline:2px dashed #0b6aa2 !important;outline-offset:-2px;}';
  doc.head.append(style);
  // nodeAt szuka od klikniętego miejsca w górę elementu, który ma znacznik w pliku.
  const nodeAt = target => {
    for (let el = target; el && el.getAttribute; el = el.parentElement) {
      const info = state.nodes[el.getAttribute('data-sf-node') || ''];
      if (info && el !== doc.body) return { el, info };
    }
    return null;
  };
  const offsetOf = line => {
    const rows = formEditor.buffer.text.split('\n');
    let offset = 0;
    for (let i = 0; i < line - 1 && i < rows.length; i++) offset += rows[i].length + 1;
    return offset + Math.max(0, (rows[line - 1] || '').indexOf('<')) + 1;
  };
  doc.addEventListener('click', event => {
    const hit = formEditor.buffer && nodeAt(event.target);
    if (!hit) return;
    formEditor.reveal(offsetOf(hit.info.line));
    inspect();
  }, true);

  // Upuszczenie kontrolki z palety: nad górną częścią elementu staje przed nim, nad dolną za nim, a na środku
  // kontenera w jego środku. Poza elementami trafia na koniec formularza.
  const spot = event => {
    const hit = nodeAt(event.target);
    if (!hit) {
      const first = Math.min(...Object.values(state.nodes).map(n => n.line));
      return { el: doc.body, line: first, where: 'inside' };
    }
    const box = hit.el.getBoundingClientRect(), part = (event.clientY - box.top) / Math.max(1, box.height);
    const where = hit.info.container && part > 0.25 && part < 0.75 ? 'inside' : part < 0.5 ? 'before' : 'after';
    return { el: hit.el, line: hit.info.line, where };
  };
  doc.addEventListener('dragover', event => {
    if (!state.dragged || !formEditor.buffer) return;
    event.preventDefault();
    event.dataTransfer.dropEffect = 'copy';
    aim(spot(event));
  });
  doc.addEventListener('dragleave', event => { if (!event.relatedTarget) aim(null); });
  doc.addEventListener('drop', async event => {
    if (!state.dragged || !formEditor.buffer) return;
    event.preventDefault();
    const at = spot(event), editor = formEditor;
    aim(null);
    try {
      const result = await api('/api/place', { text: editor.buffer.text, line: at.line, where: at.where, snippet: unique(state.dragged) });
      editor.replace(result.offset, result.offset, result.text);
      editor.reveal(result.offset + result.caret);
      inspect();
    } catch (error) {
      status(error.message, true);
    }
  });
  inspect();
});

// --- Pytanie przed czynnością -----------------------------------------------------------------------------

// Odpowiedzi „nie pytaj więcej” pamięta przeglądarka, osobno dla każdego pytania (klucz, nie tekst).
const skipped = JSON.parse(localStorage.getItem('studio-skipped') || '{}');
function rememberSkipped() {
  localStorage.setItem('studio-skipped', JSON.stringify(skipped));
  $('#asked').hidden = Object.keys(skipped).length === 0;
}
rememberSkipped();
$('#askreset').addEventListener('click', () => {
  for (const key of Object.keys(skipped)) delete skipped[key];
  rememberSkipped();
  status('Edytor znów pyta przed czynnościami');
});

// confirmed pyta przed czynnością i zwraca true, gdy autor się zgodził. Z kluczem okienko ma pole „Nie pokazuj
// więcej tego komunikatu”: zapamiętuje ono tylko zgodę, więc anulowanie niczego nie zmienia. Domyślny jest
// przycisk „Anuluj”, żeby Enter nie potwierdzał odruchowo.
function confirmed(key, question, yes) {
  if (key && skipped[key]) return Promise.resolve(true);
  const dialog = $('#ask'), once = $('#askonce');
  $('#askquestion').textContent = question;
  $('#askyes').textContent = yes;
  $('#askskip').hidden = !key;
  once.checked = false;
  return new Promise(resolve => {
    dialog.addEventListener('close', () => {
      const agreed = dialog.returnValue === 'yes';
      if (agreed && key && once.checked) {
        skipped[key] = true;
        rememberSkipped();
      }
      resolve(agreed);
    }, { once: true });
    dialog.returnValue = '';
    dialog.showModal();
    $('#askno').focus();
  });
}

// --- Polecenia --------------------------------------------------------------------------------------------

$('#save').addEventListener('click', () => saveAll());

// run działa jak F9 w Delphi: zapisuje wszystko, sprawdza program i otwiera go w osobnej karcie. Program z
// błędami nie rusza; błędy są na liście problemów.
async function run() {
  if (await saveAll() === false) return;
  await check();
  const errors = state.problems.filter(p => !p.warning);
  if (errors.length) {
    status('Program ma błędy (' + errors.length + '): nie uruchomiono', true);
    if (layout.hidden.problems) $('.views button[data-view="problems"]').click();
    return;
  }
  status('Uruchomiono program');
  // ta sama karta przy każdym uruchomieniu; gdy przeglądarka nie pozwoli jej otworzyć, program pokazuje podgląd
  if (!window.open('/run/', 'studio-run')) $('#preview .tabs button[data-mode="program"]').click();
}
$('#run').addEventListener('click', run);

document.addEventListener('keydown', event => {
  if (event.key === 'F9' && !document.body.classList.contains('area-database')) {
    event.preventDefault();
    run();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
    event.preventDefault();
    saveAll();
  }
});
window.addEventListener('beforeunload', event => {
  if (dirty().length) event.preventDefault();
});

// unique zamienia numer w nazwie z palety (Edit1) na pierwszy, którego plik formularza jeszcze nie używa.
function unique(snippet) {
  const text = formEditor.buffer ? formEditor.buffer.text : '';
  return snippet.replace(/ name="([A-Za-z]+)1"/, (whole, base) => {
    let n = 1;
    while (text.includes('name="' + base + n + '"')) n++;
    return ' name="' + base + n + '"';
  });
}

$('#newunit').addEventListener('submit', async event => {
  event.preventDefault();
  const input = $('#newname'), name = input.value.trim();
  if (!name) return;
  try {
    await api('/api/unit', { name });
    input.value = '';
    await loadProject();
    const unit = state.project.units.find(u => u.name === name);
    if (unit) await select({ form: unit.form || '', script: unit.script || '' });
    status('Utworzono okno ' + name);
  } catch (error) {
    status(error.message, true);
  }
});

// --- Baza danych ------------------------------------------------------------------------------------------

// Okno bazy pracuje tak samo jak lista właściwości formularza: źródłem prawdy jest tekst pliku schematu,
// a edytor tabel prosi serwer o przepisanie jednego polecenia create table.
const db = { info: null, table: '', seq: 0 };
const TYPES = ['text', 'int', 'decimal', 'bool', 'date', 'datetime'];

function area(name) {
  document.body.classList.toggle('area-database', name === 'database');
  for (const tab of document.querySelectorAll('#areas button')) {
    tab.setAttribute('aria-selected', tab.dataset.area === name ? 'true' : 'false');
  }
  if (name === 'database') openDatabase();
}
for (const tab of document.querySelectorAll('#areas button')) tab.addEventListener('click', () => area(tab.dataset.area));

async function openDatabase() {
  try {
    const info = await api('/api/schema');
    document.body.classList.toggle('no-db', !info.file);
    $('#nodb').hidden = !!info.file;
    if (!info.file) {
      schemaEditor.show(null);
      db.info = info;
      tables();
      return;
    }
    const b = await buffer(info.file);
    if (schemaEditor.buffer !== b) schemaEditor.show(b);
    schemaEditor.mark();
    await describe();
    data();
  } catch (error) {
    status(error.message, true);
  }
}

// describe czyta tabele z tekstu w edytorze schematu i rysuje edytor tabeli od nowa.
async function describe() {
  const b = schemaEditor.buffer, seq = ++db.seq;
  if (!b) return;
  try {
    const info = await api('/api/schema', { text: b.text });
    if (seq !== db.seq) return;
    db.info = info;
    if (!info.tables.some(t => t.name === db.table)) db.table = info.tables.length ? info.tables[0].name : '';
    tables();
    design();
  } catch (error) {
    status(error.message, true);
  }
}

function tables() {
  const list = $('#tablelist'), info = db.info;
  list.textContent = '';
  $('#dialect').textContent = info.dialect || '';
  for (const t of info.tables) {
    const li = document.createElement('li'), button = document.createElement('button');
    button.type = 'button';
    button.setAttribute('aria-current', t.name === db.table ? 'true' : 'false');
    const name = document.createElement('span'), kind = document.createElement('span');
    name.textContent = t.name;
    kind.className = 'kind';
    kind.textContent = t.columns.length + ' kol.';
    button.append(name, kind);
    button.addEventListener('click', () => { db.table = t.name; tables(); design(); data(); });
    li.append(button);
    list.append(li);
  }
  document.body.classList.toggle('no-table', !!info.file && !db.table);
}

const current = () => db.info && db.info.tables.find(t => t.name === db.table);

// alter zmienia tabelę w tekście schematu. Zmiany idą jedna po drugiej: każda czeka na poprzednią i liczy się
// od tabeli odczytanej z tekstu po niej, bo szybkie zmiany (pisanie w liście wyboru) inaczej trafiałyby
// w nieaktualne miejsce pliku. mutate dostaje kopię tabeli i ją zmienia albo zwraca null, żeby tabelę usunąć;
// name mówi, o którą tabelę chodzi (pusta: nowa tabela, wtedy mutate ją zwraca).
function alter(name, mutate) {
  alter.queue = (alter.queue || Promise.resolve()).then(async () => {
    const editor = schemaEditor;
    if (!editor.buffer) return;
    try {
      let table = null;
      if (name) {
        const found = db.info.tables.find(t => t.name === name) || current();
        if (!found) return;
        name = found.name;
        table = JSON.parse(JSON.stringify(found));
      }
      const result = mutate(table);
      if (result !== undefined) table = result;
      const change = await api('/api/table', { text: editor.buffer.text, original: name, table });
      const before = db.table;
      if (table) db.table = table.name;
      editor.patch(change.start, change.end, change.text);
      await describe();
      if (db.table !== before) data();
    } catch (error) {
      status(error.message, true);
    }
  });
  return alter.queue;
}

function design() {
  const table = current(), body = $('#columns tbody');
  // po przerysowaniu kursor wraca do tej samej komórki, więc Tab prowadzi przez tabelę jak w arkuszu
  const active = document.activeElement && document.activeElement.closest('#columns') ? document.activeElement.dataset.cell : '';
  body.textContent = '';
  if (!table) return;
  const nameBox = $('#tablename');
  if (document.activeElement !== nameBox) nameBox.value = table.name;
  const hasBoth = db.info.windows.includes((table.name + 'Window').toLowerCase());
  $('#generate').disabled = hasBoth;
  $('#generate').title = hasBoth ? 'Program ma już okno ' + table.name + 'Window' : 'Tworzy okno listy i okno rekordu tej tabeli';
  const others = db.info.tables.filter(t => t.columns.some(c => c.key)).map(t => t.name);
  const change = (index, field, value) => alter(table.name, next => {
    const column = next.columns[index];
    if (!column) return;
    column[field] = value;
    if (field === 'type') column.size = '';
    if (field === 'type' && value !== 'int') column.auto = false;
    if (field === 'key' && !value) column.auto = false;
    if (field === 'auto' && value) { column.key = true; column.type = 'int'; column.size = ''; }
    if (field === 'refTable') {
      column.refColumn = '';
      if (!value) column.onDelete = '';
      // kolumna wskazująca na rekord ma typ jego klucza
      const target = db.info.tables.find(t => t.name === value);
      const key = target && target.columns.find(c => c.key);
      if (key) { column.type = key.type; column.size = key.size; }
    }
  });
  table.columns.forEach((column, index) => {
    const tr = document.createElement('tr');
    const cell = (control, cls) => {
      const td = document.createElement('td');
      if (cls) td.className = cls;
      td.append(control);
      tr.append(td);
      return control;
    };
    const text = (field, placeholder, disabled) => {
      const input = document.createElement('input');
      input.value = column[field] || '';
      input.spellcheck = false;
      input.placeholder = placeholder || '';
      input.disabled = !!disabled;
      input.dataset.cell = index + ':' + field;
      input.setAttribute('aria-label', field);
      input.addEventListener('change', () => change(index, field, input.value.trim()));
      return cell(input);
    };
    const choice = (field, values, disabled) => {
      const select = document.createElement('select');
      for (const value of values) {
        const option = document.createElement('option');
        option.value = value;
        option.textContent = value || '—';
        select.append(option);
      }
      select.value = column[field] || '';
      select.disabled = !!disabled;
      select.dataset.cell = index + ':' + field;
      select.setAttribute('aria-label', field);
      select.addEventListener('change', () => change(index, field, select.value));
      return cell(select);
    };
    const box = (field, disabled) => {
      const input = document.createElement('input');
      input.type = 'checkbox';
      input.checked = !!column[field];
      input.disabled = !!disabled;
      input.dataset.cell = index + ':' + field;
      input.setAttribute('aria-label', field);
      input.addEventListener('change', () => change(index, field, input.checked));
      return cell(input, 'box');
    };
    text('name');
    choice('type', TYPES);
    text('size', column.type === 'decimal' ? '12,2' : column.type === 'text' ? 'bez limitu' : '', column.type !== 'decimal' && column.type !== 'text');
    box('key');
    box('auto', column.type !== 'int');
    box('notNull', column.key);
    box('unique');
    text('default');
    choice('refTable', [''].concat(others));
    choice('onDelete', ['', 'cascade', 'set null', 'restrict'], !column.refTable);
    const acts = document.createElement('td');
    acts.className = 'acts';
    const act = (label, title, run, disabled) => {
      const button = document.createElement('button');
      button.type = 'button';
      button.textContent = label;
      button.title = title;
      button.disabled = !!disabled;
      button.addEventListener('click', () => alter(table.name, next => { run(next.columns); }));
      acts.append(button);
    };
    act('↑', 'Wyżej', list => list.splice(index - 1, 0, list.splice(index, 1)[0]), index === 0);
    act('↓', 'Niżej', list => list.splice(index + 1, 0, list.splice(index, 1)[0]), index === table.columns.length - 1);
    act('✕', 'Usuń kolumnę', list => list.splice(index, 1), table.columns.length === 1);
    tr.append(acts);
    body.append(tr);
  });
  if (active) {
    const again = body.querySelector('[data-cell="' + active + '"]');
    if (again && !again.disabled) again.focus();
  }
  const used = db.info.problems.length;
  $('#designnote').textContent = used ? 'Plik schematu ma błędy: tabela pokazuje to, co dało się odczytać.' : '';
}

const blank = (name, more) => Object.assign({ name, type: 'text', size: '', notNull: false, unique: false, key: false,
  auto: false, default: '', refTable: '', refColumn: '', onDelete: '', native: '' }, more);

$('#tablename').addEventListener('change', event => {
  const table = current(), name = event.target.value.trim();
  if (!table || !name || name === table.name) return;
  alter(table.name, next => { next.name = name; });
});
$('#addcolumn').addEventListener('click', () => {
  const table = current();
  if (table) alter(table.name, next => {
    let n = 1;
    while (next.columns.some(c => c.name === 'Column' + n)) n++;
    next.columns.push(blank('Column' + n));
  });
});
$('#newtable').addEventListener('click', () => {
  alter('', () => {
    let n = 1;
    while (db.info.tables.some(t => t.name === 'Table' + n)) n++;
    return { name: 'Table' + n, columns: [blank('Id', { type: 'int', key: true, auto: true, notNull: true }), blank('Name', { notNull: true })] };
  });
});
$('#droptable').addEventListener('click', async () => {
  const table = current();
  if (!table) return;
  if (await confirmed('drop-table', 'Usunąć tabelę „' + table.name + '” ze schematu?', 'Usuń tabelę')) alter(table.name, () => null);
});

// data pokazuje wiersze wybranej tabeli z pliku bazy; plik powstaje przy pierwszym podglądzie.
async function data() {
  const grid = $('#data'), note = $('#datanote');
  grid.textContent = '';
  $('#datacount').textContent = '';
  note.hidden = true;
  if (!db.table) return;
  const say = text => { note.textContent = text; note.hidden = false; };
  if (schemaEditor.buffer && schemaEditor.buffer.text !== schemaEditor.buffer.saved) {
    say('Dane pochodzą z pliku bazy, a schemat ma niezapisane zmiany. Zapisz (Ctrl+S), a potem załóż bazę od nowa, żeby zobaczyć nowe tabele.');
  }
  try {
    const result = await api('/api/data?table=' + encodeURIComponent(db.table));
    if (result.stale) say('Schemat zmienił się po założeniu pliku bazy. Jeśli zmieniły się tabele, załóż bazę od nowa.');
    $('#datacount').textContent = result.total > result.rows.length ? '(pierwsze ' + result.rows.length + ' z ' + result.total + ')' : '(wiersze: ' + result.total + ')';
    const head = grid.createTHead().insertRow();
    for (const name of result.columns) {
      const th = document.createElement('th');
      th.textContent = name;
      head.append(th);
    }
    const body = grid.createTBody();
    for (const row of result.rows) {
      const tr = body.insertRow();
      for (const value of row) {
        const td = tr.insertCell();
        td.textContent = value;
        td.title = value;
        if (value === '∅') td.className = 'null';
      }
    }
  } catch (error) {
    say(error.message);
  }
}
$('#reloaddata').addEventListener('click', data);
$('#rebuild').addEventListener('click', async () => {
  if (await saveAll() === false) return;
  try {
    const result = await api('/api/rebuild', {});
    status(result.kept ? 'Baza założona od nowa; poprzednia została jako ' + result.kept : 'Baza założona');
    data();
  } catch (error) {
    status(error.message, true);
  }
});

// forget porzuca wczytany tekst pliku, który serwer właśnie zmienił na dysku.
function forget(name) {
  state.buffers.delete(name);
}

$('#createdb').addEventListener('click', async () => {
  if (await saveAll() === false) return;
  try {
    await api('/api/database', {});
    forget('app.slogic');
    await loadProject();
    if (state.selected) await select(state.selected);
    await openDatabase();
    status('Program ma bazę: schema.sql');
  } catch (error) {
    status(error.message, true);
  }
});

$('#generate').addEventListener('click', async () => {
  const table = current();
  if (!table) return;
  if (await saveAll() === false) return;
  try {
    const result = await api('/api/generate', { table: table.name });
    forget('app.slogic');
    await loadProject();
    const unit = state.project.units.find(u => u.form === result.created[0]);
    area('windows');
    if (unit) await select({ form: unit.form || '', script: unit.script || '' });
    status('Utworzono: ' + result.created.join(', '));
  } catch (error) {
    status(error.message, true);
  }
});

// --- Układ: chowanie paneli i rozdzielacze ----------------------------------------------------------------


for (const button of document.querySelectorAll('.views button')) {
  const view = button.dataset.view;
  const apply = () => {
    document.body.classList.toggle('hide-' + view, !!layout.hidden[view]);
    button.setAttribute('aria-pressed', layout.hidden[view] ? 'false' : 'true');
  };
  apply();
  button.addEventListener('click', () => {
    layout.hidden[view] = !layout.hidden[view];
    apply();
    remember();
  });
}

const sizeVars = { files: '--w-files', script: '--w-script', preview: '--h-preview', problems: '--h-problems' };
for (const [name, value] of Object.entries(layout.sizes)) {
  if (sizeVars[name]) document.documentElement.style.setProperty(sizeVars[name], value);
}
for (const split of document.querySelectorAll('.split')) {
  split.addEventListener('pointerdown', event => {
    const name = split.dataset.size, column = split.classList.contains('col');
    const panel = split.hasAttribute('data-reverse') ? split.nextElementSibling : split.previousElementSibling;
    const start = column ? event.clientX : event.clientY;
    const size = column ? panel.offsetWidth : panel.offsetHeight;
    const sign = split.hasAttribute('data-reverse') ? -1 : 1;
    event.preventDefault(); // bez tego przeciąganie zaznacza tekst pod kursorem
    split.setPointerCapture(event.pointerId);
    split.classList.add('active');
    document.body.classList.add('dragging');
    const move = e => {
      const next = Math.max(60, size + sign * ((column ? e.clientX : e.clientY) - start));
      layout.sizes[name] = next + 'px';
      document.documentElement.style.setProperty(sizeVars[name], next + 'px');
    };
    const done = () => {
      split.removeEventListener('pointermove', move);
      split.classList.remove('active');
      document.body.classList.remove('dragging');
      remember();
    };
    split.addEventListener('pointermove', move);
    split.addEventListener('pointerup', done, { once: true });
    split.addEventListener('pointercancel', done, { once: true });
  });
}

// --- Start ------------------------------------------------------------------------------------------------

(async () => {
  try {
    await loadProject();
    const project = state.project;
    // zaczynamy od pierwszego okna, bo tam widać wszystkie panele; bez okien od pliku programu
    const first = project.units.find(u => u.form) || project.units[0];
    if (first) await select({ form: first.form || '', script: first.script || '' });
    else if (project.app) await select({ form: '', script: 'app.slogic' });
    else check();
    // adres z #database otwiera od razu okno bazy (odnośnik ze spisu aplikacji)
    if (location.hash === '#database') area('database');
  } catch (error) {
    status(error.message, true);
  }
})();
