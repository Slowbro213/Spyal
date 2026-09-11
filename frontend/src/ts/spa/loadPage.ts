import { pageCache } from './pageCache';
import { target } from './config';
import { serveErrorPage, Severity } from './error';
import { beforePageChange, onPageChange } from '@alspy/pages';
import { log } from './logger';

type LoadOptions = { history?: 'push' | 'none' };

let activePageHref = `${window.location.pathname}${window.location.search}`;

export const loadPage = async (href: string, options: LoadOptions = {}) => {
  try {
    const url = new URL(href, window.location.href);
    const pageHref = `${url.pathname}${url.search}`;

    // A browser back/forward between anchors on the same document needs only
    // a scroll; replacing the page would unnecessarily destroy live state.
    if (options.history === 'none' && pageHref === activePageHref) {
      scrollAfterNavigation(url.hash);
      return;
    }

    const html = pageCache.get(pageHref);
    if (target === null || !html) {
      log({
        level: 'error',
        msg: `Failed to Load ${pageHref}, Error: no target`,
      });
      await serveErrorPage(Severity.small);
      return;
    }
    await beforePageChange(activePageHref);
    target.innerHTML = html;
    applyPageMeta(target);
    if (options.history !== 'none') {
      history.pushState(null, '', `${pageHref}${url.hash}`);
    }
    activePageHref = pageHref;
    await onPageChange(pageHref);
    scrollAfterNavigation(url.hash);
  } catch (err) {
    log({
      level: 'error',
      msg: `Failed to Load ${href}, Error: ${err}`,
    });
    serveErrorPage(Severity.catastrofic);
  }
};

function scrollAfterNavigation(hash: string) {
  window.requestAnimationFrame(() => {
    if (hash) {
      const id = decodeURIComponent(hash.slice(1));
      document.getElementById(id)?.scrollIntoView({ behavior: 'smooth' });
      return;
    }
    window.scrollTo({ top: 0, behavior: 'smooth' });
  });
}

/**
 * Fragments carry their own head data in a hidden #page-meta node, since the
 * SPA swaps only <main> and the document title and description would otherwise
 * stay frozen on whatever the first server render put there. Crawlers see the
 * full server-rendered page, but people sharing a link and reading tab titles
 * see this.
 */
function applyPageMeta(root: HTMLElement) {
  const meta = root.querySelector<HTMLElement>('#page-meta');
  if (!meta) return;

  const read = (key: string) =>
    meta.querySelector(`[data-key="${key}"]`)?.textContent?.trim() || '';

  const title = read('title');
  const description = read('description');
  const canonical = read('canonical');

  if (title) document.title = title;
  if (description) setMeta('meta[name="description"]', description);
  if (description) setMeta('meta[property="og:description"]', description);
  if (title) setMeta('meta[property="og:title"]', title);

  if (canonical) {
    setLink('link[rel="canonical"]', canonical);
    setMeta('meta[property="og:url"]', canonical);
  }

  meta.remove();
}

function setMeta(selector: string, value: string) {
  document.head.querySelector(selector)?.setAttribute('content', value);
}

function setLink(selector: string, value: string) {
  document.head.querySelector(selector)?.setAttribute('href', value);
}
