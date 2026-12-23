import { describe, it, expect, afterEach, vi } from 'vitest';

// Minimal Bootstrap Modal stand-in: toggles the `show` class and fires the
// lifecycle events the confirm dialog listens for, so the dialog's show/hide
// timing can be tested in happy-dom without the real transition machinery.
vi.mock('bootstrap', () => {
  const instances = new WeakMap<HTMLElement, any>();
  class Modal {
    element: HTMLElement;
    constructor(el: HTMLElement) {
      this.element = el;
      instances.set(el, this);
    }
    static getInstance(el: HTMLElement): Modal | null {
      return instances.get(el) ?? null;
    }
    show(): void {
      if (this.element.classList.contains('show')) return;
      this.element.classList.add('show');
      this.element.dispatchEvent(new Event('shown.bs.modal'));
    }
    hide(): void {
      if (!this.element.classList.contains('show')) return;
      this.element.classList.remove('show');
      this.element.dispatchEvent(new Event('hidden.bs.modal'));
    }
  }
  class Toast {
    show(): void { /* noop */ }
    hide(): void { /* noop */ }
  }
  return { Modal, Toast };
});

import { esc, attrEscape, jsEscape, shouldClearModalChrome, confirmDialog } from './dom';

describe('esc', () => {
  it('escapes html', () => {
    expect(esc('<b>')).toContain('&lt;');
  });
});

describe('attrEscape', () => {
  it('escapes double and single quotes', () => {
    expect(attrEscape(`a"b'c`)).toBe('a&quot;b&#39;c');
  });
  it('escapes & < >', () => {
    expect(attrEscape('&<>')).toBe('&amp;&lt;&gt;');
  });
});

describe('jsEscape', () => {
  it('escapes single quote', () => {
    expect(jsEscape("a'b")).toBe("a\\'b");
  });
  it('escapes backslash', () => {
    expect(jsEscape('a\\b')).toBe('a\\\\b');
  });
  it('escapes double quote', () => {
    expect(jsEscape('a"b')).toBe('a\\"b');
  });
  it('breaks </script>', () => {
    expect(jsEscape('</script>')).toContain('\\/script');
    expect(jsEscape('</script>')).not.toContain('</script>');
    expect(jsEscape('</SCRIPT>')).not.toContain('</SCRIPT>');
  });
  it('escapes newlines and < > &', () => {
    expect(jsEscape('a\nb\rc<d>e&f')).toBe('a\\nb\\rc\\x3cd\\x3ee\\x26f');
  });
});

describe('shouldClearModalChrome', () => {
  afterEach(() => {
    document.body.innerHTML = '';
    document.body.className = '';
  });

  it('keeps chrome while the target modal is still visible', () => {
    document.body.innerHTML = '<div id="genericModal" class="modal show"></div>';
    const el = document.getElementById('genericModal');
    expect(shouldClearModalChrome(el)).toBe(false);
  });

  it('keeps chrome while another modal is still visible', () => {
    document.body.innerHTML = '<div id="genericModal" class="modal"></div><div id="other" class="modal show"></div>';
    expect(shouldClearModalChrome(document.getElementById('genericModal'))).toBe(false);
  });

  it('allows chrome cleanup when nothing is visible', () => {
    document.body.innerHTML = '<div id="genericModal" class="modal"></div>';
    expect(shouldClearModalChrome(document.getElementById('genericModal'))).toBe(true);
  });

  it('allows chrome cleanup when the modal element is missing', () => {
    expect(shouldClearModalChrome(null)).toBe(true);
  });
});

