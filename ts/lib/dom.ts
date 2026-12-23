// @ts-ignore — bootstrap has no type declarations, used for modal handling
import * as bootstrap from 'bootstrap';
import { expose } from './expose';

let modalEl: HTMLElement | null = null;
let loadingCount = 0;
let loadingTimer: ReturnType<typeof setTimeout> | null = null;
let modalReturnFocus: HTMLElement | null = null;

function getModal(): any {
  if (!modalEl) modalEl = document.getElementById('genericModal');
  if (modalEl) {
    modalEl.setAttribute('role', 'dialog');
    modalEl.setAttribute('aria-modal', 'true');
    if (document.getElementById('genericModalTitle')) {
      modalEl.setAttribute('aria-labelledby', 'genericModalTitle');
    }
  }
  let inst = bootstrap.Modal.getInstance(modalEl!);
  if (!inst) inst = new bootstrap.Modal(modalEl!, { backdrop: true, keyboard: true });
  return inst;
}

export function esc(s: string | null | undefined): string {
  if (!s) return '';
  const d = document.createElement('div'); d.textContent = s; return d.innerHTML;
}

export function attrEscape(s: string | null | undefined): string {
  if (!s) return '';
  return String(s).replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/'/g, '&#39;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

export function jsEscape(s: string | null | undefined): string {
  if (!s) return '';
  return String(s)
    .replace(/\\/g, '\\\\')
    .replace(/'/g, "\\'")
    .replace(/"/g, '\\"')
    .replace(/\n/g, '\\n')
    .replace(/\r/g, '\\r')
    .replace(/<\/script/gi, '<\\/script')
    .replace(/&/g, '\\x26')
    .replace(/</g, '\\x3c')
    .replace(/>/g, '\\x3e');
}

export function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

export function showModal(title: string, bodyHtml: string): void {
  const modal = getModal();
  const active = document.activeElement;
  if (active instanceof HTMLElement && active !== document.body) modalReturnFocus = active;
  document.getElementById('genericModalTitle')!.textContent = title;
  const body = document.getElementById('genericModalBody')!;
  body.innerHTML = bodyHtml;
  // Process any HTMX attributes (hx-trigger="load", hx-get, etc.) in the
  // newly inserted content. Without this, HTMX is unaware of elements
  // added via innerHTML and hx-trigger="load" never fires.
  const htmx = (window as any).htmx;
  if (htmx && typeof htmx.process === 'function') {
    htmx.process(body);
  }
  modal.show();
}

/**
 * Open the shared generic modal and load a server-rendered HTMX form into it.
 * Used by FAB actions that mirror the "New ..." buttons inside HTMX lists.
 */
export function showHtmxModal(title: string, url: string): void {
  const titleEl = document.getElementById('genericModalTitle');
  const body = document.getElementById('genericModalBody');
  if (!titleEl || !body) return;
  titleEl.textContent = title;
  const loading = '<div class="text-center py-3"><i class="fa-solid fa-spinner fa-spin me-1" aria-hidden="true"></i>Loading...</div>';
  const modal = getModal();
  const active = document.activeElement;
  if (active instanceof HTMLElement && active !== document.body) modalReturnFocus = active;
  body.innerHTML = loading;
  modal.show();
  const htmx = (window as any).htmx;
  if (htmx && typeof htmx.ajax === 'function') {
    htmx.ajax('GET', url, { target: body, swap: 'innerHTML' });
  } else {
    fetch(url, { credentials: 'include' })
      .then((r) => r.text())
      .then((html) => {
        body.innerHTML = html;
        if (htmx && typeof htmx.process === 'function') htmx.process(body);
      })
      .catch(() => {
        body.innerHTML = '<div class="alert alert-danger mb-0" role="alert">Could not load the form.</div>';
      });
  }
}

let pendingHide: HTMLElement | null = null;

// The backdrop and the body scroll lock are shared by every Bootstrap modal on
// the page, so they may only be cleared once no dialog is still visible.
// Otherwise hiding one dialog leaves another one open without a backdrop and
// with the page scrolled behind it.
export function shouldClearModalChrome(el: HTMLElement | null): boolean {
  if (el && el.classList.contains('show')) return false;
  return !document.querySelector('.modal.show');
}

function clearModalChrome(el: HTMLElement | null): void {
  if (!shouldClearModalChrome(el)) return;
  document.querySelectorAll('.modal-backdrop').forEach(x => x.remove());
  document.body.classList.remove('modal-open');
  document.body.style.removeProperty('padding-right');
}

export function hideModal(): void {
  const modal = getModal();
  const el = document.getElementById('genericModal');
  modal.hide();
  clearModalChrome(el);
  const restore = modalReturnFocus;
  modalReturnFocus = null;
  if (restore && restore.isConnected) {
    setTimeout(() => { try { restore.focus(); } catch { /* element gone */ } }, 0);
  }
  if (!el || !el.classList.contains('show')) {
    pendingHide = null;
    return;
  }
  if (pendingHide === el) return;
  // Bootstrap ignores hide() while the opening fade is still running, so a
  // close issued right after open (scripted or a quick click) is a no-op.
  // Retry once the modal has finished appearing; the hidden listener cancels
  // the retry when hide() did take effect.
  pendingHide = el;
  const detach = (): void => {
    el.removeEventListener('shown.bs.modal', onShown);
    el.removeEventListener('hidden.bs.modal', onHidden);
    if (pendingHide === el) pendingHide = null;
  };
  const onShown = (): void => {
    el.removeEventListener('shown.bs.modal', onShown);
    modal.hide();
  };
  const onHidden = (): void => {
    detach();
    clearModalChrome(el);
  };
  el.addEventListener('shown.bs.modal', onShown);
  el.addEventListener('hidden.bs.modal', onHidden);
}

// ─── Accessible confirm dialog ────────────────────────────────────────────────
//
// One shared #confirmModal backs every destructive (and occasional positive)
// question in the app. The dialog is rendered from the static markup in
// app.html/admin.html when present, and created on demand otherwise so unit
// tests and any page can call confirmDialog() without shipping markup.

export interface ConfirmDialogOptions {
  title?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  /** Style the accept button as destructive (btn-danger). Default true. */
  destructive?: boolean;
}

// Mirrors the static #confirmModal in static/app.html and static/admin.html.
const CONFIRM_MODAL_FALLBACK = `
<div class="modal fade confirm-dialog" id="confirmModal" tabindex="-1" role="dialog" aria-modal="true" aria-labelledby="confirmModalTitle" aria-describedby="confirmModalMessage" data-testid="confirm-dialog">
  <div class="modal-dialog modal-dialog-centered">
    <div class="modal-content">
      <div class="modal-header">
        <h2 class="modal-title" id="confirmModalTitle">Confirm</h2>
        <button type="button" class="btn-close" aria-label="Close"></button>
      </div>
      <div class="modal-body">
        <p class="confirm-dialog-message mb-0" id="confirmModalMessage"></p>
      </div>
      <div class="modal-footer">
        <button type="button" class="btn btn-outline-secondary" id="confirmModalCancel" data-testid="confirm-dialog-cancel">Cancel</button>
        <button type="button" class="btn btn-danger" id="confirmModalAccept" data-testid="confirm-dialog-accept">Confirm</button>
      </div>
    </div>
  </div>
</div>`;

let confirmEl: HTMLElement | null = null;
let confirmInstance: any = null;
let confirmInstanceEl: HTMLElement | null = null;
let confirmResolve: ((value: boolean) => void) | null = null;
let confirmShown = false;
let confirmReturnFocus: HTMLElement | null = null;
const wiredConfirmEls = new WeakSet<HTMLElement>();

function focusConfirmCancel(el: HTMLElement): void {
  const cancel = el.querySelector<HTMLElement>('#confirmModalCancel');
  if (!cancel) return;
  try {
    cancel.focus();
  } catch {
    /* element not focusable yet */
  }
}

function settleConfirm(value: boolean): void {
  const resolve = confirmResolve;
  if (!resolve) return;
  confirmResolve = null;
  resolve(value);
}

function restoreConfirmFocus(): void {
  const restore = confirmReturnFocus;
  confirmReturnFocus = null;
  if (!restore || !restore.isConnected) return;
  const focusNow = (): void => {
    try {
      restore.focus();
    } catch {
      /* element gone */
    }
  };
  focusNow();
  // A browser can hand focus to the dialog on the same tick it gets hidden;
  // re-assert once the hide has fully settled.
  setTimeout(() => {
    if (document.activeElement !== restore && restore.isConnected) focusNow();
  }, 0);
}

function hideConfirmModal(): void {
  const el = confirmEl;
  if (!el) return;
  if (confirmInstance) {
    try {
      confirmInstance.hide();
      return;
    } catch {
      /* fall through to the manual hide below */
    }
  }
  if (!el.classList.contains('show') && el.style.display === 'none') return;
  el.classList.remove('show');
  el.style.display = 'none';
  document.body.classList.remove('modal-open');
  el.dispatchEvent(new Event('hidden.bs.modal'));
}

function showConfirmModal(): void {
  const el = confirmEl;
  if (!el) return;
  if (!el.classList.contains('show')) {
    if (confirmInstance) {
      try {
        confirmInstance.show();
      } catch {
        /* ignore — a retry happens on the next lifecycle event */
      }
    } else {
      // No Bootstrap instance (e.g. a bare test page): display it directly.
      el.style.display = 'block';
      el.classList.add('show');
      el.removeAttribute('aria-hidden');
      document.body.classList.add('modal-open');
    }
  }
  if (el.classList.contains('show')) {
    if (confirmResolve) confirmShown = true;
    focusConfirmCancel(el);
  }
}

function wireConfirmModal(el: HTMLElement): void {
  if (wiredConfirmEls.has(el)) return;
  wiredConfirmEls.add(el);

  el.addEventListener('click', (e) => {
    const target = e.target;
    if (!(target instanceof Element)) return;
    if (target.closest('#confirmModalAccept')) {
      e.preventDefault();
      settleConfirm(true);
      hideConfirmModal();
      return;
    }
    if (target.closest('#confirmModalCancel')) {
      e.preventDefault();
      settleConfirm(false);
      hideConfirmModal();
      return;
    }
    // The header close X (and any other bootstrap dismiss control) cancels.
    // Handling it directly keeps the dialog usable even when a second copy of
    // Bootstrap (e.g. the admin shell's script tag) owns the data-api.
    if (target.closest('.btn-close') || target.closest('[data-bs-dismiss="modal"]')) {
      e.preventDefault();
      settleConfirm(false);
      hideConfirmModal();
      return;
    }
    // Clicking the dimmed area outside the dialog resolves as a cancel even
    // when Bootstrap's own backdrop handler is unavailable.
    if (target === el) {
      settleConfirm(false);
      hideConfirmModal();
    }
  });

  el.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      e.preventDefault();
      settleConfirm(false);
      hideConfirmModal();
    }
  });

  el.addEventListener('shown.bs.modal', () => {
    if (confirmResolve) {
      confirmShown = true;
      focusConfirmCancel(el);
    } else {
      // A close was requested while the opening transition was still running;
      // Bootstrap ignores hide() then, so hide once the show has finished.
      hideConfirmModal();
    }
  });

  el.addEventListener('hidden.bs.modal', () => {
    if (confirmResolve) {
      if (confirmShown) {
        // Escape, the close X, or the backdrop dismissed the dialog with no
        // explicit choice.
        confirmShown = false;
        settleConfirm(false);
      } else {
        // A new confirm was requested while the old dialog was still closing;
        // Bootstrap ignored show(), so open it now that the element is hidden.
        showConfirmModal();
        return;
      }
    }
    confirmShown = false;
    restoreConfirmFocus();
  });
}

