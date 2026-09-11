type WidgetId = string;

type TurnstileAPI = {
  render: (
    container: HTMLElement,
    options: {
      sitekey: string;
      action: string;
      theme: 'auto';
      size: 'flexible';
      language: string;
    }
  ) => WidgetId;
  getResponse: (widgetId: WidgetId) => string;
  reset: (widgetId: WidgetId) => void;
  remove: (widgetId: WidgetId) => void;
};

declare global {
  interface Window {
    turnstile?: TurnstileAPI;
  }
}

const siteKey = () =>
  document
    .querySelector<HTMLMetaElement>('meta[name="turnstile-site-key"]')
    ?.content.trim() ?? '';

async function ready(): Promise<TurnstileAPI> {
  if (window.turnstile) return window.turnstile;

  return new Promise((resolve, reject) => {
    let settled = false;
    const timeout = window.setTimeout(() => {
      settled = true;
      reject(new Error('Turnstile did not load'));
    }, 10_000);

    const check = () => {
      if (settled) return;
      if (window.turnstile) {
        settled = true;
        window.clearTimeout(timeout);
        resolve(window.turnstile);
        return;
      }
      window.setTimeout(check, 50);
    };
    check();
  });
}

export class TurnstileWidget {
  private widgetId: WidgetId | null = null;

  constructor(private readonly container: HTMLElement) {}

  async render() {
    if (this.widgetId !== null || !siteKey()) return;

    const turnstile = await ready();
    if (this.widgetId !== null || !this.container.isConnected) return;

    this.widgetId = turnstile.render(this.container, {
      sitekey: siteKey(),
      action: 'login',
      theme: 'auto',
      size: 'flexible',
      language: 'sq',
    });
  }

  configured() {
    return siteKey() !== '';
  }

  token() {
    if (this.widgetId === null || !window.turnstile) return '';
    return window.turnstile.getResponse(this.widgetId);
  }

  reset() {
    if (this.widgetId !== null && window.turnstile) {
      window.turnstile.reset(this.widgetId);
    }
  }

  destroy() {
    if (this.widgetId !== null && window.turnstile) {
      window.turnstile.remove(this.widgetId);
    }
    this.widgetId = null;
  }
}

export async function responseError(res: Response, fallback: string) {
  const body = (await res.json().catch(() => null)) as {
    error?: string;
  } | null;
  return body?.error || fallback;
}
