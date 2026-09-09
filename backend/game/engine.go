// Package game owns the rules of a round: who is the spy, which word each
// player is dealt, when discussion turns into voting, and how the result scores.
// Handlers translate HTTP into these calls; the engine decides everything else
// so the browser is never trusted with game state.
package game

import (
	"context"
	cryptorand "crypto/rand"
	"errors"
	"math/big"
	"sync"
	"time"

	"go.uber.org/zap"

	"spyal/core"
	"spyal/events"
	"spyal/models"
	"spyal/repos"
)

var (
	ErrNotHost      = errors.New("vetëm hosti mund ta bëjë këtë")
	ErrNotEnough    = errors.New("duhen të paktën 3 lojtarë për të filluar")
	ErrWrongPhase   = errors.New("loja nuk është në fazën e duhur")
	ErrRoomNotFound = errors.New("dhoma nuk u gjet")
	ErrSelfVote     = errors.New("nuk mund të votosh veten")
)

// Payload keys shared by every event this engine dispatches.
const (
	keyTopic   = "topic"
	keyRoundID = "round_id"
)

type Engine struct {
	games  repos.GameRepository
	rounds repos.RoundRepository
	words  repos.WordRepository
	log    *zap.Logger

	mu     sync.Mutex
	timers map[int64]*time.Timer // roundID -> pending phase transition
	locks  map[int64]*sync.Mutex // roundID -> transition lock
}

func NewEngine(
	l *zap.Logger,
	g repos.GameRepository,
	r repos.RoundRepository,
	w repos.WordRepository,
) *Engine {
	return &Engine{
		games:  g,
		rounds: r,
		words:  w,
		log:    l,
		timers: make(map[int64]*time.Timer),
		locks:  make(map[int64]*sync.Mutex),
	}
}

// Snapshot is everything a freshly loaded page needs to render the room in
// whatever phase it happens to be in.
type Snapshot struct {
	Game    *models.Game
	Round   *models.Round
	Players []*models.RoundPlayer
	Votes   []models.Vote
}

func (e *Engine) Load(ctx context.Context, roomID string) (*Snapshot, error) {
	var g models.Game
	if err := e.games.GetBy(ctx, &g, "room_id", roomID); err != nil {
		return nil, ErrRoomNotFound
	}

	round, err := e.rounds.GetLatestByGame(ctx, g.ID)
	if err != nil {
		return nil, err
	}

	players, err := e.rounds.GetPlayers(ctx, round.ID)
	if err != nil {
		return nil, err
	}

	snap := &Snapshot{Game: &g, Round: round, Players: players}

	if round.Status == models.RoundVoting || round.Status == models.RoundFinished {
		if votes, err := e.rounds.GetVotes(ctx, round.ID); err == nil {
			snap.Votes = votes
		}
	}

	return snap, nil
}

// Start deals roles and opens the discussion window. Host only.
func (e *Engine) Start(ctx context.Context, roomID string, userID int64, duration time.Duration) error {
	snap, err := e.Load(ctx, roomID)
	if err != nil {
		return err
	}
	if snap.Game.HostID != userID {
		return ErrNotHost
	}
	if snap.Round.Status != models.RoundWaiting {
		return ErrWrongPhase
	}
	if len(snap.Players) < models.MinPlayers {
		return ErrNotEnough
	}

	return e.deal(ctx, snap, duration)
}

// Vote records an accusation and ends the round early once everyone has voted.
func (e *Engine) Vote(ctx context.Context, roomID string, voterID, suspectID int64) error {
	if voterID == suspectID {
		return ErrSelfVote
	}

	snap, err := e.Load(ctx, roomID)
	if err != nil {
		return err
	}
	if snap.Round.Status != models.RoundVoting {
		return ErrWrongPhase
	}

	if err := e.rounds.CastVote(ctx, snap.Round.ID, voterID, suspectID); err != nil {
		return err
	}

	votes, err := e.rounds.GetVotes(ctx, snap.Round.ID)
	if err != nil {
		return err
	}

	core.Dispatch(events.NewVoteCastEvent(map[string]any{
		keyTopic:   roomID,
		keyRoundID: snap.Round.ID,
		"voted":    len(votes),
		"total":    len(snap.Players),
	}))

	if len(votes) >= len(snap.Players) {
		e.finish(ctx, roomID, snap.Round.ID)
	}

	return nil
}