function ensureConfirmModal(): HTMLElement | null {
  let el = confirmEl && confirmEl.isConnected ? confirmEl : document.getElementById('confirmModal');
  if (!el) {
    if (!document.body) return null;
    document.body.insertAdjacentHTML('beforeend', CONFIRM_MODAL_FALLBACK);
    el = document.getElementById('confirmModal');
  }
  if (!el) return null;
  confirmEl = el;
  // Bootstrap's hide() strips these attributes, so set them on every call.
  el.setAttribute('role', 'dialog');
  el.setAttribute('aria-modal', 'true');
  el.setAttribute('aria-labelledby', 'confirmModalTitle');
  el.setAttribute('aria-describedby', 'confirmModalMessage');
  if (!el.getAttribute('data-testid')) el.setAttribute('data-testid', 'confirm-dialog');

  if (!confirmInstance || confirmInstanceEl !== el) {
    try {
      confirmInstance = typeof bootstrap.Modal?.getInstance === 'function'
        ? bootstrap.Modal.getInstance(el)
        : null;
      if (!confirmInstance) {
        confirmInstance = new bootstrap.Modal(el, { backdrop: true, keyboard: true });
      }
      confirmInstanceEl = el;
    } catch {
      confirmInstance = null;
      confirmInstanceEl = null;
    }
  }
  wireConfirmModal(el);
  return el;
}

