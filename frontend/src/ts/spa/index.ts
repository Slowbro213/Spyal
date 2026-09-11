import { pageCache } from './pageCache';
import { prefetchRoutes } from './config';
import { fetchPage } from './fetchPage';
import { loadPage } from './loadPage';

export { loadPage, fetchPage };
export { navigateToPage } from './navigateToPage';
export { log } from './logger';

window.addEventListener('popstate', async () => {
  const href = `${location.pathname}${location.search}${location.hash}`;
  const fetchedLocation = await fetchPage(href);
  await loadPage(fetchedLocation, { history: 'none' });
});

async function prefetchPages() {
  for (const route of prefetchRoutes) {
    try {
      if (pageCache.has(route)) continue;
      const res = await fetch(route, {
        headers: { 'X-Smart-Link': 'true' },
      });
      if (!res.ok) throw new Error(`Failed to prefetch ${route}`);
      const html = await res.text();
      pageCache.set(route, html);
    } catch (err) {
      console.warn('Prefetch error for', route, err);
    }
  }
}

document.addEventListener('DOMContentLoaded', () => {
  const path = `${location.pathname}${location.search}`;
  const target = document.querySelector('#content');
  if (target && !pageCache.has(path)) {
    pageCache.set(path, target.innerHTML);
  }
  prefetchPages();
});
