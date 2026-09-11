import { client } from '@alspy/api';
import { Countdown, RevealCard } from '@alspy/game';
import type { WordPair } from '@alspy/game';
import { Importance, initToast, Level } from '@alspy/services/toast';
import { log } from '@alspy/spa';
import { icon } from '@alspy/utils/icon';

const MIN_PLAYERS = 3;
const PAIR_BATCH = 12;
const POINTS_SPY_ESCAPED = 2;
const POINTS_SPY_CAUGHT = 1;

type LocalPlayer = {
  name: string;
  score: number;
  isSpy: boolean;
};

type Phase = 'setup' | 'pass' | 'round' | 'vote' | 'results';

/**
 * Pass-and-play runs entirely in this tab. The only thing it asks the server
 * for is a batch of word pairs, so the device never holds the word library and
 * a curious player cannot read ahead past the pairs already drawn.
 */
class LocalGame {
  private players: LocalPlayer[] = [];
  private pairs: WordPair[] = [];
  private pair: WordPair | null = null;
  private turn = 0;
  private reveal: RevealCard;
  private timer: Countdown;
  private teardown: Array<() => void> = [];

  constructor() {
    this.reveal = new RevealCard(el('#local-reveal'));
    this.timer = new Countdown(el('#local-timer'), el('#local-timer-value'));

    this.wire();
    this.renderPlayers();
    void this.refillPairs();
  }

  private wire() {
    this.on('#local-add', 'click', () => this.addPlayer());
    this.on('#local-name', 'keydown', (e) => {
      if ((e as KeyboardEvent).key === 'Enter') {
        e.preventDefault();
        this.addPlayer();
      }
    });

    this.on('#local-start', 'click', () => void this.startRound());
    this.on('#local-previous-player', 'click', () => this.previousPlayer());
    this.on('#local-next-player', 'click', () => this.nextPlayer());
    this.on('#local-to-vote', 'click', () => this.openVote());
    this.on('#local-again', 'click', () => void this.startRound());
  }

  // --- setup ----------------------------------------------------------

  private addPlayer() {
    const input = el<HTMLInputElement>('#local-name');
    const name = input.value.trim();
    if (!name) return;

    if (this.players.some((p) => p.name.toLowerCase() === name.toLowerCase())) {
      toast().show(Level.Warning, Importance.Minor, {
        message: 'Ky emër është përdorur tashmë.',
      });
      return;
    }

    this.players.push({ name, score: 0, isSpy: false });
    input.value = '';
    input.focus();
    this.renderPlayers();
  }

  private removePlayer(index: number) {
    this.players.splice(index, 1);
    this.renderPlayers();
  }

  private renderPlayers() {
    const list = el('#local-players');

    list.replaceChildren(
      ...this.players.map((p, i) => {
        const row = document.createElement('div');
        row.className = 'player-row';

        const name = document.createElement('span');
        name.className = 'player-name';
        name.textContent = p.name;

        const remove = document.createElement('button');
        remove.type = 'button';
        remove.className = 'btn-danger shrink-0 !min-h-9 !px-3 !py-1 text-sm';
        remove.textContent = 'Hiq';
        remove.setAttribute('aria-label', `Hiq ${p.name}`);
        remove.addEventListener('click', () => this.removePlayer(i));

        row.append(name, remove);
        return row;
      })
    );

    const enough = this.players.length >= MIN_PLAYERS;
    el<HTMLButtonElement>('#local-start').disabled = !enough;
    el('#local-hint').textContent = enough
      ? `${this.players.length} lojtarë — gati për të filluar.`
      : `Duhen të paktën ${MIN_PLAYERS} lojtarë (${this.players.length} deri tani).`;
  }

  // --- round ----------------------------------------------------------

  private async refillPairs() {
    try {
      const res = await client.get<{ pairs: WordPair[] }>('/api/words', {
        params: { n: PAIR_BATCH },
      });
      this.pairs = res.pairs ?? [];
    } catch (err) {
      log({ level: 'error', msg: `Failed to fetch word pairs: ${err}` });
      toast().show(Level.Error, Importance.Major, {
        message: 'Nuk u morën dot fjalët. Kontrollo lidhjen.',
      });
    }
  }

  private async startRound() {
    if (this.players.length < MIN_PLAYERS) return;

    if (this.pairs.length === 0) {
      await this.refillPairs();
    }
    const pair = this.pairs.pop();
    if (!pair) return;
    this.pair = pair;

    const spies = Number(el<HTMLSelectElement>('#local-spies').value);
    this.assignSpies(spies);

    this.turn = 0;
    this.showTurn();
    this.show('pass');

    // Draw the next batch in the background so the following round is instant.
    if (this.pairs.length === 0) void this.refillPairs();
  }