// Next opens a fresh round for the same room, carrying the scoreboard forward.
// Host only.
func (e *Engine) Next(ctx context.Context, roomID string, userID int64, duration time.Duration) error {
	snap, err := e.Load(ctx, roomID)
	if err != nil {
		return err
	}
	if snap.Game.HostID != userID {
		return ErrNotHost
	}
	if snap.Round.Status != models.RoundFinished {
		return ErrWrongPhase
	}
	if len(snap.Players) < models.MinPlayers {
		return ErrNotEnough
	}

	next := &models.Round{
		GameID:      snap.Game.ID,
		Word:        snap.Round.Word,
		SpyWord:     snap.Round.SpyWord,
		RoundNumber: snap.Round.RoundNumber + 1,
	}
	if err := e.rounds.Create(ctx, next); err != nil {
		return err
	}

	for _, p := range snap.Players {
		if err := e.rounds.AddParticipant(ctx, next.ID, p.UserID, false); err != nil {
			return err
		}
	}
	if err := e.rounds.CarryScores(ctx, snap.Round.ID, next.ID); err != nil {
		return err
	}

	players, err := e.rounds.GetPlayers(ctx, next.ID)
	if err != nil {
		return err
	}

	return e.deal(ctx, &Snapshot{Game: snap.Game, Round: next, Players: players}, duration)
}

// Role reports the word one player is holding in the round currently under way.
// The live role is pushed over the socket and never repeated, so a player who
// reloads has no way back to it; this lets the room page hand it straight back
// on hydration. It only ever resolves the caller's own word - the other side of
// the pair is never loaded, so there is nothing to leak.
func (e *Engine) Role(ctx context.Context, snap *Snapshot, userID int64) (string, bool, bool) {
	if snap.Round.Status != models.RoundInProgress && snap.Round.Status != models.RoundVoting {
		return "", false, false
	}

	var me *models.RoundPlayer
	for _, p := range snap.Players {
		if p.UserID == userID {
			me = p
			break
		}
	}
	if me == nil {
		return "", false, false
	}

	wordID := snap.Round.Word
	if me.IsSpy {
		wordID = snap.Round.SpyWord
	}

	var w models.Word
	if err := e.words.GetBy(ctx, &w, "id", wordID); err != nil {
		e.log.Warn("could not restore player role", zap.Error(err))
		return "", false, false
	}

	return w.Word, me.IsSpy, true
}

// deal picks the words, chooses the spies and tells each player privately.
func (e *Engine) deal(ctx context.Context, snap *Snapshot, duration time.Duration) error {
	pair, err := e.words.RandomPair(ctx, []int64{snap.Round.Word, snap.Round.SpyWord})
	if err != nil {
		return err
	}

	if duration <= 0 {
		duration = time.Duration(models.DefaultRoundSeconds) * time.Second
	}

	spyIDs := pickSpies(snap.Players, snap.Game.SpyNumber)
	endsAt := time.Now().UTC().Add(duration)

	if err := e.rounds.SetWords(ctx, snap.Round.ID, pair.MainID, pair.RelatedID); err != nil {
		return err
	}
	if err := e.rounds.Start(ctx, snap.Round.ID, spyIDs, duration, endsAt); err != nil {
		return err
	}

	roomID := snap.Game.RoomID
	core.Dispatch(events.NewRoundStartEvent(map[string]any{
		keyTopic:       roomID,
		keyRoundID:     snap.Round.ID,
		"round_number": snap.Round.RoundNumber,
		"ends_at":      endsAt.UnixMilli(),
		"duration":     int(duration.Seconds()),
		"spy_count":    len(spyIDs),
		"players":      publicPlayers(snap.Players),
	}))

	// Each player learns their own word and nothing about anyone else's.
	for _, p := range snap.Players {
		isSpy := contains(spyIDs, p.UserID)
		word := pair.MainWord
		if isSpy {
			word = pair.RelatedWord
		}
		core.Dispatch(events.NewRoleEvent(map[string]any{
			keyTopic:   roomID,
			"to":       []int64{p.UserID},
			keyRoundID: snap.Round.ID,
			"word":     word,
			"is_spy":   isSpy,
		}))
	}

	e.schedule(snap.Round.ID, duration, func() {
		e.beginVoting(context.Background(), roomID, snap.Round.ID)
	})

	return nil
}

