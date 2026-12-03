export type GameState =
  | 'WAITING'
  | 'PREPARING'
  | 'PLAYING'
  | 'PAUSED'
  | 'LEVEL_CLEAR'
  | 'CONNECTION_PAUSED'
  | 'VICTORY'
  | 'GAME_OVER'
  | 'GAME_ABORTED'

export type Player = {
  id: string
  nickname: string
  connected: boolean
  cardCount: number
}

export type Outcome = {
  kind?: 'MISTAKE' | 'STAR_USED' | 'REFOCUS'
  playedCard?: number
  discarded?: number[]
  reward?: { kind: 'LIFE' | 'STAR'; added: number }
}

export type Snapshot = {
  code: string
  capacity: number
  hostId: string
  stateVersion: number
  players: Player[]
  state: GameState
  gameId?: string
  phaseId?: number
  level: number
  maxLevel: number
  lives: number
  stars: number
  pileTop: number | null
  pileCount: number
  completedLevels: number
  lastOutcome?: Outcome
  selfId: string
  ownHand: number[]
}

export type Action =
  | { type: 'start_game' | 'start_round' | 'request_refocus' | 'resume_round' | 'play_again' | 'leave_room' }
  | { type: 'play_card'; card: number }
  | { type: 'use_star' }

export type ServerMessage =
  | { type: 'snapshot'; snapshot: Snapshot }
  | { type: 'ack'; actionId: string; stateVersion: number }
  | { type: 'error'; actionId?: string; code: string }
  | { type: 'session_error'; code: string }

export const normalizeCode = (value: string) => value.trim().toUpperCase()
export const isRoomCode = (value: string) => /^[A-HJ-NP-Z2-9]{6}$/.test(value)

export function socketURL(href: string, code: string) {
  const url = new URL(`/ws/${code}`, href)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  return url.toString()
}

export function command(action: Action, actionId: string, snapshot: Snapshot) {
  const base = { type: action.type, actionId }
  switch (action.type) {
    case 'start_game':
    case 'leave_room':
      return base
    case 'play_again':
      return { ...base, gameId: snapshot.gameId }
    case 'play_card':
      return { ...base, gameId: snapshot.gameId, phaseId: snapshot.phaseId, payload: { card: action.card } }
    case 'use_star':
      return { ...base, gameId: snapshot.gameId, phaseId: snapshot.phaseId, payload: { confirmed: true } }
    default:
      return { ...base, gameId: snapshot.gameId, phaseId: snapshot.phaseId }
  }
}

const errors: Record<string, string> = {
  INVALID_INPUT: 'Check what you entered and try again.',
  ROOM_NOT_FOUND: 'Room not found. Check the room code.',
  ROOM_FULL: 'This room is full.',
  GAME_ACTIVE: 'A game has already started in this room.',
  NICKNAME_TAKEN: 'That nickname is already in use in this room.',
  UNAUTHORIZED: 'Your room session has ended.',
  NOT_HOST: 'Only the host can do that.',
  INVALID_STATE: 'That action is unavailable right now.',
  STALE_PHASE: 'The round has changed. Try again when ready.',
  INVALID_CARD: 'You can only play your lowest card.',
  NO_STARS: 'There are no sync tokens left.',
  PLAYER_DISCONNECTED: 'Wait until everyone is connected.',
  RATE_LIMITED: 'Too many requests. Try again in a moment.',
}

export function errorMessage(code: string) {
  return Object.hasOwn(errors, code) ? errors[code] : 'Something went wrong. Try again.'
}
