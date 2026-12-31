// The dashboard and player can run on different devices and origins.
const uiLang = (() => {
  try {
    const saved = localStorage.getItem('rbr.language');
    if (saved === 'ja' || saved === 'en') return saved;
  } catch {}
  return /^ja(-|$)/i.test(navigator.language) ? 'ja' : 'en';
})();

// Only call on UI strings, never on user-entered content or stored enum values.
function tr(text) {
  if (uiLang === 'ja' || !text || typeof text !== 'string') return text;
  if (Object.hasOwn(translations, text)) return translations[text];
  const key = text.trim();
  if (Object.hasOwn(translations, key)) return text.replace(key, () => translations[key]);
  // Diagnostic fields with a runtime build number, port, distro or failure stage.
  return text.replace('Windows 11 x64 ・ ビルド ', 'Windows 11 x64 · Build ')
    .replace('Windows のユーザードライブ ', 'Windows user drive ')
    .replace('利用不可 ・ ', 'Unavailable · ')
    .replace('このPCの ', 'Install missing software in ')
    .replace(' に不足しているソフトを追加します。内容を確認してから進めてください。', ' on this PC. Review before continuing.')
    .replace(' の VERSION が 2 であることを確認し、再診断してください。', ' must show VERSION 2. Check again.')
    .replace(/^配信を起動できません。(.+)で停止しました（([A-Z0-9_]+)）。?$/, (_, stage, code) =>
      'Stream startup failed at ' + (translations[stage] || stage) + ' (' + code + ').');
}

function initLanguage() {
  document.documentElement.lang = uiLang;
  if (uiLang === 'en') {
    // This runs once on static markup, before any API response is rendered.
    const walker = document.createTreeWalker(document, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) {
      const node = walker.currentNode;
      if (!node.parentElement?.matches('style,script')) node.data = tr(node.data);
    }
    for (const attr of ['aria-label','title','alt','placeholder']) {
      for (const element of document.querySelectorAll('['+attr+']')) {
        element.setAttribute(attr,tr(element.getAttribute(attr)));
      }
    }
    const guide = document.querySelector('a[href="/tailscale-guide"]');
    if (guide) guide.href = '/tailscale-guide?lang=en';
    const wsl = document.querySelector('a[href*="learn.microsoft.com/ja-jp/"]');
    if (wsl) wsl.href = wsl.href.replace('/ja-jp/', '/en-us/');
  }
  const button = document.getElementById('language');
  button.lang = uiLang==='ja' ? 'en' : 'ja';
  button.title = uiLang==='ja' ? 'Switch to English' : '日本語に切り替え';
  button.setAttribute('aria-label',button.title);
  button.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true">
    <circle cx="12" cy="12" r="9.5"/><ellipse cx="12" cy="12" rx="4.2" ry="9.5"/><path d="M2.5 12h19"/>
  </svg><span class="lang-full">${uiLang==='ja'?'English':'日本語'}</span><span class="lang-short">${button.lang.toUpperCase()}</span>`;
  button.onclick = () => {
    if (typeof allowLanguageChange === 'function' && !allowLanguageChange()) return;
    try { localStorage.setItem('rbr.language',button.lang); }
    catch { (typeof toast === 'function' ? toast : window.alert)(tr('この端末で言語を保存できません。')); return; }
    location.reload();
  };
}
initLanguage();