// beginVoting closes discussion and opens the ballot.
func (e *Engine) beginVoting(ctx context.Context, roomID string, roundID int64) {
	unlock := e.lock(roundID)
	defer unlock()

	round, players, ok := e.reload(ctx, roomID, roundID)
	if !ok || round.Status != models.RoundInProgress {
		return
	}

	voteWindow := time.Duration(models.VoteSeconds) * time.Second
	voteEndsAt := time.Now().UTC().Add(voteWindow)

	if err := e.rounds.BeginVoting(ctx, roundID, voteEndsAt); err != nil {
		e.log.Error("failed to open voting", zap.Error(err))
		return
	}

	core.Dispatch(events.NewVoteStartEvent(map[string]any{
		keyTopic:   roomID,
		keyRoundID: roundID,
		"ends_at":  voteEndsAt.UnixMilli(),
		"players":  publicPlayers(players),
	}))

	e.schedule(roundID, voteWindow, func() {
		e.finish(context.Background(), roomID, roundID)
	})
}

// finish tallies the ballot, scores it and reveals everything.
func (e *Engine) finish(ctx context.Context, roomID string, roundID int64) {
	unlock := e.lock(roundID)
	defer unlock()

	round, players, ok := e.reload(ctx, roomID, roundID)
	if !ok || round.Status != models.RoundVoting {
		return
	}

	e.cancel(roundID)

	votes, err := e.rounds.GetVotes(ctx, roundID)
	if err != nil {
		e.log.Error("failed to read votes", zap.Error(err))
		return
	}

	accused, tied := tally(votes)
	spies := spyIDsOf(players)
	caught := !tied && accused != 0 && contains(spies, accused)

	points := score(players, votes, spies, caught)
	if err := e.rounds.AddScores(ctx, roundID, points); err != nil {
		e.log.Error("failed to score round", zap.Error(err))
	}
	if err := e.rounds.Finish(ctx, roundID); err != nil {
		e.log.Error("failed to finish round", zap.Error(err))
		return
	}

	word, spyWord := e.wordsOf(ctx, round)

	// Re-read so the scoreboard we publish includes this round's points.
	final, err := e.rounds.GetPlayers(ctx, roundID)
	if err != nil {
		final = players
	}

	core.Dispatch(events.NewRoundEndEvent(map[string]any{
		keyTopic:     roomID,
		keyRoundID:   roundID,
		"word":       word,
		"spy_word":   spyWord,
		"spies":      spies,
		"accused":    accused,
		"tied":       tied,
		"spy_caught": caught,
		"votes":      votes,
		"scoreboard": scoreboard(final),
	}))

	e.forget(roundID)
}

func (e *Engine) wordsOf(ctx context.Context, round *models.Round) (string, string) {
	var main, spy models.Word
	if err := e.words.GetBy(ctx, &main, "id", round.Word); err != nil {
		e.log.Warn("could not load round word", zap.Error(err))
	}
	if err := e.words.GetBy(ctx, &spy, "id", round.SpyWord); err != nil {
		e.log.Warn("could not load spy word", zap.Error(err))
	}
	return main.Word, spy.Word
}

func (e *Engine) reload(ctx context.Context, roomID string, roundID int64) (*models.Round, []*models.RoundPlayer, bool) {
	snap, err := e.Load(ctx, roomID)
	if err != nil || snap.Round.ID != roundID {
		return nil, nil, false
	}
	return snap.Round, snap.Players, true
}

// --- phase timers -----------------------------------------------------------

func (e *Engine) schedule(roundID int64, d time.Duration, fn func()) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if t, ok := e.timers[roundID]; ok {
		t.Stop()
	}
	e.timers[roundID] = time.AfterFunc(d, fn)
}

