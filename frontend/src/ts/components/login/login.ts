import { Importance, initToast, Level } from '@alspy/services/toast';
import { responseError, TurnstileWidget } from '@alspy/services/turnstile';

const toast = initToast();

export class LoginButton extends HTMLElement {
  private shadow: ShadowRoot;
  private loggedIn = false;
  private buttonEl!: HTMLButtonElement;
  private overlayEl!: HTMLElement;
  private userInput!: HTMLInputElement;
  private passInput!: HTMLInputElement;
  private submitBtn!: HTMLButtonElement;
  private labelEl!: HTMLElement;
  private captcha: TurnstileWidget | null = null;

  constructor() {
    super();
    this.shadow = this.attachShadow({ mode: 'open' });
    this.shadow.innerHTML = `
      <style>
        :host { display: inline-flex; }
        * { box-sizing: border-box; }
        button, input { font: inherit; }
        .login-btn {
          display: inline-flex;
          min-height: var(--control-height, 2.875rem);
          align-items: center;
          justify-content: center;
          gap: .55rem;
          padding: .5rem .9rem;
          border: 1px solid color-mix(in srgb, var(--primary-teal, #14b8a6) 45%, transparent);
          border-radius: 999px;
          background: color-mix(in srgb, var(--primary-teal, #14b8a6) 12%, transparent);
          color: var(--text-primary, #f4f4f5);
          cursor: pointer;
          font-weight: 700;
          transition: background-color 150ms, border-color 150ms, transform 150ms;
        }
        .login-btn:hover:not([aria-disabled="true"]) {
          border-color: var(--primary-teal, #14b8a6);
          background: color-mix(in srgb, var(--primary-teal, #14b8a6) 20%, transparent);
          transform: translateY(-1px);
        }
        .login-btn[aria-disabled="true"] { cursor: default; }
        .avatar {
          display: grid;
          width: 1.8rem;
          height: 1.8rem;
          place-items: center;
          border-radius: 50%;
          background: var(--primary-teal, #14b8a6);
          color: #06201d;
        }
        .avatar svg { width: 1rem; height: 1rem; }
        .overlay {
          position: fixed;
          inset: 0;
          z-index: 9999;
          display: none;
          padding: 1rem;
          overflow-y: auto;
          background: rgb(5 8 12 / 78%);
          backdrop-filter: blur(10px);
          -webkit-backdrop-filter: blur(10px);
        }
        .overlay.show { display: grid; place-items: center; }
        .modal {
          width: min(100%, 430px);
          max-height: calc(100dvh - 2rem);
          overflow-y: auto;
          padding: 1.4rem;
          border: 1px solid var(--border-strong, #3f3f47);
          border-radius: 1.25rem;
          background: var(--background-light, #1b1b1f);
          color: var(--text-primary, #f4f4f5);
          box-shadow: 0 24px 70px rgb(0 0 0 / 36%);
        }
        .modal-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 1rem; }
        h2 { margin: 0; font-size: 1.35rem; letter-spacing: -.02em; }
        .intro { margin: .35rem 0 0; color: var(--text-secondary, #a1a1aa); font-size: .875rem; line-height: 1.45; }
        .close {
          display: grid;
          width: 2.5rem;
          height: 2.5rem;
          flex: 0 0 auto;
          place-items: center;
          border: 1px solid var(--border-accent, #2f2f37);
          border-radius: 50%;
          background: transparent;
          color: var(--text-secondary, #a1a1aa);
          cursor: pointer;
        }
        .close:hover { border-color: var(--border-strong, #3f3f47); color: var(--text-primary, #f4f4f5); }
        .close svg { width: 1.1rem; height: 1.1rem; }
        form { margin-top: 1.4rem; }
        .field { display: flex; flex-direction: column; gap: .45rem; margin-top: 1rem; }
        .field:first-child { margin-top: 0; }
        label { color: var(--text-secondary, #a1a1aa); font-size: .825rem; font-weight: 700; }
        .input-wrap { position: relative; }
        .input-icon {
          position: absolute;
          top: 50%;
          left: .9rem;
          width: 1.1rem;
          height: 1.1rem;
          color: var(--text-secondary, #a1a1aa);
          pointer-events: none;
          transform: translateY(-50%);
        }
        input {
          width: 100%;
          min-height: 3.15rem;
          padding: .7rem 3.8rem .7rem 2.75rem;
          border: 1px solid var(--border-accent, #2f2f37);
          border-radius: .8rem;
          outline: none;
          background: var(--background-dark, #131316);
          color: inherit;
          font-size: 1rem;
          transition: border-color 150ms, box-shadow 150ms;
        }
        input:focus { border-color: var(--primary-teal, #14b8a6); box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary-teal, #14b8a6) 18%, transparent); }
        .show-password {
          position: absolute;
          top: 50%;
          right: .55rem;
          padding: .35rem .5rem;
          border: 0;
          background: transparent;
          color: var(--primary-teal, #14b8a6);
          cursor: pointer;
          font-size: .78rem;
          font-weight: 700;
          transform: translateY(-50%);
        }
        .turnstile { min-height: 65px; margin-top: 1.15rem; }
        .primary {
          display: flex;
          width: 100%;
          min-height: 3.15rem;
          align-items: center;
          justify-content: center;
          margin-top: 1.15rem;
          border: 0;
          border-radius: .8rem;
          background: var(--primary-teal, #14b8a6);
          color: #06201d;
          cursor: pointer;
          font-weight: 800;
          transition: background-color 150ms, transform 150ms;
        }
        .primary:hover:not(:disabled) { background: #2dd4bf; transform: translateY(-1px); }
        .primary:disabled { cursor: wait; opacity: .62; }
        .security-note {
          display: flex;
          align-items: center;
          justify-content: center;
          gap: .4rem;
          margin: 1rem 0 0;
          color: var(--text-secondary, #a1a1aa);
          font-size: .72rem;
          text-align: center;
        }
        .security-note svg { width: .9rem; height: .9rem; color: var(--primary-teal, #14b8a6); }
        button:focus-visible, input:focus-visible { outline: 2px solid var(--primary-teal, #14b8a6); outline-offset: 2px; }
        @media (max-width: 767px) {
          :host { width: 100%; }
          .login-btn { width: 100%; justify-content: flex-start; border-radius: .8rem; padding-inline: .8rem; }
          .overlay {
            padding: max(1rem, env(safe-area-inset-top))
              max(1rem, env(safe-area-inset-right))
              max(1rem, env(safe-area-inset-bottom))
              max(1rem, env(safe-area-inset-left));
          }
          .overlay.show { display: grid; place-items: center; }
          .modal { width: 100%; max-height: 100%; border-radius: 1.25rem; padding: 1.35rem 1.1rem; }
        }
      </style>

      <button class="login-btn" part="button" type="button">
        <span class="avatar" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/></svg>
        </span>
        <span class="label">Hyr</span>
      </button>

      <div class="overlay" id="overlay" role="dialog" aria-modal="true" aria-hidden="true" aria-labelledby="login-title">
        <div class="modal" role="document">
          <div class="modal-head">
            <div>
              <h2 id="login-title">Hyr në Spyal</h2>
              <p class="intro">Llogaria krijohet automatikisht nëse pseudonimi është i ri.</p>
            </div>
            <button class="close" id="cancel" type="button" aria-label="Mbyll hyrjen">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>
            </button>
          </div>

          <form id="modal-login-form">
            <div class="field">
              <label for="username">Pseudonimi</label>
              <div class="input-wrap">
                <svg class="input-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="8" r="4"/><path d="M4 21a8 8 0 0 1 16 0"/></svg>
                <input id="username" type="text" autocomplete="username" placeholder="p.sh. Thanas" autocapitalize="none" autocorrect="off" spellcheck="false" required />
              </div>
            </div>
            <div class="field">
              <label for="password">Fjalëkalimi</label>
              <div class="input-wrap">
                <svg class="input-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="11" width="18" height="10" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
                <input id="password" type="password" minlength="6" autocomplete="current-password" placeholder="Të paktën 6 karaktere" required />
                <button class="show-password" id="show-password" type="button">Shfaq</button>
              </div>
            </div>
            <div class="turnstile" id="modal-turnstile"></div>
            <button class="primary" id="confirm" type="submit">Vazhdo</button>
          </form>
          <p class="security-note">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20 13c0 5-3.5 7.5-8 9-4.5-1.5-8-4-8-9V5l8-3 8 3v8Z"/><path d="m9 12 2 2 4-4"/></svg>
            Mbrojtur nga Cloudflare Turnstile
          </p>
        </div>
      </div>
    `;
  }