/**
 * Ask the user to confirm an action in the shared accessible modal.
 * Resolves `true` only when the accept button is chosen; Cancel, Escape, the
 * close X, a backdrop click, or another confirmDialog() call while this one is
 * pending all resolve `false`. Focus returns to the element that opened it.
 */
export function confirmDialog(message: string, options?: ConfirmDialogOptions): Promise<boolean> {
  const opts = options ?? {};
  const el = ensureConfirmModal();
  const titleEl = el?.querySelector<HTMLElement>('#confirmModalTitle') ?? null;
  const messageEl = el?.querySelector<HTMLElement>('#confirmModalMessage') ?? null;
  const cancelBtn = el?.querySelector<HTMLButtonElement>('#confirmModalCancel') ?? null;
  const acceptBtn = el?.querySelector<HTMLButtonElement>('#confirmModalAccept') ?? null;
  if (!el || !titleEl || !messageEl || !cancelBtn || !acceptBtn) {
    // Without the dialog markup there is no styled way to ask; never pretend
    // the user accepted.
    return Promise.resolve(false);
  }

  // A second request replaces an unanswered one: settle the old caller as
  // cancelled so nothing awaits forever.
  if (confirmResolve) {
    const previous = confirmResolve;
    confirmResolve = null;
    previous(false);
  }

  const title = opts.title ?? 'Confirm';
  const confirmLabel = opts.confirmLabel ?? 'Confirm';
  const cancelLabel = opts.cancelLabel ?? 'Cancel';
  const destructive = opts.destructive ?? true;

  // Only capture focus outside the dialog: a re-entrant call while the dialog
  // is open should still return focus to the original opener.
  const active = document.activeElement;
  if (!(active instanceof HTMLElement && el.contains(active))) {
    confirmReturnFocus = active instanceof HTMLElement && active !== document.body && active.isConnected
      ? active
      : null;
  }

  titleEl.textContent = title;
  messageEl.textContent = message;
  cancelBtn.textContent = cancelLabel;
  acceptBtn.textContent = confirmLabel;
  cancelBtn.classList.add('btn', 'btn-outline-secondary');
  acceptBtn.classList.add('btn');
  acceptBtn.classList.toggle('btn-danger', destructive);
  acceptBtn.classList.toggle('btn-primary', !destructive);

  confirmShown = false;
  return new Promise<boolean>((resolve) => {
    confirmResolve = resolve;
    showConfirmModal();
  });
}

