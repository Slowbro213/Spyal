import { pageCache } from './pageCache';
import { log } from './logger';
import { GetPage, isCacheValid } from '@alspy/pages';

export const fetchPage = async (href: string): Promise<string> => {
  const requestedURL = new URL(href, window.location.href);
  const requestHref = `${requestedURL.pathname}${requestedURL.search}`;
  const page = GetPage(requestHref);
  const cacheValid = isCacheValid(page);
  if (pageCache.has(requestHref) && cacheValid) {
    return `${requestHref}${requestedURL.hash}`;
  }
  try {
    const res = await fetch(requestHref, {
      headers: {
        'X-Smart-Link': 'true',
      },
    });
    if (!res.ok) throw new Error(`Failed to fetch ${href}`);
    let location: string;
    if (res.redirected) {
      const redirected = new URL(res.url);
      location = `${redirected.pathname}${redirected.search}`;
    } else {
      location = requestHref;
    }
    const html = await res.text();

    pageCache.set(location, html);
    if (page) page.lastVisited = Date.now();
    return `${location}${res.redirected ? '' : requestedURL.hash}`;
  } catch (err) {
    log({
      level: 'error',
      msg: `Failed to fetch page: ${requestHref}, Error: ${err}`,
    });
    return `${requestHref}${requestedURL.hash}`;
  }
};
