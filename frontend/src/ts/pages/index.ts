import { remotePage } from './remote';
import { roomPage } from './room';
import { localPage } from './local';
import { loginPage } from './login';
import type { Page } from './types';

export const isCacheValid = (page: Page | undefined) => {
  if (!page) return true;
  const maxAge = page.pageCache();
  return (
    maxAge >= 0 &&
    typeof page.lastVisited === 'number' &&
    Date.now() <= page.lastVisited + maxAge
  );
};

// A Map, not a plain object: lookups here are keyed by the current pathname,
// which is attacker-controlled. Indexing an object with it means a visit to
// "/__proto__" resolves to Object.prototype, and the caller then writes
// `lastVisited` straight onto it. A Map has no such inherited keys.
const pages = new Map<string, Page>([
  ['/create/remote', remotePage],
  ['/create/local', localPage],
  ['/room/*', roomPage],
  ['/login', loginPage],
  ['/login?*', loginPage],
]);

export const GetPage = (location: string): Page | undefined => {
  const exact = pages.get(location);
  if (exact) return exact;

  for (const [path, page] of pages) {
    if (path.endsWith('*') && location.startsWith(path.slice(0, -1))) {
      return page;
    }
  }

  return undefined;
};

const currentLocation = () =>
  `${window.location.pathname}${window.location.search}`;

export const onPageChange = async (location = currentLocation()) => {
  const page = GetPage(location);
  if (!page) return;
  page.pageInit();
};

export const beforePageChange = async (location = currentLocation()) => {
  const page = GetPage(location);
  if (!page) return;
  page.pageDestroy();
};
