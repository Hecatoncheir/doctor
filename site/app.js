'use strict';

const $ = selector => document.querySelector(selector);
const $$ = selector => [...document.querySelectorAll(selector)];
const tr = (ru, en) => root.lang === 'ru' ? ru : en;
const motion = matchMedia('(prefers-reduced-motion: reduce)');
const release = $('.release b').textContent;
const repo = 'https://github.com/Hecatoncheir/doctor';
const nav = $('#nav');
const navToggle = $('#navToggle');

function setNav(open) {
  nav.classList.toggle('open', open);
  navToggle.setAttribute('aria-expanded', open);
}

function closeMenus(except) {
  $$('details[open]').forEach(menu => {
    if (menu !== except) menu.open = false;
  });
  if (except !== nav && except !== navToggle) setNav(false);
}

navToggle.onclick = () => setNav(!nav.classList.contains('open'));
document.addEventListener('click', event => {
  closeMenus(event.target.closest('details, #navToggle'));
});
document.addEventListener('keydown', event => {
  if (event.key !== 'Escape') return;
  const active = $('details[open] summary') || (nav.classList.contains('open') && navToggle);
  closeMenus();
  if (active) active.focus();
});
document.addEventListener('focusin', event => {
  closeMenus(event.target.closest('details, nav, #navToggle'));
});

function updateControls() {
  $('#langLabel').textContent = root.lang.toUpperCase();
  $('#themeIcon').setAttribute('href', root.dataset.theme === 'dark' ? '#moon' : '#sun');
  for (const key of Object.keys(settings)) {
    for (const option of $$('#' + key + ' button')) {
      option.setAttribute('aria-pressed', settings[key] === option.dataset[key]);
    }
  }
}

for (const key of Object.keys(settings)) {
  const menu = document.getElementById(key);
  menu.addEventListener('click', event => {
    const value = event.target.closest('button')?.dataset[key];
    if (!value) return;
    settings[key] = value;
    try { localStorage.setItem('doctor.' + key, value); } catch {}
    applyPreferences();
    if (key === 'lang') translate();
    updateControls();
    menu.open = false;
    menu.querySelector('summary').focus();
  });
}

palette.addEventListener('change', () => { applyPreferences(); updateControls(); });
window.addEventListener('languagechange', () => {
  applyPreferences();
  translate();
  updateControls();
});

// Данные демонстрации остаются в браузере.
const sample = [
  ['cpu.usage', 'INFO', '24%', 'AMD Ryzen 7', '8C / 16T', 'У процессора есть запас для новых задач.', 'The processor has room for more work.', [16,19,17,26,21,28,25,48,38,19,22,18,27,24,32,28,29,23,37,44,55,33,35,22,19,26,24]],
  ['system.memory', 'PASS', '38%', 'DDR5', '12.2 / 32 GiB', 'Свободно 19,8 ГиБ. Нехватки памяти нет.', '19.8 GiB available. No memory pressure.', [30,30,31,34,32,33,33,34,33,35,34,34,34,35,36,37,36,36,38,37,36,37,38]],
  ['storage.mounts', 'WARN', '92%', '/home · ext4', '460 / 500 GiB', 'Осталось 8% свободного места. Освободите 10 ГиБ, чтобы вернуться к 10%.', '8% free space left. Free 10 GiB to reach 10%.', [65,65,66,70,72,72,70,75,78,78,78,81,84,86,86,88,89,89,92]],
  ['hardware.sensors', 'INFO', '48 °C', 'CPU · Tctl', 'max 90 °C', 'Температура процессора ниже порога датчика.', 'The CPU temperature is below the sensor threshold.', [40,45,43,47,45,45,50,53,58,51,46,49,45,47,52,48]],
  ['network.interfaces', 'PASS', '1 Gbit/s', 'Ethernet', 'eno1', 'Проводное подключение активно. График показывает входящий трафик.', 'Wired connection is active. The graph shows incoming traffic.', [4,5,4,30,65,40,47,25,15,12,16,56,47,19,2,3,7,2,10,20,19]],
  ['system.services', 'PASS', '0 failed', 'systemd', '86 active', 'Служб с ошибками нет.', 'No failed services.', [79,79,80,81,81,82,82,84,84,85,85,86,86,86]]
];
let selected = 0;
let progress = sample.length;
let timer;