  connectedCallback() {
    this.buttonEl = this.shadow.querySelector('.login-btn')!;
    this.labelEl = this.shadow.querySelector('.label')!;
    this.overlayEl = this.shadow.getElementById('overlay')!;
    this.userInput = this.shadow.getElementById('username') as HTMLInputElement;
    this.passInput = this.shadow.getElementById('password') as HTMLInputElement;
    this.submitBtn = this.shadow.getElementById('confirm') as HTMLButtonElement;

    this.buttonEl.addEventListener('click', this.onButtonClick);
    this.shadow
      .getElementById('cancel')!
      .addEventListener('click', this.closeModal);
    this.shadow
      .getElementById('show-password')!
      .addEventListener('click', this.togglePassword);
    this.shadow
      .getElementById('modal-login-form')!
      .addEventListener('submit', this.onSubmit);
    this.overlayEl.addEventListener('click', this.onOverlayClick);
    this.shadow.addEventListener('keydown', this.onKeyDown);
    document.addEventListener('auth:expire', this.onAuthExpired);
    document.addEventListener('auth:authenticated', this.onAuthenticated);

    const target = this.shadow.getElementById('modal-turnstile')!;
    this.captcha = new TurnstileWidget(target);
    if (!this.captcha.configured()) {
      target.style.display = 'none';
      this.shadow.querySelector<HTMLElement>('.security-note')!.style.display =
        'none';
    }

    const storedUser = this.getAttribute('data-username');
    if (storedUser) this.setLoggedIn(storedUser);
  }

