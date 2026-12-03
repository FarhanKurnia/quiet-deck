// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ServerMessage, Snapshot } from './protocol'
import { socketURL } from './protocol'
import { retryDelay, RoomClient } from './roomClient'
import type { RoomState } from './roomClient'

class FakeSocket extends EventTarget {
  static OPEN = 1
  static sockets: FakeSocket[] = []
  readyState = 1
  send = vi.fn<(message: string) => void>()

  constructor() {
    super()
    FakeSocket.sockets.push(this)
  }

  message(message: ServerMessage) {
    this.dispatchEvent(new MessageEvent('message', { data: JSON.stringify(message) }))
  }

  close(code = 1006) {
    this.readyState = 3
    this.dispatchEvent(new CloseEvent('close', { code }))
  }
}

function snapshot(version: number, patch: Partial<Snapshot> = {}): ServerMessage {
  return {
    type: 'snapshot',
    snapshot: {
      code: 'ABCDEF', selfId: 'a', hostId: 'a', players: [], capacity: 8, state: 'PLAYING',
      gameId: 'game', phaseId: 2, stateVersion: version, ownHand: [23], pileCount: 0, pileTop: null,
      level: 1, maxLevel: 12, lives: 2, stars: 1, completedLevels: 0, ...patch,
    },
  }
}

describe('browser room client', () => {
  let client: RoomClient | undefined

  beforeEach(() => {
    FakeSocket.sockets = []
    vi.useFakeTimers()
    vi.stubGlobal('WebSocket', FakeSocket)
  })

  afterEach(() => {
    client?.stop()
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  function open() {
    const updates: RoomState[] = []
    const end = vi.fn()
    client = new RoomClient('ABCDEF', (state) => updates.push(state), end)
    vi.advanceTimersByTime(0)
    return { client, socket: FakeSocket.sockets[0], latest: () => updates.at(-1), end }
  }

  it('locks play until ack and the authoritative snapshot, with no optimistic change', () => {
    const { client, socket, latest } = open()
    socket.message(snapshot(4))
    expect(client.send({ type: 'play_card', card: 23 })).toBe(true)
    expect(client.send({ type: 'play_card', card: 23 })).toBe(false)
    const action = JSON.parse(socket.send.mock.calls[0][0])
    expect(action).toMatchObject({ type: 'play_card', gameId: 'game', phaseId: 2, payload: { card: 23 } })
    expect(latest()?.snapshot?.ownHand).toEqual([23])
    expect(latest()?.snapshot?.pileTop).toBeNull()
    socket.message({ type: 'ack', actionId: action.actionId, stateVersion: 5 })
    socket.message(snapshot(3, { ownHand: [88] }))
    expect(latest()?.pending).not.toBeNull()
    expect(latest()?.snapshot?.ownHand).toEqual([23])
    socket.message(snapshot(5, { ownHand: [], pileTop: 23, pileCount: 1 }))
    expect(latest()?.pending).toBeNull()
    expect(latest()?.snapshot?.pileTop).toBe(23)
  })

  it('waits for a new snapshot on reconnect and never automatically replays a play', () => {
    const { client, socket, latest, end } = open()
    socket.message(snapshot(3))
    expect(client.send({ type: 'play_card', card: 23 })).toBe(true)
    socket.close()
    expect(latest()?.status).toBe('reconnecting')
    expect(client.send({ type: 'play_card', card: 23 })).toBe(false)
    vi.advanceTimersByTime(500)
    const replacement = FakeSocket.sockets[1]
    expect(replacement.send).not.toHaveBeenCalled()
    replacement.message(snapshot(4, { state: 'PAUSED', phaseId: 4 }))
    expect(latest()?.status).toBe('connected')
    expect(latest()?.snapshot?.state).toBe('PAUSED')
    replacement.close(4002)
    expect(end).toHaveBeenCalledWith('This room is open in another tab or device.')
    vi.advanceTimersByTime(6000)
    expect(FakeSocket.sockets).toHaveLength(2)
  })
})

it('derives filesystem-independent socket URLs and bounds reconnect delays', () => {
  expect(socketURL('https://cards.example/room/ABCDEF', 'ABCDEF')).toBe('wss://cards.example/ws/ABCDEF')
  expect(socketURL('http://192.168.0.12:5173/?room=ABCDEF', 'ABCDEF')).toBe('ws://192.168.0.12:5173/ws/ABCDEF')
  expect(retryDelay(0, 0)).toBeLessThan(retryDelay(1, 0))
  expect(retryDelay(30, 1)).toBe(5000)
})
