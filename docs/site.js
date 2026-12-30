// Shared by the calendar and the download guide. The source version and
// publicly downloadable release are independent.
const REPO = 'Lonely0710/live-doki-app';
const GITHUB = 'https://github.com/' + REPO;
const $ = selector => document.querySelector(selector);
const params = new URLSearchParams(location.search);
const languages = ['zh', 'ja', 'en'];
let savedLanguage;
try { savedLanguage = localStorage.getItem('lc-lang'); } catch {}
let LANG = [params.get('lang'), savedLanguage, ...(navigator.languages || [navigator.language])
  .map(code => code.split('-')[0])].find(code => languages.includes(code)) || 'en';

async function api(path) {
  try {
    const response = await fetch('https://api.github.com/repos/' + REPO + '/' + path, {
      headers:{Accept:'application/vnd.github+json'},
      signal:globalThis.AbortSignal?.timeout?.(10000)
    });
    if (response.ok) return await response.json();
  } catch {}
  return null;
}

function setParam(key, value) {
  const url = new URL(location.href);
  url.searchParams.set(key, value);
  history.replaceState(null, '', url);
}

function translate(strings) {
  document.documentElement.lang = LANG === 'zh' ? 'zh-CN' : LANG;
  if (strings.title) document.title = strings.title;
  $('meta[name=description]').content = strings.desc;
  document.querySelectorAll('[data-i]').forEach(el => {
    el.textContent = strings[el.dataset.i];
  });
  document.querySelectorAll('[data-local]').forEach(link => {
    const url = new URL(link.href);
    url.searchParams.set('lang', LANG);
    link.href = url;
  });
  document.querySelectorAll('#lang button').forEach(button => {
    const active = button.dataset.l === LANG;
    button.classList.toggle('on', active);
    button.setAttribute('aria-pressed', String(active));
  });
}

function setupLanguages(render) {
  $('#lang').onclick = event => {
    const code = event.target.dataset.l;
    if (!languages.includes(code) || code === LANG) return;
    LANG = code;
    try { localStorage.setItem('lc-lang', code); } catch {}
    setParam('lang', code);
    render();
  };
  render();
}

// Touch screens have no persistent hover. Replay on every press.
document.addEventListener('pointerdown', event => {
  if (event.pointerType === 'mouse' || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  const target = event.target.closest('a,button,.tstub');
  const control = target?.matches('.tstub') ? target.closest('.ticket').nextElementSibling : target;
  if (!control || !(control.matches('.download-icon,.out-link,.history-link,.disclosure') || control.querySelector('.icon'))) return;
  control.classList.add('icon-tap');
  for (const motion of control.getAnimations({subtree:true})) {
    if (motion.animationName === 'kubai') motion.currentTime = 0;
  }
});
document.addEventListener('animationend', event => {
  if (event.animationName === 'kubai') event.target.closest('.icon-tap')?.classList.remove('icon-tap');
});
