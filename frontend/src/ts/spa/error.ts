import { initToast } from '@alspy/services';
import { Importance, Level } from '@alspy/services/toast';
import { Toast } from '@alspy/components/toast';
import { Config } from '@alspy/config';
import { Staging } from '@alspy/config/types';

export enum Severity {
  trivial,
  small,
  normal,
  huge,
  catastrofic,
}

/**
 * The error page is served standalone, outside the layout that carries the
 * icon sprite, so each mark is inlined rather than referenced.
 */
const ICON_INFO =
  '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>';
const ICON_ALERT =
  '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>';
const ICON_OCTAGON =
  '<path d="M7.86 2h8.28L22 7.86v8.28L16.14 22H7.86L2 16.14V7.86Z"/><path d="M12 8v4"/><path d="M12 16h.01"/>';

const severityToIcon: Record<Severity, string> = {
  [Severity.trivial]: ICON_INFO,
  [Severity.small]: ICON_INFO,
  [Severity.normal]: ICON_ALERT,
  [Severity.huge]: ICON_ALERT,
  [Severity.catastrofic]: ICON_OCTAGON,
};

const svg = (paths: string, color: string) =>
  `<svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="${color}" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths}</svg>`;

const severityToColor: Record<Severity, string> = {
  [Severity.trivial]: '#22c55e',
  [Severity.small]: '#38bdf8',
  [Severity.normal]: '#facc15',
  [Severity.huge]: '#ef4444',
  [Severity.catastrofic]: '#a855f7',
};

const toast: Toast = initToast();

export const serveErrorPage = async (
  severity: Severity = Severity.normal,
  customTitle = 'Gabim i Madh!',
  customMessage = 'Ndodhi një gabim i papritur. Ju lutemi rifilloni lojën.'
) => {
  if (Config.STAGE === Staging.Production && severity < Severity.normal) return;

  if (severity <= Severity.small) {
    toast.show(Level.Error, Importance.Minor, {
      title: 'Small Error Occurred',
      message: 'A small error has occurred, check logs',
    });
  }

  try {
    const res = await fetch('/public/html/error.html');
    let errorHtml = await res.text();

    errorHtml = errorHtml
      .replace(/{{\s*title[^}]*}}/g, customTitle)
      .replace(/{{\s*message[^}]*}}/g, customMessage)
      .replace(
        /{{\s*icon[^}]*}}/g,
        svg(severityToIcon[severity], severityToColor[severity])
      )
      .replace(/{{\s*color[^}]*}}/g, severityToColor[severity]);

    document.body.innerHTML = errorHtml;
  } catch (error) {
    console.error(error);
    document.body.innerHTML = `
      <div style="text-align:center;padding:2rem">
        <h1>${customTitle}</h1>
        <p>${customMessage}</p>
      </div>
    `;
  }
};
