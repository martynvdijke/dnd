export function preferredTheme(): 'light' | 'dark' {
  try {
    const saved = localStorage.getItem('villum-theme');
    if (saved === 'dark' || saved === 'light') return saved;
  } catch { /* localStorage unavailable */ }
  // No explicit choice yet: follow the operating system preference.
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function'
    && window.matchMedia('(prefers-color-scheme: dark)').matches) {
    return 'dark';
  }
  return 'light';
}

export function toggleTheme(): void {
  const html = document.documentElement;
  const isDark = html.getAttribute('data-theme') === 'dark';
  const newTheme = isDark ? 'light' : 'dark';
  html.setAttribute('data-theme', newTheme);
  try { localStorage.setItem('villum-theme', newTheme); } catch { /* ignore */ }
  updateThemeIcon();
}

export function updateThemeIcon(): void {
  const icon = document.getElementById('themeIcon');
  if (!icon) return;
  const isDark = document.documentElement.getAttribute('data-theme') === 'dark';
  icon.className = isDark ? 'fa-solid fa-sun' : 'fa-solid fa-moon';
}

export function initTheme(): void {
  document.documentElement.setAttribute('data-theme', preferredTheme());
  updateThemeIcon();
}

export function toggleEink(): void {
  const html = document.documentElement;
  const active = html.classList.toggle('eink');
  if (active) {
    document.cookie = 'eink=1;path=/;max-age=31536000';
  } else {
    document.cookie = 'eink=;path=/;max-age=0';
  }
}