func (e *Engine) cancel(roundID int64) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if t, ok := e.timers[roundID]; ok {
		t.Stop()
		delete(e.timers, roundID)
	}
}

func (e *Engine) lock(roundID int64) func() {
	e.mu.Lock()
	l, ok := e.locks[roundID]
	if !ok {
		l = &sync.Mutex{}
		e.locks[roundID] = l
	}
	e.mu.Unlock()

	l.Lock()
	return l.Unlock
}

// forget drops the per-round bookkeeping once the round can no longer change.
func (e *Engine) forget(roundID int64) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if t, ok := e.timers[roundID]; ok {
		t.Stop()
		delete(e.timers, roundID)
	}
	delete(e.locks, roundID)
}

// --- rules ------------------------------------------------------------------

// minNonSpies is how many ordinary players a round must keep: with fewer than
// two there is nobody to compare answers between.
const minNonSpies = 2

// pickSpies chooses the spies at random, always leaving at least two ordinary
// players so there is somebody to compare answers with.
func pickSpies(players []*models.RoundPlayer, want int) []int64 {
	maxSpies := len(players) - minNonSpies
	if maxSpies < 1 {
		maxSpies = 1
	}
	if want < 1 {
		want = 1
	}
	if want > maxSpies {
		want = maxSpies
	}

	ids := make([]int64, len(players))
	for i, p := range players {
		ids[i] = p.UserID
	}
	shuffle(ids)

	return ids[:want]
}

// shuffle is a Fisher-Yates over crypto/rand. Who the spy is decides the round,
// so it must not be predictable from a seed that a player could guess.
func shuffle(ids []int64) {
	for i := len(ids) - 1; i > 0; i-- {
		n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			// crypto/rand does not fail in practice; leaving the tail
			// unshuffled is safer than falling back to a weak source.
			return
		}
		j := n.Int64()
		ids[i], ids[j] = ids[j], ids[i]
	}
}

// tally returns the most-accused player, and whether the top spot was a tie.
// A tie means nobody is caught - the spies get away with it.
func tally(votes []models.Vote) (int64, bool) {
	if len(votes) == 0 {
		return 0, true
	}

	counts := make(map[int64]int, len(votes))
	for _, v := range votes {
		counts[v.SuspectID]++
	}

	var (
		accused int64
		tied    bool
		best    int
	)
	for id, n := range counts {
		switch {
		case n > best:
			best, accused, tied = n, id, false
		case n == best:
			tied = true
		}
	}
	return accused, tied
}

func score(players []*models.RoundPlayer, votes []models.Vote, spies []int64, caught bool) map[int64]int {
	points := make(map[int64]int, len(players))

	if caught {
		// The room found a spy: everyone who is not a spy shares the win.
		for _, p := range players {
			if !contains(spies, p.UserID) {
				points[p.UserID] += models.PointsSpyCaught
			}
		}
	} else {
		// Nobody was pinned down, so the spies escape.
		for _, id := range spies {
			points[id] += models.PointsSpyEscaped
		}
	}

	// Individually pointing at a real spy always earns something, so a lone
	// correct voter is still rewarded when the room gets it wrong.
	for _, v := range votes {
		if !contains(spies, v.VoterID) && contains(spies, v.SuspectID) {
			points[v.VoterID] += models.PointsCorrectGuess
		}
	}

	return points
}

func spyIDsOf(players []*models.RoundPlayer) []int64 {
	var out []int64
	for _, p := range players {
		if p.IsSpy {
			out = append(out, p.UserID)
		}
	}
	return out
}

func publicPlayers(players []*models.RoundPlayer) []map[string]any {
	out := make([]map[string]any, 0, len(players))
	for _, p := range players {
		out = append(out, map[string]any{
			"user_id":  p.UserID,
			"username": p.Username,
		})
	}
	return out
}

func scoreboard(players []*models.RoundPlayer) []map[string]any {
	out := make([]map[string]any, 0, len(players))
	for _, p := range players {
		out = append(out, map[string]any{
			"user_id":  p.UserID,
			"username": p.Username,
			"score":    p.Score,
			"is_spy":   p.IsSpy,
		})
	}
	return out
}

func contains(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
