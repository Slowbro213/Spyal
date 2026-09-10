import { pageCache } from './pageCache';
import { target } from './config';
import { serveErrorPage, Severity } from './error';
import { beforePageChange, onPageChange } from '@alspy/pages';
import { log } from '@alspy/spa';

export const loadPage = async (href: string) => {
  try {
    const html = pageCache.get(href);
    if (target === null || !html) {
      log({
        level: 'error',
        msg: `Failed to Load ${href}, Error: no target`,
      });
      await serveErrorPage(Severity.small);
      return;
    }
    beforePageChange();
    target.innerHTML = html;
    applyPageMeta(target);
    history.pushState(null, '', href);
    onPageChange();
  } catch (err) {
    log({
      level: 'error',
      msg: `Failed to Load ${href}, Error: ${err}`,
    });
    serveErrorPage(Severity.catastrofic);
  }
};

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
