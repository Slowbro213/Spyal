import { fetchPage, loadPage } from '@alspy/spa';
import { serveErrorPage, Severity } from '@alspy/spa/error';

export class SmartLink extends HTMLElement {
  fetched = false;
  private anchor: HTMLAnchorElement;

  constructor() {
    super();
    this.attachShadow({ mode: 'open' }).innerHTML = `
      <style>
        :host {
          color: var(--link-color, #0077cc);
          cursor: pointer;
          display: inline;
        }
        a {
          align-items: inherit;
          color: inherit;
          display: inherit;
          gap: inherit;
          height: 100%;
          justify-content: inherit;
          text-decoration: none;
          width: 100%;
        }
        a:focus-visible {
          border-radius: inherit;
          outline: 2px solid var(--primary-teal, #14b8a6);
          outline-offset: 2px;
        }
      </style>
      <a><slot></slot></a>
    `;
    this.anchor = this.shadowRoot!.querySelector('a')!;
    const prefetchOption = this.getAttribute('prefetch')?.toLowerCase();

    const fetchOnLoad = prefetchOption === 'load';

    const location = this.getAttribute('href');
    if (fetchOnLoad && location) {
      void fetchPage(location).then(() => {
        this.fetched = true;
      });
    }
  }

  connectedCallback() {
    this.anchor.href = this.getAttribute('href') ?? '';
    this.addEventListener('click', this.handleClick);
  }

  disconnectedCallback() {
    this.removeEventListener('click', this.handleClick);
  }

  handleClick = async (e: MouseEvent) => {
    e.preventDefault();
    const location = this.getAttribute('href');
    if (!location) return;

    const url = new URL(location, window.location.href);
    if (
      url.pathname === window.location.pathname &&
      url.search === window.location.search
    ) {
      history.pushState(null, '', `${url.pathname}${url.search}${url.hash}`);
      const id = decodeURIComponent(url.hash.slice(1));
      if (id)
        document.getElementById(id)?.scrollIntoView({ behavior: 'smooth' });
      else window.scrollTo({ top: 0, behavior: 'smooth' });
      return;
    }

    try {
      if (!this.fetched) {
        const loc = await fetchPage(location);
        await loadPage(loc);
      } else {
        await loadPage(location);
      }
    } catch {
      serveErrorPage(
        Severity.normal,
        'Akses i Pa Autorizuar',
        'Ti nuk ke akses ne kete faqe!'
      );
    }
  };
}

customElements.define('smart-link', SmartLink);
