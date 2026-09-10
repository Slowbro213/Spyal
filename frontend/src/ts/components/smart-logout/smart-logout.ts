import { navigateToPage } from '@alspy/spa';

export class SmartLogout extends HTMLElement {
  constructor() {
    super();
    this.attachShadow({ mode: 'open' }).innerHTML = `
      <style>
        :host {
          display: inline-flex;
        }
        button {
          display: inline-flex;
          align-items: center;
          justify-content: center;
          min-height: var(--control-height, 2.875rem);
          padding: 0.5rem 1.25rem;
          font: inherit;
          font-size: 1rem;
          font-weight: 600;
          color: var(--secondary-coral, #fb7185);
          background: transparent;
          border: 1px solid var(--secondary-coral-dark, #be123c);
          border-radius: var(--radius, 0.625rem);
          cursor: pointer;
          transition: background-color 150ms, color 150ms;
        }
        button:hover:not(:disabled) {
          background: var(--secondary-coral-dark, #be123c);
          color: var(--text-primary, #fff);
        }
        button:focus-visible {
          outline: 2px solid var(--primary-teal, #14b8a6);
          outline-offset: 2px;
        }
        button:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }
      </style>
      <button part="button" type="button">
        <slot>Dil</slot>
      </button>
    `;
  }

  connectedCallback() {
    this.shadowRoot
      ?.querySelector('button')
      ?.addEventListener('click', this._logout.bind(this));
  }

  async _logout() {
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
  }

  _goHome() {
    if (window.location.pathname === '/') return;
    void navigateToPage('/');
  }
}

customElements.define('smart-logout', SmartLogout);