describe('confirmDialog', () => {
  afterEach(() => {
    document.body.innerHTML = '';
    document.body.className = '';
  });

  const modal = (): HTMLElement => {
    const el = document.getElementById('confirmModal');
    expect(el, 'confirm dialog should exist').not.toBeNull();
    return el as HTMLElement;
  };
  const cancelBtn = (): HTMLButtonElement => document.getElementById('confirmModalCancel') as HTMLButtonElement;
  const acceptBtn = (): HTMLButtonElement => document.getElementById('confirmModalAccept') as HTMLButtonElement;

  it('renders accessible defaults in a modal created on demand', async () => {
    const pending = confirmDialog('Delete this character?');
    const el = modal();

    expect(el.getAttribute('role')).toBe('dialog');
    expect(el.getAttribute('aria-modal')).toBe('true');
    expect(el.getAttribute('aria-labelledby')).toBe('confirmModalTitle');
    expect(el.getAttribute('aria-describedby')).toBe('confirmModalMessage');
    expect(el.getAttribute('data-testid')).toBe('confirm-dialog');
    expect(el.id).toBe('confirmModal');

    expect(document.getElementById('confirmModalTitle')!.textContent).toBe('Confirm');
    expect(document.getElementById('confirmModalMessage')!.textContent).toBe('Delete this character?');
    expect(document.getElementById('confirmModalMessage')!.classList.contains('confirm-dialog-message')).toBe(true);
    expect(cancelBtn().textContent).toBe('Cancel');
    expect(acceptBtn().textContent).toBe('Confirm');
    expect(cancelBtn().classList.contains('btn-outline-secondary')).toBe(true);
    expect(acceptBtn().classList.contains('btn-danger')).toBe(true);
    expect(acceptBtn().classList.contains('btn-primary')).toBe(false);

    // Initial focus lands on the safe choice.
    expect(document.activeElement).toBe(cancelBtn());

    cancelBtn().click();
    await expect(pending).resolves.toBe(false);
  });

  it('uses custom title, labels and a primary accept when not destructive', async () => {
    const pending = confirmDialog('Save the draft?', {
      title: 'Save Draft',
      confirmLabel: 'Save',
      cancelLabel: 'Keep editing',
      destructive: false,
    });

    expect(document.getElementById('confirmModalTitle')!.textContent).toBe('Save Draft');
    expect(cancelBtn().textContent).toBe('Keep editing');
    expect(acceptBtn().textContent).toBe('Save');
    expect(acceptBtn().classList.contains('btn-primary')).toBe(true);
    expect(acceptBtn().classList.contains('btn-danger')).toBe(false);

    acceptBtn().click();
    await expect(pending).resolves.toBe(true);
  });

  it('resets title, labels and button classes between calls', async () => {
    const first = confirmDialog('First?', { title: 'Custom', confirmLabel: 'Do it', destructive: false });
    cancelBtn().click();
    await expect(first).resolves.toBe(false);

    const second = confirmDialog('Second?');
    expect(document.getElementById('confirmModalTitle')!.textContent).toBe('Confirm');
    expect(cancelBtn().textContent).toBe('Cancel');
    expect(acceptBtn().textContent).toBe('Confirm');
    expect(acceptBtn().classList.contains('btn-danger')).toBe(true);
    expect(acceptBtn().classList.contains('btn-primary')).toBe(false);
    // The same dialog element is reused.
    expect(document.querySelectorAll('#confirmModal')).toHaveLength(1);

    acceptBtn().click();
    await expect(second).resolves.toBe(true);
  });

  it('resolves false when cancelled and hides the dialog', async () => {
    const pending = confirmDialog('Delete?');
    expect(modal().classList.contains('show')).toBe(true);
    cancelBtn().click();
    await expect(pending).resolves.toBe(false);
    expect(modal().classList.contains('show')).toBe(false);
  });

  it('resolves true only when accepted', async () => {
    const pending = confirmDialog('Delete?');
    acceptBtn().click();
    await expect(pending).resolves.toBe(true);
    expect(modal().classList.contains('show')).toBe(false);
  });

  it('treats Escape as a cancel', async () => {
    const pending = confirmDialog('Delete?');
    modal().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
    await expect(pending).resolves.toBe(false);
    expect(modal().classList.contains('show')).toBe(false);
  });

  it('treats a hidden modal without a decision as a cancel', async () => {
    const pending = confirmDialog('Delete?');
    const el = modal();
    el.classList.remove('show');
    el.dispatchEvent(new Event('hidden.bs.modal'));
    await expect(pending).resolves.toBe(false);
  });

  it('treats a backdrop click as a cancel', async () => {
    const pending = confirmDialog('Delete?');
    modal().click();
    await expect(pending).resolves.toBe(false);
    expect(modal().classList.contains('show')).toBe(false);
  });

  it('cancels when the header close button is used', async () => {
    const pending = confirmDialog('Delete?');
    const close = modal().querySelector('.btn-close') as HTMLElement;
    expect(close).not.toBeNull();
    close.click();
    await expect(pending).resolves.toBe(false);
    expect(modal().classList.contains('show')).toBe(false);
  });

  it('restores focus to the opener on close', async () => {
    const opener = document.createElement('button');
    opener.textContent = 'Delete';
    document.body.appendChild(opener);
    opener.focus();
    expect(document.activeElement).toBe(opener);

    const pending = confirmDialog('Delete?');
    expect(document.activeElement).toBe(cancelBtn());

    acceptBtn().click();
    await expect(pending).resolves.toBe(true);
    expect(document.activeElement).toBe(opener);
  });

  it('resolves a superseded call as cancelled instead of hanging', async () => {
    const first = confirmDialog('First?');
    const second = confirmDialog('Second?', { confirmLabel: 'Second' });
    await expect(first).resolves.toBe(false);
    expect(document.getElementById('confirmModalMessage')!.textContent).toBe('Second?');
    expect(acceptBtn().textContent).toBe('Second');

    acceptBtn().click();
    await expect(second).resolves.toBe(true);
  });

  it('writes the message as text, never as HTML', async () => {
    const pending = confirmDialog('<img src=x onerror=alert(1)>');
    const message = document.getElementById('confirmModalMessage')!;
    expect(message.querySelector('img')).toBeNull();
    expect(message.textContent).toBe('<img src=x onerror=alert(1)>');
    cancelBtn().click();
    await expect(pending).resolves.toBe(false);
  });
});
