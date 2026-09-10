/**
 * Icon names available in the sprite the layout inlines. Keeping this a union
 * means a typo is a compile error rather than an empty box on the page.
 */
export type IconName =
  | 'spy'
  | 'users'
  | 'clock'
  | 'timer'
  | 'search'
  | 'eye'
  | 'masks'
  | 'gamepad'
  | 'handshake'
  | 'globe'
  | 'phone'
  | 'broadcast'
  | 'dice'
  | 'play'
  | 'dossier'
  | 'link'
  | 'refresh'
  | 'vote'
  | 'trophy'
  | 'arrow-left'
  | 'arrow-right'
  | 'menu'
  | 'alert'
  | 'dot';

const SVG_NS = 'http://www.w3.org/2000/svg';
const XLINK_NS = 'http://www.w3.org/1999/xlink';

/**
 * Build an <svg><use> reference to the sprite. Decorative by default: every
 * call site here pairs the icon with text that already says the same thing.
 */
export function icon(name: IconName, extraClass = ''): SVGSVGElement {
  const svg = document.createElementNS(SVG_NS, 'svg');
  svg.setAttribute('class', extraClass ? `icon ${extraClass}` : 'icon');
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('focusable', 'false');

  const use = document.createElementNS(SVG_NS, 'use');
  use.setAttribute('href', `#i-${name}`);
  // Safari below 14 only honours the xlink form.
  use.setAttributeNS(XLINK_NS, 'xlink:href', `#i-${name}`);

  svg.append(use);
  return svg;
}
