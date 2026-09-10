export type RoundStatus = 'waiting' | 'in_progress' | 'voting' | 'finished';

export type Player = {
  user_id: number;
  username: string;
  is_spy?: boolean;
  score?: number;
};

/** Hydration payload rendered into the room page by the server. */
export type RoomState = {
  roomID: string;
  userID: number;
  username: string;
  isHost: boolean;
  maxPlayers: number;
  minPlayers: number;
  spyNumber: number;
  status: RoundStatus;
  roundID: number;
  roundNumber: number;
  endsAt: number;
  voteEndsAt: number;
  players: Player[];
  /** This player's own word, present only while a round is under way. */
  role: { word: string; isSpy: boolean } | null;
};

export type RoundStartPayload = {
  round_id: number;
  round_number: number;
  ends_at: number;
  duration: number;
  spy_count: number;
  players: Player[];
};

export type RolePayload = {
  round_id: number;
  word: string;
  is_spy: boolean;
};

export type VoteStartPayload = {
  round_id: number;
  ends_at: number;
  players: Player[];
};

export type VoteCastPayload = {
  round_id: number;
  voted: number;
  total: number;
};

export type Vote = {
  voter_id: number;
  suspect_id: number;
};

export type RoundEndPayload = {
  round_id: number;
  word: string;
  spy_word: string;
  spies: number[] | null;
  accused: number;
  tied: boolean;
  spy_caught: boolean;
  votes: Vote[] | null;
  scoreboard: Player[];
};

/** One word and the near-miss handed to the spy. */
export type WordPair = {
  word: string;
  spyWord: string;
};
