import { useRef, useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Dialog } from '../ui/dialog';

describe('dialog primitive', () => {
  it('Happy path: exposes dialog role and title', () => {
    render(<Dialog open title="Confirm" onClose={() => {}} />);
    expect(screen.getByRole('dialog', { name: /Confirm/i })).toBeInTheDocument();
  });

  it('Happy path: the accessible name comes from the title element, not a label copy', () => {
    render(<Dialog open title="Confirm" onClose={() => {}} />);
    const dialog = screen.getByRole('dialog');
    const title = screen.getByRole('heading', { name: 'Confirm' });
    expect(dialog).not.toHaveAttribute('aria-label');
    expect(dialog).toHaveAttribute('aria-labelledby', title.id);
  });

  it('Edge: scrim activation closes dialog', async () => {
    const close = vi.fn();
    const { container } = render(<Dialog open title="X" onClose={close} />);
    fireEvent.click(container.querySelector('.lg-dialog__scrim')!);
    expect(close).toHaveBeenCalledTimes(1);
  });

  it('Happy path: Escape asks to close once', () => {
    const close = vi.fn();
    render(<Dialog open title="X" onClose={close} />);
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(close).toHaveBeenCalledTimes(1);
  });

  it('Happy path: actions render in the dialog footer', () => {
    render(
      <Dialog
        open
        title="Confirm"
        onClose={() => {}}
        actions={
          <>
            <button type="button">Cancel</button>
            <button type="button">Delete</button>
          </>
        }
      />,
    );
    const footer = screen.getByRole('dialog').querySelector('.lg-dialog__actions');
    expect(footer).not.toBeNull();
    expect(within(footer as HTMLElement).getByRole('button', { name: 'Delete' })).toBeVisible();
  });

  it('Happy path: a close label renders a named icon close button', async () => {
    const user = userEvent.setup();
    const close = vi.fn();
    const { container } = render(<Dialog open title="X" closeLabel="Close" onClose={close} />);
    expect(container.querySelector('.lg-dialog__close svg')).not.toBeNull();
    await user.click(screen.getByRole('button', { name: 'Close' }));
    expect(close).toHaveBeenCalledTimes(1);
  });

  it('Happy path: the danger tone marks the panel', () => {
    const { container } = render(<Dialog open title="X" tone="danger" onClose={() => {}} />);
    expect(container.querySelector('.lg-dialog__panel--danger')).not.toBeNull();
  });

  it('Happy path: the focus trap wraps forward and backward inside the panel', () => {
    render(
      <Dialog open title="X" onClose={() => {}}>
        <button type="button">First</button>
        <button type="button">Last</button>
      </Dialog>,
    );
    const first = screen.getByRole('button', { name: 'First' });
    const last = screen.getByRole('button', { name: 'Last' });
    last.focus();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Tab' });
    expect(first).toHaveFocus();
    fireEvent.keyDown(screen.getByRole('dialog'), { key: 'Tab', shiftKey: true });
    expect(last).toHaveFocus();
  });

  it('Happy path: an initial focus target takes the focus instead of the panel', () => {
    function Harness() {
      const [ref] = useState(() => ({ current: null as HTMLButtonElement | null }));
      return (
        <Dialog open title="X" onClose={() => {}} initialFocusRef={ref}>
          <button type="button" ref={ref}>
            Inside
          </button>
        </Dialog>
      );
    }
    render(<Harness />);
    expect(screen.getByRole('button', { name: 'Inside' })).toHaveFocus();
  });

  it('Happy path: closing restores focus to the element that opened the dialog', async () => {
    const user = userEvent.setup();

    function Harness() {
      const [open, setOpen] = useState(false);
      const ref = useRef<HTMLButtonElement>(null);
      return (
        <>
          <button type="button" onClick={() => setOpen(true)}>
            Open
          </button>
          <Dialog open={open} title="X" onClose={() => setOpen(false)} initialFocusRef={ref}>
            <button type="button" ref={ref}>
              Inside
            </button>
          </Dialog>
        </>
      );
    }

    render(<Harness />);
    const trigger = screen.getByRole('button', { name: 'Open' });
    await user.click(trigger);
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();
  });

  it('Edge: a recreated onClose does not rerun the focus effect', () => {
    const { rerender } = render(
      <Dialog open title="X" onClose={() => {}}>
        <button type="button">Inside</button>
      </Dialog>,
    );
    const inside = screen.getByRole('button', { name: 'Inside' });
    inside.focus();
    rerender(
      <Dialog open title="X" onClose={() => {}}>
        <button type="button">Inside</button>
      </Dialog>,
    );
    expect(inside).toHaveFocus();
  });

  it('Happy path: an extra panel class is appended to the dialog panel', () => {
    const { container } = render(
      <Dialog open title="X" className="lg-test__panel" onClose={() => {}} />,
    );
    const panel = container.querySelector('.lg-dialog__panel');

    expect(panel).toHaveClass('lg-dialog__panel', 'lg-test__panel');
  });

  it('Happy path: a supplied titleId names the dialog and the title', () => {
    render(<Dialog open title="Terms" titleId="terms-title" onClose={() => {}} />);

    expect(screen.getByRole('dialog')).toHaveAttribute('aria-labelledby', 'terms-title');
    expect(screen.getByRole('heading', { name: 'Terms' })).toHaveAttribute('id', 'terms-title');
  });

  it('Happy path: an error slot sits above the actions as an alert', () => {
    const { container } = render(
      <Dialog
        open
        title="X"
        error="The server refused"
        onClose={() => {}}
        actions={<button type="button">Retry</button>}
      />,
    );
    const alert = screen.getByRole('alert');
    const actions = container.querySelector('.lg-dialog__actions');

    expect(alert).toHaveTextContent('The server refused');
    expect(alert).toHaveClass('lg-dialog__error');
    expect(alert.compareDocumentPosition(actions!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('Edge: Escape reaches only the topmost open dialog', () => {
    const outer = vi.fn();
    const inner = vi.fn();
    const { rerender } = render(
      <>
        <Dialog open title="Outer" onClose={outer} />
        <Dialog open title="Inner" onClose={inner} />
      </>,
    );

    fireEvent.keyDown(document, { key: 'Escape' });
    expect(inner).toHaveBeenCalledTimes(1);
    expect(outer).not.toHaveBeenCalled();

    rerender(
      <>
        <Dialog open title="Outer" onClose={outer} />
        <Dialog open={false} title="Inner" onClose={inner} />
      </>,
    );
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(outer).toHaveBeenCalledTimes(1);
    expect(inner).toHaveBeenCalledTimes(1);
  });

  it('Happy path: description and children sit in the one scroll body, header and actions outside it', () => {
    const { container } = render(
      <Dialog
        open
        title="Consent"
        description="Read before you continue"
        closeLabel="Close"
        error="Try again"
        actions={<button type="button">Allow</button>}
        onClose={() => {}}
      >
        <p>Long body</p>
      </Dialog>,
    );
    const body = container.querySelector('.lg-dialog__body');
    expect(body).not.toBeNull();
    expect(body).toContainElement(screen.getByText('Read before you continue'));
    expect(body).toContainElement(screen.getByText('Long body'));
    expect(body).not.toContainElement(screen.getByRole('heading', { name: 'Consent' }));
    expect(body).not.toContainElement(screen.getByRole('alert'));
    expect(body).not.toContainElement(screen.getByRole('button', { name: 'Allow' }));
    expect(body).not.toContainElement(screen.getByRole('button', { name: 'Close' }));
  });

  it('Edge: an empty dialog still renders the body wrapper without a tab stop', () => {
    const { container } = render(<Dialog open title="Empty" onClose={() => {}} />);
    const body = container.querySelector('.lg-dialog__body');
    expect(body).not.toBeNull();
    expect(body).not.toHaveAttribute('tabindex');
    expect(body?.childElementCount).toBe(0);
  });

  it('Happy path: an overflowing body becomes a keyboard tab stop', () => {
    const heights = vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(900);
    const client = vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(300);
    try {
      const { container } = render(
        <Dialog open title="Long" onClose={() => {}}>
          <p>Lots of text</p>
        </Dialog>,
      );
      expect(container.querySelector('.lg-dialog__body')).toHaveAttribute('tabindex', '0');
    } finally {
      heights.mockRestore();
      client.mockRestore();
    }
  });

  it('Edge: a body that fits is not a tab stop, and a resize re-measures it', () => {
    const heights = vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockReturnValue(200);
    const client = vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(300);
    try {
      const { container } = render(
        <Dialog open title="Short" onClose={() => {}}>
          <p>Brief</p>
        </Dialog>,
      );
      const body = container.querySelector('.lg-dialog__body');
      expect(body).not.toHaveAttribute('tabindex');
      heights.mockReturnValue(900);
      fireEvent(window, new Event('resize'));
      expect(body).toHaveAttribute('tabindex', '0');
    } finally {
      heights.mockRestore();
      client.mockRestore();
    }
  });

  it('Edge: content that grows while open makes the body a tab stop through ResizeObserver', () => {
    let notify: (() => void) | undefined;
    const observed: Element[] = [];
    class FakeResizeObserver {
      constructor(callback: () => void) {
        notify = callback;
      }
      observe(target: Element) {
        observed.push(target);
      }
      disconnect() {}
      unobserve() {}
    }
    vi.stubGlobal('ResizeObserver', FakeResizeObserver);
    let height = 200;
    const scroll = vi
      .spyOn(HTMLElement.prototype, 'scrollHeight', 'get')
      .mockImplementation(() => height);
    const client = vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(300);
    try {
      const { container } = render(
        <Dialog open title="Grows" onClose={() => {}}>
          <p>Async text</p>
        </Dialog>,
      );
      const body = container.querySelector('.lg-dialog__body');
      expect(body).not.toHaveAttribute('tabindex');
      expect(observed).toContain(body);
      expect(observed).toContain(body?.firstElementChild);
      height = 900;
      act(() => notify?.());
      expect(body).toHaveAttribute('tabindex', '0');
    } finally {
      scroll.mockRestore();
      client.mockRestore();
      vi.unstubAllGlobals();
    }
  });
});
