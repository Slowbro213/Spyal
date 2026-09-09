import { remotePage } from './remote';
import { roomPage } from './room';
import { localPage } from './local';
import { loginPage } from './login';
import type { Page } from './types';

export const isCacheValid = (page: Page | undefined) => {
  if (!page) return true;
  const now = Date.now();
  const cacheExpired =
    typeof page.lastVisited === 'number' &&
    now > page.lastVisited + page.pageCache();

  return cacheExpired;
};

// A Map, not a plain object: lookups here are keyed by the current pathname,
// which is attacker-controlled. Indexing an object with it means a visit to
// "/__proto__" resolves to Object.prototype, and the caller then writes
// `lastVisited` straight onto it. A Map has no such inherited keys.
const pages = new Map<string, Page>([
  ['/create/remote', remotePage],
  ['/create/local', localPage],
  ['/room/*', roomPage],
  ['/login?*', loginPage],
]);

export const GetPage = (location: string): Page | undefined => {
  const exact = pages.get(location);
  if (exact) return exact;

  for (const [path, page] of pages) {
    if (path.includes('*')) {
      const pattern = path.replace(/\*/g, '.*');
      const regex = new RegExp(`^${pattern}$`);
      if (regex.test(location)) return page;
    }
  }

  return undefined;
};

export const onPageChange = async () => {
  const location: string = window.location.pathname;
  const page = GetPage(location);
  if (!page) return;
  page.pageInit();
};

export const beforePageChange = async () => {
  const location: string = window.location.pathname;
  const page = GetPage(location);
  if (!page) return;
  page.pageDestroy();
};
