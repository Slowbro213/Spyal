import { navigateToPage } from '@alspy/spa';

export class SmartLogout extends HTMLElement {
  constructor() {
    super();
    this.attachShadow({ mode: 'open' }).innerHTML = `
      <style>
        :host {
          display: inline-flex;
        }
        :host([hidden]) { display: none; }
        button {
          display: inline-flex;
          align-items: center;
          justify-content: center;
          min-height: var(--control-height, 2.875rem);
          gap: 0.5rem;
          padding: 0.5rem 0.9rem;
          font: inherit;
          font-size: 1rem;
          font-weight: 600;
          color: var(--secondary-coral, #fb7185);
          background: transparent;
          border: 1px solid var(--secondary-coral-dark, #be123c);
          border-radius: 999px;
          cursor: pointer;
          transition: background-color 150ms, color 150ms, transform 150ms;
        }
        button:hover:not(:disabled) {
          background: var(--secondary-coral-dark, #be123c);
          color: var(--text-primary, #fff);
          transform: translateY(-1px);
        }
        button:focus-visible {
          outline: 2px solid var(--primary-teal, #14b8a6);
          outline-offset: 2px;
        }
        button:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }
        svg {
          width: 1.05rem;
          height: 1.05rem;
          fill: none;
          stroke: currentColor;
          stroke-width: 2;
          stroke-linecap: round;
          stroke-linejoin: round;
        }
        @media (max-width: 767px) {
          :host { width: 100%; }
          button { width: 100%; border-radius: .8rem; }
        }
      </style>
      <button part="button" type="button">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M10 17l5-5-5-5"/><path d="M15 12H3"/><path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4"/></svg>
        <slot>Dil</slot>
      </button>
    `;
  }

  connectedCallback() {
    this.hidden = this.getAttribute('data-authenticated') !== 'true';
    this.shadowRoot
      ?.querySelector('button')
      ?.addEventListener('click', this._logout);
    document.addEventListener('auth:authenticated', this._show);
    document.addEventListener('auth:expire', this._hide);
  }

  disconnectedCallback() {
    this.shadowRoot
      ?.querySelector('button')
      ?.removeEventListener('click', this._logout);
    document.removeEventListener('auth:authenticated', this._show);
    document.removeEventListener('auth:expire', this._hide);
  }

  _show = () => {
    this.hidden = false;
  };

  _hide = () => {
    this.hidden = true;
  };

  _logout = async () => {
    const btn = this?.shadowRoot?.querySelector('button');
    if (btn) btn.disabled = true;

    try {
      const res = await fetch('/logout', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'X-Requested-With': 'smart-logout' },
      });

      if (!res.ok) throw new Error(res.statusText || 'Logout failed');

      const data = await res.json().catch(() => ({}));

      document.dispatchEvent(
        new CustomEvent('auth:expire', {
          detail: { response: data, res },
          bubbles: true,
          composed: true,
        })
      );

      // Logging out mid-game leaves the page showing a room this session can no
      // longer act in, so hand the player back to the landing page.
      this._goHome();
    } catch (err) {
      // The cookie is cleared server-side regardless; the header still resets
      // via the auth:expire listener, so there is nothing to recover here.
      console.error('Logout failed:', err);
    } finally {
      if (btn) btn.disabled = false;
    }
  };

  _goHome() {
    if (window.location.pathname === '/') return;
    void navigateToPage('/');
  }
}

customElements.define('smart-logout', SmartLogout);