  /** Never more than players-2 spies, so there is always a pair to compare. */
  private assignSpies(want: number) {
    const cap = Math.max(1, this.players.length - 2);
    const count = Math.min(Math.max(1, want), cap);

    for (const p of this.players) p.isSpy = false;

    const order = this.players.map((_, i) => i);
    for (let i = order.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [order[i], order[j]] = [order[j], order[i]];
    }
    for (const index of order.slice(0, count)) {
      this.players[index].isSpy = true;
    }
  }

  private showTurn() {
    const player = this.players[this.turn];
    el('#local-turn').textContent = player.name;
    this.reveal.close();
    this.reveal.setRole({
      word: player.isSpy ? this.pair!.spyWord : this.pair!.word,
      isSpy: player.isSpy,
    });

    const btn = el<HTMLButtonElement>('#local-next-player');
    btn.textContent =
      this.turn === this.players.length - 1
        ? 'E pashë — nis diskutimin'
        : 'E pashë — kaloje më tej';

    el<HTMLButtonElement>('#local-previous-player').disabled = this.turn === 0;
  }

  private previousPlayer() {
    if (this.turn === 0) return;
    this.turn -= 1;
    this.showTurn();
  }

  private nextPlayer() {
    this.turn += 1;

    if (this.turn >= this.players.length) {
      this.reveal.close();
      this.startDiscussion();
      return;
    }

    this.showTurn();
  }

  private startDiscussion() {
    const seconds = Number(el<HTMLSelectElement>('#local-duration').value);
    this.show('round');
    this.timer.start(Date.now() + seconds * 1000, seconds, () =>
      this.openVote()
    );
  }

  // --- voting and results ---------------------------------------------

  private openVote() {
    this.timer.stop();

    const list = el('#local-vote-list');
    list.replaceChildren(
      ...this.players.map((p, i) => {
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.className = 'vote-option';

        const name = document.createElement('span');
        name.textContent = p.name;

        btn.append(name, icon('vote'));
        btn.addEventListener('click', () => this.finish(i));
        return btn;
      })
    );

    this.show('vote');
  }

  private finish(accusedIndex: number) {
    const accused = this.players[accusedIndex];
    const caught = accused.isSpy;
    const spyNames = this.players.filter((p) => p.isSpy).map((p) => p.name);

    if (caught) {
      for (const p of this.players) {
        if (!p.isSpy) p.score += POINTS_SPY_CAUGHT;
      }
    } else {
      for (const p of this.players) {
        if (p.isSpy) p.score += POINTS_SPY_ESCAPED;
      }
    }

    el('#local-result-word').textContent = this.pair?.word ?? '—';
    el('#local-result-spy-word').textContent = this.pair?.spyWord ?? '—';

    const headline = el('#local-result-headline');
    headline.replaceChildren(
      icon(caught ? 'trophy' : 'spy'),
      document.createTextNode(caught ? 'Spiuni u kap!' : 'Spiuni shpëtoi!')
    );
    headline.style.color = caught
      ? 'var(--primary-teal)'
      : 'var(--secondary-coral)';

    el('#local-result-detail').textContent =
      spyNames.length === 1
        ? `Spiuni ishte ${spyNames[0]}. Ju akuzuat ${accused.name}.`
        : `Spiunët ishin ${spyNames.join(', ')}. Ju akuzuat ${accused.name}.`;

    this.renderScoreboard();
    this.show('results');
  }

  private renderScoreboard() {
    const board = el('#local-scoreboard');
    const ranked = [...this.players].sort((a, b) => b.score - a.score);

    board.replaceChildren(
      ...ranked.map((p) => {
        const row = document.createElement('div');
        row.className = p.isSpy ? 'player-row is-spy' : 'player-row';

        const name = document.createElement('span');
        name.className = 'player-name';
        if (p.isSpy) name.append(icon('spy'));
        name.append(p.name);

        const score = document.createElement('span');
        score.className = 'score-pill';
        score.textContent = String(p.score);

        row.append(name, score);
        return row;
      })
    );
  }

  // --- plumbing -------------------------------------------------------

  private show(phase: Phase) {
    for (const name of [
      'setup',
      'pass',
      'round',
      'vote',
      'results',
    ] as Phase[]) {
      const panel = document.getElementById(`local-${name}`);
      if (panel) panel.hidden = name !== phase;
    }
  }

  private on(selector: string, type: string, handler: (e: Event) => void) {
    const node = document.querySelector(selector);
    if (!node) return;
    node.addEventListener(type, handler);
    this.teardown.push(() => node.removeEventListener(type, handler));
  }

  destroy() {
    this.timer.stop();
    for (const fn of this.teardown) fn();
    this.teardown = [];
  }
}

function el<T extends HTMLElement>(selector: string): T {
  return document.querySelector(selector) as T;
}

function toast() {
  return initToast();
}

let local: LocalGame | null = null;

export const pageLocalInit = () => {
  if (!document.getElementById('local-game')) return;
  local = new LocalGame();
};

export const pageLocalDestroy = () => {
  local?.destroy();
  local = null;
};

// The setup form holds live state, so this page must never come back from cache.
export const pageLocalCache = (): number => -1;
