import { fetchPage, loadPage } from '@alspy/spa'; // Adjust path if necessary

export class SmartSearch extends HTMLElement {
  private input!: HTMLInputElement;
  private form!: HTMLFormElement;

  constructor() {
    super();

    // Controls mirror the .input / .btn-primary tokens from the global sheet;
    // custom properties cross the shadow boundary, so the two stay in step.
    this.attachShadow({ mode: 'open' }).innerHTML = `
        <style>
          :host {
            display: block;
          }
          form {
            display: flex;
            flex-direction: column;
            gap: 0.5rem;
          }
          @media (min-width: 480px) {
            form {
              flex-direction: row;
            }
          }
          input {
            flex: 1 1 auto;
            min-width: 0;
            min-height: var(--control-height, 2.875rem);
            padding: 0.625rem 0.875rem;
            font: inherit;
            font-size: 1rem;
            color: var(--text-primary, #f4f4f5);
            background: var(--background-light, #1b1b1f);
            border: 1px solid var(--border-accent, #2f2f37);
            border-radius: var(--radius, 0.625rem);
            appearance: none;
          }
          input::placeholder {
            color: var(--text-secondary, #a1a1aa);
          }
          input:focus {
            outline: none;
            border-color: var(--primary-teal, #14b8a6);
          }
          button {
            flex: 0 0 auto;
            min-height: var(--control-height, 2.875rem);
            padding: 0.625rem 1.25rem;
            font: inherit;
            font-size: 1rem;
            font-weight: 600;
            color: #06201d;
            background: var(--primary-teal, #14b8a6);
            border: none;
            border-radius: var(--radius, 0.625rem);
            cursor: pointer;
            transition: background-color 150ms;
          }
          button:hover {
            background: #2dd4bf;
          }
          button:focus-visible,
          input:focus-visible {
            outline: 2px solid var(--primary-teal, #14b8a6);
            outline-offset: 2px;
          }
        </style>
        <form>
          <input type="search" name="search" enterkeyhint="search" autocomplete="off"
            placeholder="${this.getAttribute('placeholder') || 'Kërko...'}"
            value="${this.getAttribute('value') || ''}">
          <button type="submit">Kërko</button>
        </form>
      `;

    const form = this.shadowRoot?.querySelector('form');
    const input = this.shadowRoot?.querySelector('input');
    if (!form || !input) return;

    this.form = form;
    this.input = input;

    this.form.addEventListener('submit', this.handleSubmit.bind(this));
  }

  private handleSubmit(e: Event) {
    e.preventDefault();
    this.performSearch();
  }

  private async performSearch() {
    const query = this.input.value.trim();
    const url = new URL(window.location.href);

    if (query) {
      url.searchParams.set('q', query);
    } else {
      url.searchParams.delete('q');
    }

    try {
      await fetchPage(url.pathname + url.search);
      loadPage(url.pathname + url.search);
    } catch (err) {
      console.error('Search navigation failed:', err);
    }
  }
}

customElements.define('smart-search', SmartSearch);