function nameOf(row) {
  return tr(row[1],row[2]);
}

function displayValue(index) {
  const [id,,value] = sample[index];
  if (id === 'system.services') return tr('Ошибок 0',value);
  if (id === 'network.interfaces') return tr('1 Гбит/с',value);
  return value;
}

function displayDetails() {
  const [id, status, , label, reading, ru, en, trend] = sample[selected];
  const value = displayValue(selected);
  const points = trend.map((v,i) => (i * 400 / (trend.length - 1)).toFixed(2) + ',' + (98-v)).join(' ');
  const panel = $('#resultBody');
  const unit = reading.replace('GiB',tr('ГиБ','GiB')).replace('86 active',tr('86 активных','86 active'));
  panel.innerHTML = `
    <div class="detail-title"><span class="check-name"></span><b>${value}</b></div>
    <div class="metric"><span>${label}</span><span>${unit}</span></div>
    <svg viewBox="0 0 400 100" class="graph" aria-hidden="true" preserveAspectRatio="none">
      <defs><linearGradient id="tint" x1="0" x2="0" y1="0" y2="1">
        <stop stop-color="currentColor" stop-opacity=".29"/><stop offset="1" stop-color="currentColor" stop-opacity=".02"/>
      </linearGradient></defs>
      <polygon points="0,100 ${points} 400,100" fill="url(#tint)"/>
      <path d="M${points}" pathLength="1"/>
    </svg>
    <p>${tr(ru,en)}</p>`;
  panel.querySelector('.check-name').textContent = nameOf(checks.find(row => row[0] === id));
  panel.style.setProperty('--accent', status === 'WARN' ? 'var(--amber)' : '');
  if (!motion.matches) panel.animate([{opacity: .45, transform:'translateY(4px)'},{opacity:1,transform:'none'}],{duration:270});
}

function showResult() {
  $$('#results button').forEach((el,i) => {
    const done = i < progress;
    el.setAttribute('aria-pressed', i === selected);
    el.classList.toggle('busy', !done);
    el.querySelector('.status').textContent = done ? sample[i][1] : '···';
    el.querySelector('.value').textContent = done ? displayValue(i) : '—';
  });
  $('#counter').textContent = tr('Проверено ', 'Checked ') + progress + '/' + sample.length;
  displayDetails();
}

function selectCheck(index, focus = false) {
  clearTimeout(timer);
  progress = sample.length;
  selected = index;
  showResult();
  if (focus) $('#results').children[index].focus({preventScroll:true});
}

function renderDemo() {
  $('#results').replaceChildren();
  sample.forEach(([id,status],index) => {
    const button = document.createElement('button');
    button.className = 'row';
    button.title = 'doctor check ' + id;
    button.innerHTML = `<span class="status ${status.toLowerCase()}"></span><span class="check-name"></span><span class="value"></span>`;
    button.querySelector('.check-name').textContent = nameOf(checks.find(row => row[0] === id));
    button.onclick = () => selectCheck(index);
    $('#results').append(button);
  });
  showResult();
}

$('#results').onkeydown = event => {
  if (!['ArrowDown','ArrowUp'].includes(event.key)) return;
  event.preventDefault();
  const active = [...$('#results').children].indexOf(event.target);
  selectCheck((active + (event.key === 'ArrowDown' ? 1 : -1) + sample.length) % sample.length, true);
};

function play() {
  clearTimeout(timer);
  if (motion.matches) return selectCheck(2);
  progress = 0;
  function step() {
    selected = progress++;
    showResult();
    if (progress < sample.length) timer = setTimeout(step, 780);
    else timer = setTimeout(() => selectCheck(2), 980);
  }
  step();
}

$('#repeat').onclick = play;
$('#watch').onclick = () => {
  clearTimeout(timer);
  timer = setTimeout(play, motion.matches ? 0 : 550);
};

