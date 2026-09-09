const URGENT_SECONDS = 30;
const TICK_MS = 250;

/**
 * Drives a `.timer` element from a deadline. The server owns the clock, so this
 * only ever renders a remaining-time figure it was handed; it never decides
 * when a phase is over.
 */
export class Countdown {
  private root: HTMLElement;
  private value: HTMLElement;
  private handle: number | null = null;
  private onDone?: () => void;

  constructor(root: HTMLElement, value: HTMLElement) {
    this.root = root;
    this.value = value;
  }

  start(endsAtMs: number, totalSeconds: number, onDone?: () => void) {
    this.stop();
    this.onDone = onDone;

    const total = Math.max(totalSeconds, 1);

    const tick = () => {
      const remaining = Math.max(0, endsAtMs - Date.now()) / 1000;
      this.render(remaining, total);

      if (remaining <= 0) {
        this.stop();
        this.onDone?.();
      }
    };

    tick();
    this.handle = window.setInterval(tick, TICK_MS);
  }

  stop() {
    if (this.handle !== null) {
      window.clearInterval(this.handle);
      this.handle = null;
    }
  }

  private render(remaining: number, total: number) {
    this.root.style.setProperty('--progress', String(remaining / total));
    this.root.classList.toggle('is-urgent', remaining <= URGENT_SECONDS);
    this.value.textContent = formatClock(remaining);
  }
}

export function formatClock(seconds: number): string {
  const whole = Math.max(0, Math.ceil(seconds));
  const mins = Math.floor(whole / 60);
  const secs = whole % 60;
  return `${mins}:${String(secs).padStart(2, '0')}`;
}
