import { confirmDialog, esc, showModal, toast } from './lib/dom';
import { api } from './lib/api';
import { expose } from './lib/expose';
import { showView } from './navigation';

interface ShareLink {
  token: string;
  url: string;
  entity_type: string;
  entity_id: number;
  label?: string;
  created_at: string;
  expires_at?: string;
}

const TYPE_LABELS: Record<string, string> = {
  character: 'Character',
  party: 'Party',
  note: 'Note',
  journal: 'Journal',
  map: 'Map',
  upload: 'File',
  recap: 'Recap',
  table: 'Table Screen',
};

function typeLabel(t: string): string {
  return TYPE_LABELS[t] || t;
}

// parseShareDate understands the SQL timestamps the API returns
// ("2026-12-23 22:00:00", stored in UTC) as well as ISO strings. Returns null
// for empty or unparseable values so callers can fall back to the raw text.
function parseShareDate(raw?: string): Date | null {
  const trimmed = (raw || '').trim();
  if (!trimmed) return null;
  try {
    let value = trimmed;
    if (/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}(:\d{2})?$/.test(trimmed)) {
      value = trimmed.replace(' ', 'T') + 'Z';
    }
    const d = new Date(value);
    return Number.isNaN(d.getTime()) ? null : d;
  } catch {
    return null;
  }
}

function formatShareDate(raw?: string): string {
  const trimmed = (raw || '').trim();
  if (!trimmed) return '';
  const d = parseShareDate(trimmed);
  if (!d) return trimmed;
  try {
    return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' });
  } catch {
    return trimmed;
  }
}

function isShareExpired(raw?: string): boolean {
  if (!raw) return false;
  const d = parseShareDate(raw);
  return !!d && d.getTime() < Date.now();
}

// shareEntity creates a share link for any supported entity and shows the URL
// modal so the user can copy or email it.
export async function shareEntity(entityType: string, entityId: number, entityName?: string): Promise<void> {
  try {
    const result = await api('POST', '/api/share', {
      entity_type: entityType,
      entity_id: entityId,
    });
    const name = entityName || result.label || '';
    showModal(`Share ${typeLabel(entityType)}`, `
      <p>Anyone with this link can view it${name ? `: <strong>${esc(name)}</strong>` : ''}.</p>
      <div class="input-group mb-3">
        <input class="form-control" id="shareUrl" value="${esc(result.url)}" readonly onclick="this.select()">
        <button class="btn btn-gold" onclick="copyShareUrl()" aria-label="Copy link"><i class="fa-solid fa-copy" aria-hidden="true"></i></button>
      </div>
      <div class="d-flex gap-2">
        <button class="btn btn-primary flex-grow-1" onclick="window.open('mailto:?subject=${encodeURIComponent('Check this out')}&body=${encodeURIComponent(result.url)}','_blank')"><i class="fa-solid fa-envelope me-1" aria-hidden="true"></i>Email</button>
        <button class="btn btn-outline-secondary" onclick="hideModal()">Close</button>
      </div>
    `);
  } catch (e: any) {
    toast(e.message, true);
  }
}

function renderLinkList(links: ShareLink[]): string {
  if (!links.length) {
    return `
      <div class="empty-state text-center py-5">
        <i class="fa-solid fa-share-nodes fa-3x mb-2 d-block text-muted" aria-hidden="true"></i>
        <p class="fw-bold mb-1">No Shared Links Yet</p>
        <p class="small text-muted mb-0">Use the share button on a character, party, note, journal, map, or file to create one.</p>
      </div>`;
  }
  return links.map((l) => {
    const created = formatShareDate(l.created_at);
    const expires = formatShareDate(l.expires_at);
    const expired = !!l.expires_at && isShareExpired(l.expires_at);
    const metaParts: string[] = [];
    if (created) metaParts.push(`<span>Created ${esc(created)}</span>`);
    if (expires) {
      metaParts.push(`<span class="${expired ? 'text-danger fw-semibold' : ''}">${expired ? 'Expired' : 'Expires'} ${esc(expires)}</span>`);
    }
    const meta = metaParts.join('<span class="text-muted" aria-hidden="true">&middot;</span>');
    return `
    <div class="d-flex flex-wrap justify-content-between align-items-center gap-2 border-bottom py-2" data-testid="share-link-row">
      <div class="min-w-0 flex-grow-1">
        <div class="text-truncate"><strong>${esc(l.label || l.url)}</strong> <span class="badge badge-muted ms-1">${typeLabel(l.entity_type)}</span></div>
        <a class="small text-break d-inline-block" href="${esc(l.url)}" target="_blank" rel="noopener">${esc(l.url)}</a>
        ${meta ? `<div class="small text-muted d-flex flex-wrap gap-2 mt-1" data-testid="share-link-meta">${meta}</div>` : ''}
      </div>
      <div class="d-flex gap-2 flex-shrink-0" data-testid="share-link-actions">
        <button type="button" class="btn btn-sm btn-outline-primary" onclick="copyShareLink(this)" data-url="${esc(l.url)}" title="Copy link" aria-label="Copy link"><i class="fa-solid fa-copy" aria-hidden="true"></i></button>
        <button type="button" class="btn btn-sm btn-outline-danger" onclick="revokeShareLink('${l.token}')" title="Revoke link" aria-label="Revoke link"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>
      </div>
    </div>
  `;
  }).join('');
}

