// Keep in sync with context/theme-provider.tsx.
try {
  var t = localStorage.getItem('classlab-theme')
  var dark =
    t === 'dark' ||
    (t !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches)
  document.documentElement.classList.add(dark ? 'dark' : 'light')
} catch (e) {}
