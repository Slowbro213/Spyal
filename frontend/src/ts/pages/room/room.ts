import { client } from '@alspy/api';
import { poker } from '@alspy/poke';
import type { Channel } from '@alspy/poke';
import { EventName } from '@alspy/poke/types';
import { Countdown, RevealCard } from '@alspy/game';
import type {
  Player,
  RolePayload,
  RoomState,
  RoundEndPayload,
  RoundStatus,
  VoteCastPayload,
  VoteStartPayload,
  RoundStartPayload,
} from '@alspy/game';
import { Importance, initToast, Level } from '@alspy/services/toast';
import { log, navigateToPage } from '@alspy/spa';
import { icon } from '@alspy/utils/icon';

type Phase = 'waiting' | 'round' | 'vote' | 'results';

const PHASE_OF: Record<RoundStatus, Phase> = {
  waiting: 'waiting',
  in_progress: 'round',
  voting: 'vote',
  finished: 'results',
};

/**
 * The room is a small state machine fed by the websocket. Nothing here decides
 * game outcomes - it renders whichever phase the server says the round is in,
 * and posts player intent back over HTTP.
 */
class Room {
  private state: RoomState;
  private channel: Channel;
  private reveal: RevealCard;
  private roundTimer: Countdown;
  private voteTimer: Countdown;
  private players: Player[];
  private teardown: Array<() => void> = [];
  /**
   * The round the card is currently holding a word for. RoundStartEvent and
   * RoleEvent travel on independent server channels, so the role can land
   * first; without this the round-start handler would wipe the word it just
   * received and the card would stay blank until a reload.
   */
  private roleRoundID: number | null = null;

  constructor(state: RoomState) {
    this.state = state;
    this.players = state.players ?? [];

    this.channel = poker.channel('game', state.roomID);
    this.reveal = new RevealCard(el('#reveal'));
    this.roundTimer = new Countdown(
      el('#round-timer'),
      el('#round-timer-value')
    );
    this.voteTimer = new Countdown(el('#vote-timer'), el('#vote-timer-value'));

    this.listen();
    this.wireControls();

    this.renderPlayers();
    this.restore();
  }

  /** Put the page back into whatever phase the round was already in. */
  private restore() {
    const phase = PHASE_OF[this.state.status] ?? 'waiting';
    this.show(phase);

    if (phase === 'round' && this.state.endsAt) {
      this.roundTimer.start(
        this.state.endsAt,
        Math.max(1, (this.state.endsAt - Date.now()) / 1000)
      );
    }
    if (phase === 'vote' && this.state.voteEndsAt) {
      this.renderVoteOptions();
      this.voteTimer.start(
        this.state.voteEndsAt,
        Math.max(1, (this.state.voteEndsAt - Date.now()) / 1000)
      );
    }
    // The role arrives over the socket exactly once, so a reload gets it back
    // from the hydration payload instead. The card is left sealed either way -
    // reloading should not flash your word at whoever is sitting next to you.
    if (this.state.role) {
      this.roleRoundID = this.state.roundID ?? null;
      this.reveal.setRole({
        word: this.state.role.word,
        isSpy: this.state.role.isSpy,
      });
    }
  }

  private listen() {
    this.channel.spy(EventName.Userjoinedevent, (p: Player) => {
      if (!this.players.some((x) => x.user_id === p.user_id)) {
        this.players.push({
          user_id: p.user_id,
          username: p.username,
          score: 0,
        });
        this.renderPlayers();
      }
    });

    this.channel.spy(EventName.Leftevent, (p: { user_id: number }) => {
      this.players = this.players.filter((x) => x.user_id !== p.user_id);
      this.renderPlayers();
    });

    this.channel.spy(EventName.Gameendevent, () => {
      toast().show(Level.Error, Importance.Major, {
        message: 'Hosti e mbylli dhomën.',
      });
      navigateToPage('/');
    });

    this.channel.spy(EventName.Roundstartevent, (p: RoundStartPayload) => {
      this.players = p.players ?? this.players;
      this.reveal.close();
      // Only wipe the card if the word it holds belongs to an older round.
      if (this.roleRoundID !== p.round_id) this.reveal.clear();
      this.renderPlayers();

      el<HTMLElement>('#round-number').textContent = String(p.round_number);
      this.show('round');
      this.roundTimer.start(p.ends_at, p.duration);
    });

    // Only this browser ever receives its own role.
    this.channel.spy(EventName.Roleevent, (p: RolePayload) => {
      this.roleRoundID = p.round_id;
      this.reveal.setRole({ word: p.word, isSpy: p.is_spy });
    });

    this.channel.spy(EventName.Votestartevent, (p: VoteStartPayload) => {
      this.players = p.players ?? this.players;
      this.roundTimer.stop();
      this.renderVoteOptions();
      this.show('vote');
      this.voteTimer.start(
        p.ends_at,
        Math.max(1, (p.ends_at - Date.now()) / 1000)
      );
    });

    this.channel.spy(EventName.Votecastevent, (p: VoteCastPayload) => {
      el<HTMLElement>('#vote-progress').textContent =
        `${p.voted} nga ${p.total} kanë votuar`;
    });

    this.channel.spy(EventName.Roundendevent, (p: RoundEndPayload) => {
      this.voteTimer.stop();
      this.renderResults(p);
      this.show('results');
    });

    this.channel.spy(
      EventName.Chatevent,
      (p: { msg: { username: string; text: string } }) => {
        this.appendChat(p.msg.username, p.msg.text);
      }
    );
  }

