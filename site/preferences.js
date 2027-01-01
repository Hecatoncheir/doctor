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
  const language = navigator.language.toLowerCase().split('-')[0];
  const automatic = language === 'ru' ? 'ru' : 'en';
  root.lang = settings.lang === 'auto' ? automatic : settings.lang;
  root.dataset.theme = settings.theme === 'auto' ? (palette.matches ? 'dark' : 'light') : settings.theme;
}

applyPreferences();