  disconnectedCallback() {
    this.buttonEl.removeEventListener('click', this.onButtonClick);
    this.shadow
      .getElementById('cancel')
      ?.removeEventListener('click', this.closeModal);
    this.shadow
      .getElementById('show-password')
      ?.removeEventListener('click', this.togglePassword);
    this.shadow
      .getElementById('modal-login-form')
      ?.removeEventListener('submit', this.onSubmit);
    this.overlayEl.removeEventListener('click', this.onOverlayClick);
    this.shadow.removeEventListener('keydown', this.onKeyDown);
    document.removeEventListener('auth:expire', this.onAuthExpired);
    document.removeEventListener('auth:authenticated', this.onAuthenticated);
    this.captcha?.destroy();
  }

  private onButtonClick = (event: MouseEvent) => {
    event.preventDefault();
    if (!this.loggedIn) this.openModal();
  };

  private openModal() {
    this.overlayEl.classList.add('show');
    this.overlayEl.setAttribute('aria-hidden', 'false');
    this.userInput.value = '';
    this.passInput.value = '';
    this.passInput.type = 'password';
    this.shadow.getElementById('show-password')!.textContent = 'Shfaq';
    document.body.style.overflow = 'hidden';
    this.userInput.focus();
    void this.captcha?.render().catch(() => {
      toast.show(Level.Error, Importance.Major, {
        message: 'Kontrolli i sigurisë nuk u ngarkua. Provo përsëri.',
      });
    });
  }

  private closeModal = () => {
    this.overlayEl.classList.remove('show');
    this.overlayEl.setAttribute('aria-hidden', 'true');
    document.body.style.overflow = '';
    this.buttonEl.focus();
  };

  private onOverlayClick = (event: Event) => {
    if (event.target === this.overlayEl) this.closeModal();
  };

  private setLoggedIn(name: string) {
    this.loggedIn = true;
    this.labelEl.textContent = name;
    this.buttonEl.setAttribute('aria-disabled', 'true');
    this.buttonEl.setAttribute('aria-label', `I identifikuar si ${name}`);
  }

  private onAuthExpired = () => {
    this.loggedIn = false;
    this.labelEl.textContent = 'Hyr';
    this.buttonEl.setAttribute('aria-disabled', 'false');
    this.buttonEl.removeAttribute('aria-label');
  };

  private onAuthenticated = (event: Event) => {
    const { username } = (event as CustomEvent<{ username: string }>).detail;
    this.setLoggedIn(username);
  };

  private onSubmit = async (event: Event) => {
    event.preventDefault();
    const username = this.userInput.value.trim();
    const password = this.passInput.value;

    if (!username || !password) {
      toast.show(Level.Error, Importance.Major, {
        message: 'Plotëso pseudonimin dhe fjalëkalimin.',
      });
      return;
    }

    const token = this.captcha?.token() ?? '';
    if (this.captcha?.configured() && !token) {
      toast.show(Level.Warning, Importance.Major, {
        message: 'Përfundo kontrollin e sigurisë para se të vazhdosh.',
      });
      return;
    }

    this.submitBtn.disabled = true;
    this.submitBtn.textContent = 'Duke hyrë…';

    try {
      const body = new URLSearchParams({ username, password });
      if (token) body.set('cf-turnstile-response', token);

      const res = await fetch('/login', { method: 'POST', body });
      if (!res.ok) {
        throw new Error(
          await responseError(res, 'Nuk mundëm të të identifikonim.')
        );
      }

      document.dispatchEvent(
        new CustomEvent('auth:authenticated', {
          detail: { username },
          bubbles: true,
          composed: true,
        })
      );
      this.closeModal();
    } catch (error) {
      this.captcha?.reset();
      toast.show(Level.Error, Importance.Major, {
        message:
          error instanceof Error
            ? error.message
            : 'Gabim rrjeti — provo përsëri.',
      });
    } finally {
      this.submitBtn.disabled = false;
      this.submitBtn.textContent = 'Vazhdo';
    }
  };

  private togglePassword = () => {
    const visible = this.passInput.type === 'text';
    this.passInput.type = visible ? 'password' : 'text';
    this.shadow.getElementById('show-password')!.textContent = visible
      ? 'Shfaq'
      : 'Fshih';
  };

  private onKeyDown = (event: Event) => {
    if ((event as KeyboardEvent).key === 'Escape') this.closeModal();
  };
}

customElements.define('login-button', LoginButton);