  private wireControls() {
    this.on('#start-game', 'click', () => {
      const duration = Number(
        (document.getElementById('round-duration') as HTMLSelectElement | null)
          ?.value ?? 300
      );
      void this.post('/game/start', { roomID: this.state.roomID, duration });
    });

    this.on('#next-round', 'click', () => {
      const duration = Number(
        (document.getElementById('round-duration') as HTMLSelectElement | null)
          ?.value ?? 300
      );
      void this.post('/game/next', { roomID: this.state.roomID, duration });
    });

    this.on('#copy-link', 'click', () => {
      navigator.clipboard
        .writeText(window.location.href)
        .then(() =>
          toast().show(Level.Success, Importance.Minor, {
            message: 'Linku u kopjua!',
          })
        )
        .catch(() =>
          toast().show(Level.Error, Importance.Minor, {
            message: 'Kopjimi dështoi.',
          })
        );
    });

    this.on('#leave-room', 'click', () => {
      client
        .post('/leave')
        .then(() => {
          this.channel.close();
          navigateToPage('/');
        })
        .catch(() => log({ level: 'error', msg: 'Failed to leave room' }));
    });

    const input = document.getElementById(
      'chat-input'
    ) as HTMLInputElement | null;
    const send = () => {
      const text = input?.value.trim();
      if (!text) return;
      // The server stamps the real username onto the message.
      this.channel.poke(EventName.Chatevent, { msg: { text } });
      if (input) input.value = '';
    };

    this.on('#send-chat-btn', 'click', send);
    this.on('#chat-input', 'keydown', (e) => {
      if ((e as KeyboardEvent).key === 'Enter') send();
    });
  }

  // --- rendering ------------------------------------------------------

  private show(phase: Phase) {
    for (const name of ['waiting', 'round', 'vote', 'results'] as Phase[]) {
      const panel = document.getElementById(`phase-${name}`);
      if (panel) panel.hidden = name !== phase;
    }
  }

  private renderPlayers() {
    const list = document.getElementById('player-list');
    if (!list) return;

    list.replaceChildren(
      ...this.players.map((p) => {
        const row = document.createElement('div');
        row.className = 'player-row';

        const name = document.createElement('span');
        name.className = 'player-name';
        name.textContent =
          p.user_id === this.state.userID ? `${p.username} (ti)` : p.username;

        const score = document.createElement('span');
        score.className = 'score-pill';
        score.textContent = String(p.score ?? 0);

        row.append(name, score);
        return row;
      })
    );

    const count = document.getElementById('player-count');
    if (count) count.textContent = String(this.players.length);

    const start = document.getElementById(
      'start-game'
    ) as HTMLButtonElement | null;
    if (start) {
      const enough = this.players.length >= this.state.minPlayers;
      start.disabled = !enough;
      start.replaceChildren();
      if (enough) start.append(icon('play'));
      start.append(
        enough ? 'Fillo Lojën' : `Duhen ${this.state.minPlayers} lojtarë`
      );
    }
  }

  private renderVoteOptions() {
    const list = document.getElementById('vote-list');
    if (!list) return;

    el<HTMLElement>('#vote-progress').textContent =
      `0 nga ${this.players.length} kanë votuar`;

    list.replaceChildren(
      ...this.players
        .filter((p) => p.user_id !== this.state.userID)
        .map((p) => {
          const btn = document.createElement('button');
          btn.type = 'button';
          btn.className = 'vote-option';
          btn.dataset.userId = String(p.user_id);

          const name = document.createElement('span');
          name.textContent = p.username;

          btn.append(name, icon('vote'));
          btn.addEventListener('click', () => this.castVote(p.user_id, list));
          return btn;
        })
    );
  }

