export type Role = {
  word: string;
  isSpy: boolean;
};

/**
 * The tap-to-open dossier card. Kept deliberately dumb: it renders a role and
 * flips, and the caller decides when a role exists at all.
 */
export class RevealCard {
  private root: HTMLElement;
  private wordEl: HTMLElement;
  private stampEl: HTMLElement;
  private noteEl: HTMLElement | null;

  constructor(root: HTMLElement) {
    this.root = root;
    this.wordEl = root.querySelector('#reveal-word') as HTMLElement;
    this.stampEl = root.querySelector('#spy-stamp') as HTMLElement;
    this.noteEl = root.querySelector('#reveal-note');

    const front = root.querySelector('.reveal-front');
    front?.addEventListener('click', () => this.open());
    front?.addEventListener('keydown', (e) => {
      const key = (e as KeyboardEvent).key;
      if (key === 'Enter' || key === ' ') {
        e.preventDefault();
        this.open();
      }
    });
  }

  setRole(role: Role) {
    this.wordEl.textContent = role.word;
    this.root.classList.toggle('is-spy', role.isSpy);
    this.stampEl.hidden = !role.isSpy;

    if (this.noteEl) {
      this.noteEl.textContent = role.isSpy
        ? 'Të tjerët kanë një fjalë të ngjashme. Mos u zbulo.'
        : 'Dikush në dhomë ka një fjalë të ngjashme me këtë.';
    }
  }

  open() {
    this.root.classList.add('is-open');
  }

  /** Flip the card back over without touching the role it is holding. */
  close() {
    this.root.classList.remove('is-open');
  }

  /** Forget the role entirely. Only safe once the round it belonged to is over. */
  clear() {
    this.root.classList.remove('is-spy');
    this.stampEl.hidden = true;
    this.wordEl.textContent = '—';
    if (this.noteEl) this.noteEl.textContent = '';
  }
}