const categories = {
  arch:['Arch Linux','Arch Linux'], audio:['Аудио','Audio'], cpu:['Процессор','CPU'], gpu:['Видеокарта','GPU'],
  graphics:['Графика','Graphics'], hardware:['Оборудование','Hardware'], memory:['Память','Memory'],
  network:['Сеть','Network'], packages:['Пакеты','Packages'], power:['Питание','Power'],
  security:['Безопасность','Security'], storage:['Накопители','Storage'], system:['Система','System']
};
const category = $('#category');
const query = $('#query');
let page = 0;
const pageSize = 6;
let noticeTimer;

async function copy(command, button) {
  try {
    await navigator.clipboard.writeText(command);
    $('#notice').textContent = tr('Команда скопирована','Command copied');
    const icon = button.querySelector('use');
    icon.setAttribute('href','#tick');
    setTimeout(() => icon.setAttribute('href','#copy'),1400);
    $('#notice').classList.add('show');
    clearTimeout(noticeTimer);
    noticeTimer = setTimeout(() => $('#notice').classList.remove('show'),2000);
  } catch {
    window.prompt(tr('Скопируйте команду','Copy this command'), command);
  }
}

function renderCatalog() {
  const search = query.value.toLowerCase().trim();
  const found = checks.filter(([id,ru,en,group]) =>
    (!category.value || category.value === group) && [id,ru,en].some(label => label.toLowerCase().includes(search)));
  const start = page * pageSize;
  const list = $('#catalog');
  list.replaceChildren();
  for (const row of found.slice(start,start+pageSize)) {
    const [id,,,,os] = row;
    const platform = os === 'arch' ? 'Arch Linux' : os === 'linux' ? 'Linux' : 'Linux · macOS · Windows';
    const entry = document.createElement('div');
    entry.className = 'entry';
    entry.innerHTML = '<span></span><code></code><small></small><button><svg><use href="#copy"/></svg></button>';
    entry.querySelector('span').textContent = nameOf(row);
    entry.querySelector('code').textContent = id;
    entry.querySelector('small').textContent = platform;
    const button = entry.querySelector('button');
    const command = 'doctor check ' + id;
    button.title = tr('Скопировать ', 'Copy ') + command;
    button.setAttribute('aria-label', button.title);
    button.onclick = () => copy(command,button);
    list.append(entry);
  }
  if (!found.length) {
    const msg = document.createElement('p');
    msg.textContent = tr('Ничего не найдено. Попробуйте другое название или категорию.','No matches. Try another name or category.');
    list.append(msg);
  }
  $('#total').textContent = (found.length ? (start+1)+'–'+Math.min(start+pageSize,found.length) : '0') + ' / ' + found.length;
  $('#prev').disabled = page === 0;
  $('#next').disabled = start + pageSize >= found.length;
}

function filter() {page = 0; renderCatalog();}
query.oninput = filter;
category.onchange = filter;
$('#next').onclick = () => {page++; renderCatalog();};
$('#prev').onclick = () => {page--; renderCatalog();};

const arch = $('#arch');
const edition = $('#edition');
const device = navigator.userAgentData?.platform || navigator.platform;
let os = /win/i.test(device) ? 'windows' : /mac/i.test(device) ? 'darwin' : 'linux';
if (/arm64|aarch64/i.test(navigator.userAgent)) arch.value = 'arm64';