  private castVote(suspectID: number, list: HTMLElement) {
    for (const btn of Array.from(
      list.querySelectorAll<HTMLButtonElement>('.vote-option')
    )) {
      const chosen = btn.dataset.userId === String(suspectID);
      btn.classList.toggle('is-chosen', chosen);
      btn.disabled = true;
    }

    void this.post('/game/vote', {
      roomID: this.state.roomID,
      suspectID,
    });
  }

  private renderResults(p: RoundEndPayload) {
    const spies = p.spies ?? [];
    const spyNames = this.players
      .filter((x) => spies.includes(x.user_id))
      .map((x) => x.username);

    el<HTMLElement>('#result-word').textContent = p.word || '—';
    el<HTMLElement>('#result-spy-word').textContent = p.spy_word || '—';

    const headline = el<HTMLElement>('#result-headline');
    const detail = el<HTMLElement>('#result-detail');

    if (p.spy_caught) {
      headline.replaceChildren(icon('trophy'), 'Spiuni u kap!');
      headline.style.color = 'var(--primary-teal)';
    } else {
      headline.replaceChildren(icon('spy'), 'Spiuni shpëtoi!');
      headline.style.color = 'var(--secondary-coral)';
    }

    const who =
      spyNames.length === 1
        ? `Spiuni ishte ${spyNames[0]}.`
        : `Spiunët ishin ${spyNames.join(', ')}.`;
    detail.textContent = p.tied
      ? `${who} Votat u ndanë barabar, ndaj askush nuk u akuzua.`
      : who;

    const board = document.getElementById('scoreboard');
    if (!board) return;

    const ranked = [...(p.scoreboard ?? [])].sort(
      (a, b) => (b.score ?? 0) - (a.score ?? 0)
    );

    board.replaceChildren(
      ...ranked.map((entry) => {
        const row = document.createElement('div');
        row.className = entry.is_spy ? 'player-row is-spy' : 'player-row';

        const name = document.createElement('span');
        name.className = 'player-name';
        if (entry.is_spy) name.append(icon('spy'));
        name.append(entry.username);

        const score = document.createElement('span');
        score.className = 'score-pill';
        score.textContent = String(entry.score ?? 0);

        row.append(name, score);
        return row;
      })
    );

    // Carry the running totals into the waiting-room list.
    this.players = ranked.map((x) => ({ ...x, is_spy: false }));
  }

  private appendChat(username: string, text: string) {
    const box = document.getElementById('chat-messages');
    if (!box) return;

    box.querySelector('.text-center')?.remove();

    const bubble = document.createElement('div');
    bubble.className = 'chat-bubble';

    const who = document.createElement('strong');
    who.textContent = `${username}: `;
    bubble.append(who, document.createTextNode(text));

    box.appendChild(bubble);
    box.scrollTop = box.scrollHeight;
  }

  // --- plumbing -------------------------------------------------------

  private async post(
    url: '/game/start' | '/game/vote' | '/game/next',
    body: object
  ) {
    try {
      await client.post(url, body);
    } catch (err) {
      toast().show(Level.Error, Importance.Major, {
        message: (err as Error).message || 'Diçka shkoi keq.',
      });
    }
  }

  private on(selector: string, type: string, handler: (e: Event) => void) {
    const node = document.querySelector(selector);
    if (!node) return;
    node.addEventListener(type, handler);
    this.teardown.push(() => node.removeEventListener(type, handler));
  }

  destroy() {
    this.roundTimer.stop();
    this.voteTimer.stop();
    for (const fn of this.teardown) fn();
    this.teardown = [];
    poker.closeChannel('game');
  }
}

function el<T extends HTMLElement>(selector: string): T {
  return document.querySelector(selector) as T;
}

function toast() {
  return initToast();
}

let room: Room | null = null;

export const pageRoomInit = () => {
  const root = document.getElementById('game-room');
  if (!root) return;

  const raw = root.dataset.state;
  if (!raw) {
    log({ level: 'error', msg: 'Room page rendered without state' });
    return;
  }

  try {
    room = new Room(JSON.parse(raw) as RoomState);
  } catch (err) {
    log({ level: 'error', msg: `Failed to start room: ${err}` });
  }
};

export const pageRoomDestroy = () => {
  room?.destroy();
  room = null;
};

// Never serve a room from cache: the phase and the player list move constantly.
export const pageRoomCache = (): number => -1;
