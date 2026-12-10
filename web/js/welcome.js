if ((navigator.language || '').startsWith('fr')) { document.documentElement.lang = 'fr'; for (const n of document.querySelectorAll('[data-fr]')) n.textContent = n.dataset.fr; }
if (matchMedia('(prefers-color-scheme: dark)').matches) document.documentElement.dataset.theme = 'dark';
