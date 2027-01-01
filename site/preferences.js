// Устанавливаем язык и палитру до первого отображения.
const root = document.documentElement;
const palette = matchMedia('(prefers-color-scheme: dark)');
const choices = {lang: ['auto','ru','en'], theme: ['auto','dark','light']};

function preference(key) {
  try {
    const saved = localStorage.getItem('doctor.' + key);
    if (choices[key].includes(saved)) return saved;
  } catch {}
  return 'auto';
}

const settings = {lang: preference('lang'), theme: preference('theme')};

function applyPreferences() {
  const languages = navigator.languages?.length ? navigator.languages : [navigator.language];
  const automatic = languages.map(code => code.toLowerCase().split('-')[0])
    .find(code => code === 'ru' || code === 'en') || 'en';
  root.lang = settings.lang === 'auto' ? automatic : settings.lang;
  root.dataset.theme = settings.theme === 'auto' ? (palette.matches ? 'dark' : 'light') : settings.theme;
}

applyPreferences();

// Сначала загружаем иллюстрацию выбранной темы.
const cover = document.createElement('link');
cover.rel = 'preload';
cover.as = 'image';
cover.fetchPriority = 'high';
cover.href = root.dataset.theme === 'dark' ? './night.png' : './day.png';
document.head.append(cover);
