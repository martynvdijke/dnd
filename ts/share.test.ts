import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

const mocks = vi.hoisted(() => ({
  api: vi.fn(),
  showModal: vi.fn(),
  toast: vi.fn(),
  confirmDialog: vi.fn(),
  showView: vi.fn(),
}));

vi.mock('./lib/api', () => ({ api: mocks.api }));
vi.mock('./lib/dom', () => ({
  esc: (s: string | null | undefined) => s ?? '',
  showModal: mocks.showModal,
  toast: mocks.toast,
  confirmDialog: mocks.confirmDialog,
}));
vi.mock('./navigation', () => ({ showView: mocks.showView }));
vi.mock('./lib/expose', () => ({ expose: () => {} }));

import { shareEntity, showSharedLinks, openSharedLinks, revokeShareLink, copyShareLink } from './share';

function listContainer(): HTMLElement {
  return document.getElementById('sharedLinksList')!;
}

describe('shareEntity', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('creates a link and shows the URL modal', async () => {
    mocks.api.mockResolvedValue({ url: 'https://x/api/share/abc', label: 'My Note' });
    await shareEntity('note', 42);
    expect(mocks.api).toHaveBeenCalledWith('POST', '/api/share', {
      entity_type: 'note',
      entity_id: 42,
    });
    expect(mocks.showModal).toHaveBeenCalledWith('Share Note', expect.stringContaining('https://x/api/share/abc'));
    expect(mocks.showModal).toHaveBeenCalledWith('Share Note', expect.stringContaining('My Note'));
  });

  it('falls back to the label from the response when no name is given', async () => {
    mocks.api.mockResolvedValue({ url: 'https://x/api/share/def', label: 'Session 12' });
    await shareEntity('journal', 7);
    expect(mocks.showModal).toHaveBeenCalledWith('Share Journal', expect.stringContaining('Session 12'));
  });

  it('shows a toast on failure', async () => {
    mocks.api.mockRejectedValue({ message: 'access denied' });
    await shareEntity('map', 1);
    expect(mocks.toast).toHaveBeenCalledWith('access denied', true);
    expect(mocks.showModal).not.toHaveBeenCalled();
  });
});

describe('showSharedLinks', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    document.body.innerHTML = '<div id="sharedLinksList"></div>';
  });

  it('switches to the shared view and renders rows with labels and revoke buttons', async () => {
    mocks.api.mockResolvedValue([
      { token: 't1', url: 'https://x/api/share/t1', entity_type: 'note', entity_id: 1, label: 'Secret Plan' },
      { token: 't2', url: 'https://x/api/share/t2', entity_type: 'upload', entity_id: 2, label: 'map.png' },
    ]);
    await showSharedLinks();
    expect(mocks.showView).toHaveBeenCalledWith('shared');
    expect(mocks.showModal).not.toHaveBeenCalled();
    const html = listContainer().innerHTML;
    expect(html).toContain('Secret Plan');
    expect(html).toContain('map.png');
    expect(html).toContain("revokeShareLink('t1')");
    expect(html).toContain('share-link-row');
    expect(html).toContain('aria-label="Revoke link"');
    expect(html).toContain('aria-label="Copy link"');
    expect(html).toContain('title="Copy link"');
    expect(html).toContain('fa-solid fa-copy');
    expect(html).toContain('onclick="copyShareLink(this)"');
    expect(html).toContain('data-url="https://x/api/share/t1"');
  });

  it('shows created and expiry metadata and marks past expiry dates as expired', async () => {
    const future = new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString().slice(0, 19).replace('T', ' ');
    const past = new Date(Date.now() - 24 * 60 * 60 * 1000).toISOString().slice(0, 19).replace('T', ' ');
    mocks.api.mockResolvedValue([
      { token: 't1', url: 'https://x/api/share/t1', entity_type: 'note', entity_id: 1, label: 'Current Plan', created_at: '2026-12-01 10:00:00', expires_at: future },
      { token: 't2', url: 'https://x/api/share/t2', entity_type: 'note', entity_id: 2, label: 'Old Plan', created_at: '2026-01-01 10:00:00', expires_at: past },
      { token: 't3', url: 'https://x/api/share/t3', entity_type: 'note', entity_id: 3, label: 'Odd Date', created_at: 'not-a-date', expires_at: 'also-bad' },
    ]);
    await showSharedLinks();
    const rows = listContainer().querySelectorAll('[data-testid="share-link-row"]');
    expect(rows).toHaveLength(3);

    const current = rows[0].textContent || '';
    expect(current).toContain('Created');
    expect(current).toContain('Expires');
    expect(current).not.toContain('Expired');

    const old = rows[1].textContent || '';
    expect(old).toContain('Expired');
    expect(old).not.toContain('Expires ');

    const odd = rows[2].textContent || '';
    expect(odd).toContain('Created not-a-date');
    expect(odd).toContain('Expires also-bad');
  });

  it('renders the empty state with title and guidance copy', async () => {
    mocks.api.mockResolvedValue([]);
    await showSharedLinks();
    const html = listContainer().innerHTML;
    expect(html).toContain('empty-state');
    expect(html).toContain('No Shared Links Yet');
    expect(html).toContain('Use the share button on a character, party, note, journal, map, or file to create one.');
  });

  it('shows a toast and an error state on failure', async () => {
    mocks.api.mockRejectedValue({ message: 'boom' });
    await showSharedLinks();
    expect(mocks.toast).toHaveBeenCalledWith('boom', true);
    expect(listContainer().innerHTML).toContain('role="alert"');
  });

  it('keeps openSharedLinks as an alias for the routed view', async () => {
    mocks.api.mockResolvedValue([]);
    await openSharedLinks();
    expect(mocks.showView).toHaveBeenCalledWith('shared');
    expect(mocks.showModal).not.toHaveBeenCalled();
  });
});