expose('confirmDialog', confirmDialog);

export type ToastOpts = { html?: boolean; isError?: boolean; duration?: number };
export function toast(msg: string, opts?: ToastOpts | boolean, duration = 5000): void {
  let html = false;
  let isError = false;
  let dur = duration;
  if (typeof opts === 'boolean') {
    isError = opts;
  } else if (opts && typeof opts === 'object') {
    html = !!opts.html;
    if (typeof opts.isError === 'boolean') isError = opts.isError;
    if (typeof opts.duration === 'number') dur = opts.duration;
  }
  // Back-compat: toast(msg, isError, duration) where second arg is boolean
  // If third arg meaning duration was passed positionally with boolean second, use it.
  // When opts is boolean, duration param already holds the positional duration.
  dur = dur ?? duration;
  const safe = html ? msg : esc(msg);
  const container = document.getElementById('toastContainer')!;
  const id = 'toast-' + Date.now();
  const bg = isError ? 'bg-danger' : 'bg-success';
  container.innerHTML += `
    <div class="toast align-items-center text-white ${bg} border-0 mb-2" id="${id}" role="status">
      <div class="d-flex">
        <div class="toast-body">${safe}</div>
        <button type="button" class="btn-close btn-close-white me-2 m-auto" data-bs-dismiss="toast" aria-label="Close"></button>
      </div>
    </div>`;
  const el = document.getElementById(id)!;
  new bootstrap.Toast(el, { autohide: true, delay: dur }).show();

  // Swipe-left to dismiss (touch only — mouse users unaffected).
  let startX = 0;
  let startY = 0;
  let swiping = false;
  el.addEventListener('touchstart', (e: TouchEvent) => {
    startX = e.touches[0].clientX;
    startY = e.touches[0].clientY;
    swiping = true;
  }, { passive: true });
  el.addEventListener('touchmove', (e: TouchEvent) => {
    if (!swiping) return;
    const dx = e.touches[0].clientX - startX;
    const dy = e.touches[0].clientY - startY;
    if (Math.abs(dx) > Math.abs(dy) && dx < 0) {
      el.style.transition = 'none';
      el.style.transform = `translateX(${dx}px)`;
      el.style.opacity = String(Math.max(0.2, 1 + dx / 120));
    }
  }, { passive: true });
  el.addEventListener('touchend', (e: TouchEvent) => {
    if (!swiping) return;
    swiping = false;
    const dx = e.changedTouches[0].clientX - startX;
    if (dx < -60) {
      el.style.transition = 'transform 0.22s ease, opacity 0.22s ease';
      el.style.transform = 'translateX(110%)';
      el.style.opacity = '0';
      window.setTimeout(() => el.remove(), 230);
    } else {
      el.style.transition = 'transform 0.2s ease';
      el.style.transform = '';
      el.style.opacity = '';
    }
  }, { passive: true });
  setTimeout(() => el.remove(), dur + 1000);
}

