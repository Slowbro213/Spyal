# ALSpy 🇦🇱🔍

A minimalist, Albanian-language take on Spyfall — built with Go on the back end
and a hand-rolled TypeScript front end (no framework, no runtime dependencies).

---

## 🎮 Si luhet (the twist)

Everyone in the room is dealt the same word — except the spy, who is dealt a
**similar** word and is told they are the spy. `Deti` versus `Oqeani`,
`Bakllavaja` versus `Kadaifi`. The near-miss is the whole game: the spy's answers
sound almost right, and the room has to notice.

A round runs in three beats:

1. **Diskutim** — a countdown (3/5/8 minutes) while players question each other.
2. **Votim** — when the clock runs out everyone votes at once, in secret.
3. **Zbulim** — the words, the spy and the updated scoreboard are revealed.

Scoring: catching the spy earns every non-spy a point, and a spy who escapes
takes two. Pointing at a real spy always earns a point of its own, so a lone
correct voter is rewarded even when the room gets it wrong. A tied vote means
nobody is accused and the spy walks.

Two ways to play:

- **Online** — a room with a share link, real-time over websockets.
- **Lokale (pass-and-play)** — one device passed around the table. No account
  needed. The browser pulls a batch of word pairs from the API, so it never
  holds a copy of the word library.

---

## 🔧 Tech Stack

- **Backend**: Go (`net/http`, server-side templating, no web framework)
- **Frontend**: TypeScript, HTML, Tailwind — a small hand-rolled SPA layer
- **Realtime**: websockets over a custom channel/event bus ("poked")
- **Storage**: Postgres (game state, words) + Valkey/Redis (cache)
- **Build**: [bun][bun-url]
- **Git hooks**: [lefthook][lefthook-url]

---

## 🧪 Development Setup

### 1. Start Postgres and Valkey

```bash
docker compose up -d postgres valkey
```

### 2. Configure the backend

```bash
cp backend/.env.development.example backend/.env.development
```

The defaults already match `compose.yml`. Note `LOG_FILE`: the production
default is `/var/log/alspy.log`, which needs root, so point it somewhere
writable for local runs.

### 3. Migrate and seed

```bash
cd backend
set -a && . ./.env.development && set +a
go run ./cmd/migrate     # schema
go run ./cmd/seed        # Albanian words + similarity pairs
```

### 4. Build the frontend

```bash
cd frontend && bun install && bun run build
```

### 5. Run the server

```bash
cd backend && go run ./cmd/server
```

The app is at `http://localhost:8080`.

For a watch loop over both halves, `make dev` runs `air` and rebuilds the
frontend on change.

---

## 🧠 Architecture notes

**Events and channels.** Realtime messages flow through a generated registry.
Adding an event means dropping a `*_event.go` into `backend/events` and a
matching listener into `backend/listeners`, then running:

```bash
cd backend && go run cmd/register/main.go
```

That regenerates the Go registries *and* `frontend/src/ts/poke/types.ts`, so the
event IDs on both sides can never drift apart.

**Broadcast scoping.** Events are delivered only to the sockets joined to their
topic (the room code). Events implementing `contracts.Targeted` narrow further
to named user IDs — that is how a player receives a word the rest of the room
cannot read.

**Trust boundary.** Websocket connections authenticate with the same cookie the
page uses, so every socket knows which user it belongs to. Clients may only
originate the events listed in `events/client_origin.go` (chat and echo);
anything else — roles, round transitions, results — is authored by the server
and rejected if a client sends it. Sender identity on chat is stamped from the
session, not read from the payload.

**Reloading mid-round.** A role is pushed to its owner's socket once and never
repeated, so the room page hydration hands the player their own word back
(`Engine.Role`). It resolves a single word — the other side of the pair is never
loaded — so a civilian's page has no way to contain the spy word. The card is
still rendered sealed, since reloading should not flash your word at the person
sitting next to you.

**Round rules** live in `backend/game/engine.go`. Handlers only translate HTTP
into engine calls; the engine decides everything, including the phase clock.

---

## 📁 Folder Structure

```text
backend/
├── cmd/            # server, migrate, seed, register entrypoints
├── game/           # round rules: roles, phases, voting, scoring
├── core/           # router, channels, websocket connections, event hub
├── events/         # event types (registry is generated)
├── listeners/      # event handlers (registry is generated)
├── channels/       # websocket channels
├── handlers/       # HTTP handlers
├── repos/          # data access
├── migrations/     # SQL migrations
└── pkg/            # renderer, logger, metrics, helpers

frontend/
├── src/ts/spa/     # page cache, navigation, fragment loading
├── src/ts/game/    # countdown + reveal-card primitives
├── src/ts/pages/   # per-page controllers (room, local, remote, login)
├── src/ts/poke/    # websocket client (types are generated)
├── views/          # Go HTML templates
└── public/css/     # Tailwind source
```

---

## 🧼 Available Commands

```bash
make lint
make test
make build
make dev
make precommit
```

---

## 🧠 Contributing

Pull requests are welcome!
This project is a learning ground for building lightweight, maintainable web
apps with Go and Bun.

[bun-url]: https://bun.sh/
[lefthook-url]: https://github.com/evilmartians/lefthook
