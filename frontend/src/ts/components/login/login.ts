import { Importance, initToast, Level } from '@alspy/services/toast';

const toast = initToast();

export class LoginButton extends HTMLElement {
  private shadow: ShadowRoot;
  private loggedIn = false;
  private buttonEl!: HTMLButtonElement;
  private overlayEl!: HTMLElement;
  private userInput!: HTMLInputElement;
  private passInput!: HTMLInputElement;
  private submitBtn!: HTMLButtonElement;

  constructor() {
    super();
    this.shadow = this.attachShadow({ mode: 'open' });

    this.shadow.innerHTML = `
      <style>
        :host { display: inline-block; }
        .login-btn {
          display: inline-flex;
          align-items: center;
          justify-content: center;
          min-height: var(--control-height, 2.875rem);
          padding: 0.5rem 1.25rem;
          font: inherit;
          font-size: 1rem;
          font-weight: 600;
          border-radius: var(--radius, 0.625rem);
          background: var(--primary-teal, #14b8a6);
          color: #06201d;
          cursor: pointer;
          border: none;
        }
        .login-btn[aria-disabled="true"] { opacity: 0.6; cursor: not-allowed; }
        .login-btn:focus-visible, .btn:focus-visible, input:focus-visible {
          outline: 2px solid var(--primary-teal, #14b8a6);
          outline-offset: 2px;
        }

        /* modal */
        .overlay {
          display: none;
          position: fixed;
          inset: 0;
          background: rgba(0, 0, 0, 0.72);
          z-index: 9999;
        }
        .overlay.show {
          display: flex;
          align-items: flex-end;
          justify-content: center;
          padding: 0;
        }
        @media (min-width: 480px) {
          .overlay.show {
            align-items: center;
            padding: 1rem;
          }
        }
        .modal {
          width: 100%;
          max-width: 420px;
          max-height: 90vh;
          overflow-y: auto;
          background: var(--background-light, #1b1b1f);
          color: var(--text-primary, #f4f4f5);
          border: 1px solid var(--border-accent, #2f2f37);
          border-radius: 16px 16px 0 0;
          padding: 1.25rem 1.25rem calc(1.25rem + env(safe-area-inset-bottom));
        }
        @media (min-width: 480px) {
          .modal { border-radius: 14px; padding: 1.5rem; }
        }
        .modal h3 { margin: 0 0 1rem; font-size: 1.125rem; }
        .field { display: flex; flex-direction: column; gap: 0.375rem; margin-bottom: 1rem; }
        .field label { font-size: 0.875rem; font-weight: 600; color: var(--text-secondary, #a1a1aa); }
        input[type="text"], input[type="password"] {
          min-height: var(--control-height, 2.875rem);
          padding: 0.625rem 0.875rem;
          font: inherit;
          font-size: 1rem;
          border-radius: var(--radius, 0.625rem);
          border: 1px solid var(--border-accent, #2f2f37);
          background: var(--background-dark, #131316);
          color: inherit;
          outline: none;
          appearance: none;
        }
        input:focus { border-color: var(--primary-teal, #14b8a6); }
        .actions {
          display: flex;
          flex-direction: column-reverse;
          gap: 0.5rem;
          margin-top: 1.25rem;
        }
        @media (min-width: 480px) {
          .actions { flex-direction: row; justify-content: flex-end; }
        }
        .btn {
          min-height: var(--control-height, 2.875rem);
          padding: 0.625rem 1.25rem;
          font: inherit;
          font-size: 1rem;
          border-radius: var(--radius, 0.625rem);
          font-weight: 600;
          cursor: pointer;
          border: 1px solid transparent;
        }
        .btn.secondary {
          background: transparent;
          color: var(--text-secondary, #a1a1aa);
          border-color: var(--border-strong, #3f3f47);
        }
        .btn.primary { background: var(--primary-teal, #14b8a6); color: #06201d; }
      </style>

      <button class="login-btn" part="button" type="button">Hyr</button>

      <div class="overlay" id="overlay" role="dialog" aria-modal="true" aria-hidden="true" aria-label="Hyr">
        <div class="modal" role="document">
          <h3>Hyr</h3>
          <div class="field">
            <label for="username">Pseudonimi</label>
            <input id="username" type="text" autocomplete="username"
              autocapitalize="none" autocorrect="off" spellcheck="false" />
          </div>
          <div class="field">
            <label for="password">Fjalëkalimi</label>
            <input id="password" type="password" autocomplete="current-password" />
          </div>
          <div class="actions">
            <button class="btn secondary" id="cancel" type="button">Anulo</button>
            <button class="btn primary" id="confirm" type="button">Hyr</button>
          </div>
        </div>
      </div>
    `;
  }

