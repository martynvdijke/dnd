import type { BottomSheetConfig } from './types';
import { expose } from './lib/expose';

let activeSheet: HTMLElement | null = null;
let activeCleanup: (() => void) | null = null;
let activeReturnFocus: HTMLElement | null = null;
let startY = 0;
let currentY = 0;

export function openBottomSheet(config: BottomSheetConfig): void {
  const isMobile = window.innerWidth <= 768;
  if (!isMobile) {
    (window as any).showModal?.(config.title, config.content);
    return;
  }

  const existing = document.getElementById('bottom-sheet-' + config.id);
  if (existing) {
    existing.remove();
  }

  const titleId = `bottom-sheet-title-${config.id}`;
  const sheet = document.createElement('div');
  sheet.id = 'bottom-sheet-' + config.id;
  sheet.className = 'bottom-sheet';
  sheet.innerHTML = `
    <div class="bottom-sheet-backdrop"></div>
    <div class="bottom-sheet-panel" role="dialog" aria-modal="true" aria-labelledby="${titleId}" tabindex="-1">
      <div class="bottom-sheet-handle" aria-hidden="true"><div class="bottom-sheet-handle-bar"></div></div>
      <div class="bottom-sheet-header">
        <h5 class="bottom-sheet-title" id="${titleId}">${config.title}</h5>
        <button type="button" class="btn btn-sm btn-outline-secondary bottom-sheet-close" aria-label="Close">&times;</button>
      </div>
      <div class="bottom-sheet-body">${config.content}</div>
    </div>
  `;
  document.body.appendChild(sheet);
  activeSheet = sheet;

  const active = document.activeElement;
  activeReturnFocus = active instanceof HTMLElement && active !== document.body ? active : null;

  const panel = sheet.querySelector('.bottom-sheet-panel') as HTMLElement;
  const backdrop = sheet.querySelector('.bottom-sheet-backdrop') as HTMLElement;
  const handle = sheet.querySelector('.bottom-sheet-handle') as HTMLElement;
  const closeBtn = sheet.querySelector('.bottom-sheet-close') as HTMLElement;

  requestAnimationFrame(() => {
    sheet.classList.add('open');
    panel?.focus();
  });

  const removeListeners = () => {
    document.removeEventListener('touchmove', onTouchMove);
    document.removeEventListener('touchend', onTouchEnd);
    document.removeEventListener('keydown', onKeyDown);
  };

  const dismiss = () => {
    removeListeners();
    sheet.classList.remove('open');
    setTimeout(() => {
      sheet.remove();
      if (activeSheet === sheet) {
        activeSheet = null;
        activeCleanup = null;
      }
      const restore = activeReturnFocus;
      activeReturnFocus = null;
      if (restore && restore.isConnected) {
        try { restore.focus(); } catch { /* element gone */ }
      }
      config.onDismiss?.();
    }, 300);
  };
  activeCleanup = dismiss;

  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'Escape') {
      e.stopPropagation();
      dismiss();
    }
  };

  backdrop.addEventListener('click', dismiss);
  closeBtn.addEventListener('click', dismiss);
  document.addEventListener('keydown', onKeyDown);

  let dragging = false;
  handle.addEventListener('touchstart', (e) => {
    startY = e.touches[0].clientY;
    dragging = true;
  }, { passive: true });

  function onTouchMove(e: TouchEvent) {
    if (!dragging) return;
    currentY = e.touches[0].clientY;
    const diff = currentY - startY;
    if (diff > 0) {
      panel.style.transform = `translateY(${diff}px)`;
    }
  }
  function onTouchEnd() {
    if (!dragging) return;
    dragging = false;
    const diff = currentY - startY;
    if (diff > 100) {
      dismiss();
    } else {
      panel.style.transform = '';
    }
    startY = 0;
    currentY = 0;
  }
  document.addEventListener('touchmove', onTouchMove, { passive: true });
  document.addEventListener('touchend', onTouchEnd, { passive: true });
}

export function closeBottomSheet(): void {
  if (activeSheet) {
    if (activeCleanup) {
      activeCleanup();
    } else {
      activeSheet.classList.remove('open');
      setTimeout(() => {
        activeSheet?.remove();
        activeSheet = null;
      }, 300);
    }
  }
}

expose('openBottomSheet', openBottomSheet);
expose('closeBottomSheet', closeBottomSheet);