// fallbackCopyText copies through a temporary textarea when the async clipboard
// API is unavailable (older browsers, insecure contexts, denied permission).
function fallbackCopyText(text: string): boolean {
  if (typeof document === 'undefined' || !document.body) return false;
  let ta: HTMLTextAreaElement | null = null;
  try {
    ta = document.createElement('textarea');
    ta.value = text;
    ta.setAttribute('readonly', '');
    ta.setAttribute('aria-hidden', 'true');
    ta.style.position = 'fixed';
    ta.style.top = '-1000px';
    ta.style.left = '-1000px';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    ta.setSelectionRange(0, text.length);
    if (typeof document.execCommand !== 'function') return false;
    return document.execCommand('copy') === true;
  } catch {
    return false;
  } finally {
    if (ta && ta.parentNode) ta.parentNode.removeChild(ta);
  }
}

// copyShareLink copies the share URL carried on the clicked button's data-url
// attribute and reports the result with a toast. It never throws.
export async function copyShareLink(source: HTMLElement | string | null): Promise<void> {
  const url = typeof source === 'string' ? source : (source?.dataset?.url || '');
  if (!url) {
    toast('Could not copy link', true);
    return;
  }
  let copied = false;
  try {
    const clipboard = typeof navigator !== 'undefined' ? navigator.clipboard : undefined;
    if (clipboard && typeof clipboard.writeText === 'function') {
      await clipboard.writeText(url);
      copied = true;
    }
  } catch {
    copied = false;
  }
  if (!copied) copied = fallbackCopyText(url);
  if (copied) toast('Link copied');
  else toast('Could not copy link', true);
}

// showSharedLinks renders the routed Shared Links view with every link the user
// has created. It is used by the sidebar/More-sheet entries and the router.
export async function showSharedLinks(): Promise<void> {
  showView('shared');
  const container = document.getElementById('sharedLinksList');
  if (!container) return;
  container.innerHTML = '<div class="text-center text-muted py-4"><i class="fa-solid fa-spinner fa-spin me-2"></i>Loading shared links...</div>';
  try {
    const links = await api('GET', '/api/share') as ShareLink[];
    container.innerHTML = renderLinkList(Array.isArray(links) ? links : []);
  } catch (e: any) {
    container.innerHTML = `<div class="alert alert-danger mb-0" role="alert">${esc(e.message || 'Could not load shared links.')}</div>`;
    toast(e.message, true);
  }
}

// Back-compat alias for callers that still open the old management dialog.
export async function openSharedLinks(): Promise<void> {
  return showSharedLinks();
}

// revokeShareLink confirms, deletes a link and refreshes the Shared Links view.
export async function revokeShareLink(token: string): Promise<void> {
  const ok = await confirmDialog('Revoke this link? It will stop working immediately.', { confirmLabel: 'Revoke' });
  if (!ok) return;
  try {
    await api('DELETE', '/api/share/' + encodeURIComponent(token));
    await showSharedLinks();
  } catch (e: any) {
    toast(e.message, true);
  }
}

expose('shareEntity', shareEntity);
expose('showSharedLinks', showSharedLinks);
expose('openSharedLinks', openSharedLinks);
expose('copyShareLink', copyShareLink);
expose('revokeShareLink', revokeShareLink);
