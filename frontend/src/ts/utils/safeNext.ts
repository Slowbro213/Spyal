/**
 * Reduce an untrusted redirect target to a path inside this app.
 *
 * A leading-slash test is not enough on its own: browsers read `//evil.com` and
 * `/\evil.com` as scheme-relative URLs and will leave the origin. The server
 * applies the same rule; this is the matching guard on the client.
 */
export function safeNext(raw: string | null | undefined): string {
  if (!raw) return '/';
  if (raw.includes('\\')) return '/';

  try {
    // Resolving against the current origin makes any absolute or
    // scheme-relative target land on a different origin, which is easy to spot.
    const url = new URL(raw, window.location.origin);
    if (url.origin !== window.location.origin) return '/';
    if (!url.pathname.startsWith('/') || url.pathname.startsWith('//'))
      return '/';
    return url.pathname + url.search;
  } catch {
    return '/';
  }
}