export function showLoading(): void {
  loadingCount++;
  const overlay = document.getElementById('loadingOverlay');
  if (!overlay || loadingCount > 1 || !overlay.classList.contains('d-none')) return;
  // 200ms debounce: skip the skeleton for fast requests to avoid flicker.
  loadingTimer = setTimeout(() => overlay.classList.remove('d-none'), 200);
}

export function hideLoading(): void {
  loadingCount = Math.max(0, loadingCount - 1);
  if (loadingCount > 0) return;
  if (loadingTimer) {
    clearTimeout(loadingTimer);
    loadingTimer = null;
  }
  const overlay = document.getElementById('loadingOverlay');
  if (overlay) overlay.classList.add('d-none');
}

export function $id<T extends HTMLElement>(id: string): T | null {
  return document.getElementById(id) as T | null;
}

export function $idStrict<T extends HTMLElement>(id: string): T {
  const el = document.getElementById(id) as T | null;
  if (!el) throw new Error(`Missing required element: #${id}`);
  return el;
}

export interface CompendiumPickerOptions {
  title: string;
  placeholder: string;
  search: (q: string) => Promise<any[]>;
  render: (item: any) => string;
  onPick: (item: any) => void;
}

export function openCompendiumPicker(opts: CompendiumPickerOptions): void {
  let results: any[] = [];
  let timer: ReturnType<typeof setTimeout> | null = null;
  const doSearch = async (q: string) => {
    try {
      results = await opts.search(q);
    } catch {
      results = [];
    }
    const list = document.getElementById('cpResults');
    if (!list) return;
    list.innerHTML = results.length
      ? results.map((r, i) => `<div class="cp-item" data-i="${i}" role="button" tabindex="0">${opts.render(r)}</div>`).join('')
      : '<div class="text-muted small fst-italic p-2">No results.</div>';
  };
  showModal(opts.title, `
    <input type="search" class="form-control mb-2" id="cpSearch" placeholder="${opts.placeholder}" autocomplete="off">
    <div id="cpResults" class="cp-list" style="max-height:50vh;overflow-y:auto"></div>
  `);
  const input = document.getElementById('cpSearch') as HTMLInputElement;
  const list = document.getElementById('cpResults')!;
  input.addEventListener('input', () => {
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => doSearch(input.value.trim()), 250);
  });
  list.addEventListener('click', (e) => {
    const row = (e.target as HTMLElement).closest('.cp-item') as HTMLElement | null;
    if (!row) return;
    const item = results[+row.dataset.i!];
    if (item) {
      hideModal();
      opts.onPick(item);
    }
  });
  doSearch('');
}
