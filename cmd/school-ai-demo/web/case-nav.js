(() => {
  'use strict';
  const VALID_CATS = new Set(['fde', 'school', 'college', 'trade', 'accounting', 'production', 'websites', 'tools']);
  const scriptSrc = document.currentScript?.src || '';
  const basePath = scriptSrc
    ? new URL('.', scriptSrc).pathname.replace(/\/$/, '')
    : '/ai-demo';
  const storageKey = 'ai-demo:catalog:v1:' + basePath;

  let cat = '';
  try {
    const saved = JSON.parse(sessionStorage.getItem(storageKey) || 'null');
    if (saved && typeof saved.filter === 'string' && VALID_CATS.has(saved.filter)) {
      cat = saved.filter;
    }
  } catch (_) {}

  if (!cat) {
    try {
      const ref = document.referrer ? new URL(document.referrer) : null;
      if (ref && ref.origin === location.origin && ref.pathname.replace(/\/$/, '') === basePath) {
        const refCat = ref.hash.replace(/^#/, '');
        if (VALID_CATS.has(refCat)) cat = refCat;
      }
    } catch (_) {}
  }

  if (!cat) return;

  const target = basePath + '/#' + cat;
  document.querySelectorAll('header.case-nav a.case-return, header.case-nav a.brand').forEach((link) => {
    link.setAttribute('href', target);
  });
})();