  connectedCallback() {
    this.buttonEl = this.shadow.querySelector(
      '.login-btn'
    ) as HTMLButtonElement;
    this.overlayEl = this.shadow.getElementById('overlay') as HTMLElement;
    this.userInput = this.shadow.getElementById('username') as HTMLInputElement;
    this.passInput = this.shadow.getElementById('password') as HTMLInputElement;
    this.submitBtn = this.shadow.getElementById('confirm') as HTMLButtonElement;

    this.buttonEl.addEventListener('click', this.onButtonClick.bind(this));
    this.shadow
      .getElementById('cancel')!
      .addEventListener('click', this.closeModal.bind(this));
    this.overlayEl.addEventListener('click', (e) => {
      if (e.target === this.overlayEl) this.closeModal();
    });

    this.submitBtn.addEventListener('click', this.onSubmit.bind(this));
    this.shadow.addEventListener('keydown', this.onKeyDown.bind(this));

    // Rendered into the tag by the server from the session token. It used to
    // come from a script-readable "username" cookie, which meant shipping a
    // second cookie purely so the header could read it.
    const storedUser = this.getAttribute('data-username');

    if (storedUser) {
      this.setLoggedIn(storedUser);
    }

    document.addEventListener('auth:expire', (() => {
      this.loggedIn = false;
      this.buttonEl.textContent = 'Hyr';
      this.buttonEl.setAttribute('aria-disabled', 'false');
    }) as EventListener);

    document.addEventListener('auth:authenticated', ((e: Event) => {
      const { username } = (e as CustomEvent<{ username: string }>).detail;
      this.setLoggedIn(username);
    }) as EventListener);
  }

  disconnectedCallback() {
    this.buttonEl.removeEventListener('click', this.onButtonClick.bind(this));
    this.submitBtn.removeEventListener('click', this.onSubmit.bind(this));
  }

  private onButtonClick(e: MouseEvent) {
    e.preventDefault();
    if (this.loggedIn) return;
    this.openModal();
  }

  private openModal() {
    this.overlayEl.classList.add('show');
    this.overlayEl.setAttribute('aria-hidden', 'false');
    this.userInput.value = '';
    this.passInput.value = '';
    this.userInput.focus();
    document.body.style.overflow = 'hidden';
  }

  private closeModal() {
    this.overlayEl.classList.remove('show');
    this.overlayEl.setAttribute('aria-hidden', 'true');
    document.body.style.overflow = 'auto';
  }

  private setLoggedIn(name: string) {
    this.loggedIn = true;
    this.buttonEl.textContent = name;
    this.buttonEl.setAttribute('aria-disabled', 'true');
  }

  private async onSubmit(e?: Event) {
    e?.preventDefault();
    const username = this.userInput.value.trim();
    const password = this.passInput.value;

    if (!username || !password) {
      toast.show(Level.Error, Importance.Major, {
        message: 'Plotësoni të gjitha fushat e detyrueshme!',
      });
      return;
    }

    this.submitBtn.disabled = true;
    this.submitBtn.textContent = 'Duke punuar...';

    try {
      const body = new URLSearchParams();
      body.set('username', username);
      body.set('password', password);

      const res = await fetch('/login', {
        method: 'POST',
        body: body,
      });

      if (!res.ok) {
        const txt = await res.text().catch(() => '');
        toast.show(Level.Error, Importance.Major, {
          message: txt || 'Gabim gjatë autentikimit',
        });
        this.submitBtn.disabled = false;
        this.submitBtn.textContent = 'Hyr';
        return;
      }

      this.setLoggedIn(username);
      this.closeModal();
    } catch {
      toast.show(Level.Error, Importance.Major, {
        message: 'Gabim rrjeti — provoni përsëri',
      });
    }
  }

  private onKeyDown(evt: Event) {
    const e = evt as KeyboardEvent;
    if (e.key === 'Escape') {
      this.closeModal();
    } else if (e.key === 'Enter' && this.overlayEl.classList.contains('show')) {
      this.onSubmit();
    }
  }
}

customElements.define('login-button', LoginButton);