describe('revokeShareLink', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    document.body.innerHTML = '<div id="sharedLinksList"></div>';
  });

  it('does nothing when the confirm dialog is cancelled', async () => {
    mocks.confirmDialog.mockResolvedValue(false);
    await revokeShareLink('t1');
    expect(mocks.confirmDialog).toHaveBeenCalledWith(
      'Revoke this link? It will stop working immediately.',
      { confirmLabel: 'Revoke' },
    );
    expect(mocks.api).not.toHaveBeenCalled();
  });

  it('deletes the link then refreshes the list after confirmation', async () => {
    mocks.confirmDialog.mockResolvedValue(true);
    mocks.api.mockResolvedValueOnce({}).mockResolvedValueOnce([]);
    await revokeShareLink('t1');
    expect(mocks.api).toHaveBeenNthCalledWith(1, 'DELETE', '/api/share/t1');
    expect(mocks.api).toHaveBeenNthCalledWith(2, 'GET', '/api/share');
    expect(listContainer().innerHTML).toContain('No Shared Links Yet');
  });

  it('shows a toast when deletion fails', async () => {
    mocks.confirmDialog.mockResolvedValue(true);
    mocks.api.mockRejectedValue({ message: 'nope' });
    await revokeShareLink('t1');
    expect(mocks.toast).toHaveBeenCalledWith('nope', true);
  });
});

describe('copyShareLink', () => {
  function copyButton(url: string): HTMLButtonElement {
    const btn = document.createElement('button');
    btn.dataset.url = url;
    return btn;
  }

  function stubClipboard(writeText: ((text: string) => Promise<void>) | undefined): void {
    Object.defineProperty(navigator, 'clipboard', {
      value: writeText ? { writeText } : undefined,
      configurable: true,
      writable: true,
    });
  }

  beforeEach(() => {
    vi.clearAllMocks();
    document.body.innerHTML = '';
    stubClipboard(undefined);
  });

  afterEach(() => {
    stubClipboard(undefined);
    delete (document as any).execCommand;
  });

  it('copies the data-url value through the clipboard API and toasts success', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    stubClipboard(writeText);
    const btn = copyButton('https://x/api/share/t1');

    await copyShareLink(btn);

    expect(writeText).toHaveBeenCalledWith('https://x/api/share/t1');
    expect(mocks.toast).toHaveBeenCalledWith('Link copied');
    expect(document.querySelector('textarea')).toBeNull();
  });

  it('falls back to a temporary textarea and execCommand when the clipboard rejects', async () => {
    stubClipboard(vi.fn().mockRejectedValue(new Error('denied')));
    let selected = '';
    const exec = vi.fn(() => {
      const ta = document.querySelector('textarea') as HTMLTextAreaElement | null;
      selected = ta?.value || '';
      return true;
    });
    (document as any).execCommand = exec;

    await expect(copyShareLink(copyButton('https://x/api/share/t2'))).resolves.toBeUndefined();

    expect(exec).toHaveBeenCalledWith('copy');
    expect(selected).toBe('https://x/api/share/t2');
    expect(mocks.toast).toHaveBeenCalledWith('Link copied');
    expect(document.querySelector('textarea')).toBeNull();
  });

  it('toasts an error and does not throw when both copy paths fail', async () => {
    stubClipboard(vi.fn().mockRejectedValue(new Error('denied')));
    (document as any).execCommand = vi.fn(() => false);

    await expect(copyShareLink(copyButton('https://x/api/share/t3'))).resolves.toBeUndefined();

    expect(mocks.toast).toHaveBeenCalledWith('Could not copy link', true);
    expect(document.querySelector('textarea')).toBeNull();
  });

  it('handles a throwing execCommand fallback without an unhandled rejection', async () => {
    stubClipboard(vi.fn().mockRejectedValue(new Error('denied')));
    (document as any).execCommand = vi.fn(() => { throw new Error('nope'); });

    await expect(copyShareLink(copyButton('https://x/api/share/t4'))).resolves.toBeUndefined();

    expect(mocks.toast).toHaveBeenCalledWith('Could not copy link', true);
  });
});