function renderDownload() {
  const files = {linux:'linux-'+arch.value+'.run',windows:'windows-'+arch.value+'-setup.exe',darwin:'macos-universal.dmg'};
  arch.hidden = os === 'darwin';
  edition.options[1].disabled = !arch.hidden && arch.value !== 'amd64';
  if (edition.options[1].disabled) edition.value = 'cli';
  const desktop = edition.value === 'desktop' && !edition.hidden;
  const filename = (desktop ? 'Doctor-Desktop-' : 'Doctor-') + release + '-' + files[os];
  const instructions = {
    linux:tr('Скачайте установщик и выполните команду в каталоге загрузки без sudo. Для запуска введите doctor.',
      'Download the installer and run this command in the download directory without sudo. Type doctor to start.'),
    windows:tr('Откройте скачанный файл .exe, завершите установку и запустите Doctor через меню «Пуск».',
      'Run the downloaded .exe, complete the installation and launch Doctor from the Start menu.'),
    darwin:tr('Откройте образ .dmg и запустите Install Doctor.command. Подходит для Intel и Apple Silicon.',
      'Open the .dmg image and run Install Doctor.command. Works on Intel and Apple Silicon.')
  };
  if (desktop) {
    instructions.linux = tr('Для Linux x86-64 с GTK 3. Выполните команду без sudo. Откройте Doctor Desktop в меню приложений.',
      'For Linux x86-64 with GTK 3. Run this command without sudo, then open Doctor Desktop from the application menu.');
    instructions.windows = tr('Запустите установщик для Windows x64 и откройте Doctor Desktop через меню «Пуск».',
      'Run the Windows x64 installer and open Doctor Desktop from the Start menu.');
    instructions.darwin = tr('Откройте образ и перетащите Doctor Desktop в «Программы». Для Intel и Apple Silicon.',
      'Open the image and drag Doctor Desktop to Applications. Supports Intel and Apple silicon.');
  }
  $$('.oses button').forEach(b => b.setAttribute('aria-pressed', b.dataset.os === os));
  $('#command').hidden = os !== 'linux';
  $('#signing').hidden = os === 'linux';
  $('#instructions').textContent = instructions[os];
  $('#command code').textContent = 'sh ./' + filename;
  $('#download').href = repo + '/releases/download/' + release + '/' + filename;
  $('#download span').textContent = tr('Скачать ', 'Download ') + (desktop ? 'Doctor Desktop ' : 'Doctor ') + release + ' (.' + filename.split('.').pop() + ')';
}

$('#command button').onclick = event => copy($('#command code').textContent,event.currentTarget);
edition.onchange = arch.onchange = renderDownload;
$$('.oses button').forEach(btn => btn.onclick = () => { os = btn.dataset.os; renderDownload(); });

function translate() {
  document.title = tr('Doctor — диагностика системы в терминале','Doctor — system diagnostics in your terminal');
  $('#docsLink').href = repo + '/blob/main/' + tr('readme.md', 'readme.en.md');
  $$('[data-en]').forEach(el => {
    el.dataset.ru ??= el.textContent;
    el.textContent = tr(el.dataset.ru,el.dataset.en);
  });
  $$('[data-label]').forEach(el => {
    el.dataset.original ??= el.getAttribute('aria-label');
    el.setAttribute('aria-label',tr(el.dataset.original,el.dataset.label));
  });
  $('#repeat').setAttribute('aria-label',tr('Повторить демонстрацию','Replay demo'));
  query.placeholder = tr('Поиск по названию или ID','Search by name or ID');
  const group = category.value;
  category.replaceChildren(new Option(tr('Все категории','All categories'),''));
  for (const [id,label] of Object.entries(categories)) category.add(new Option(tr(...label),id));
  category.value = group;
  renderDemo();
  renderCatalog();
  renderDownload();
}

function animateLandscape() {
  for (let i=0; i<49; i++) {
    const light = document.createElement('i');
    const star = i < 32;
    if (star) light.className = 'star';
    const x = star ? 3 + Math.random()*90 : (i%4 === 0 ? 91 + Math.random()*7 : 43 + Math.random()*21);
    light.style.left = x + '%';
    light.style.top = (star ? 2 + Math.random()*28 : 42 + Math.random()*37) + '%';
    light.style.animationDelay = -Math.random()*7 + 's';
    light.style.animationDuration = 2.5 + Math.random()*5 + 's';
    $('#lights').append(light);
  }
}

translate();
updateControls();
animateLandscape();
if ('IntersectionObserver' in window && !motion.matches) {
  const observer = new IntersectionObserver(entries => {
    for (const item of entries) if (item.isIntersecting) {
      item.target.classList.remove('ready');
      observer.unobserve(item.target);
    }
  },{rootMargin:'60px'});
  $$('.reveal').forEach(el => {el.classList.add('ready'); observer.observe(el);});
}
