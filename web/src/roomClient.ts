import { command, errorMessage, socketURL } from './protocol'
import type { Action, ServerMessage, Snapshot } from './protocol'

type Pending = { id: string; type: Action['type']; acknowledgedVersion?: number }

export type RoomState = {
  status: 'connecting' | 'connected' | 'reconnecting'
  snapshot: Snapshot | null
  pending: Pending | null
  error: string
}

export const initialRoomState: RoomState = {
  status: 'connecting',
  snapshot: null,
  pending: null,
  error: '',
}

export function pendingAfterSnapshot(pending: Pending | null, version: number) {
  return pending?.acknowledgedVersion !== undefined && pending.acknowledgedVersion <= version ? null : pending
}

export function retryDelay(attempt: number, random: number) {
  return Math.min(5000, Math.round(350 * 2 ** Math.min(4, attempt) * (0.8 + 0.4 * random)))
}

export class RoomClient {
  private state = initialRoomState
  private socket: WebSocket | null = null
  private attempt = 0
  private retryTimer?: number
  private socketTimer?: number
  private actionTimer?: number
  private stopped = false

  constructor(
    private code: string,
    private publish: (state: RoomState) => void,
    private onEnd: (message: string) => void,
  ) {
    window.addEventListener('online', this.online)
    window.addEventListener('offline', this.offline)
    this.retryTimer = window.setTimeout(() => this.connect(), 0)
  }

  send(action: Action) {
    const { snapshot, status, pending } = this.state
    const socket = this.socket
    if (status !== 'connected' || !snapshot || pending || socket?.readyState !== WebSocket.OPEN) {
      return false
    }
    // LAN HTTP can be an insecure context, where randomUUID is unavailable.
    const id = Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, '0')).join('')
    this.change({ pending: { id, type: action.type }, error: '' })
    try {
      socket.send(JSON.stringify(command(action, id, snapshot)))
      this.actionTimer = window.setTimeout(() => socket.close(), 8000)
      return true
    } catch {
      socket.close()
      return false
    }
  }

  stop() {
    this.stopped = true
    this.clearTimers()
    window.removeEventListener('online', this.online)
    window.removeEventListener('offline', this.offline)
    const socket = this.socket
    this.socket = null
    socket?.close()
  }

  private change(patch: Partial<RoomState>) {
    this.state = { ...this.state, ...patch }
    this.publish(this.state)
  }

  private connect() {
    if (this.stopped || this.socket) return
    if (!navigator.onLine) {
      this.change({ status: 'reconnecting' })
      return
    }
    const socket = new WebSocket(socketURL(window.location.href, this.code))
    this.socket = socket
    this.socketTimer = window.setTimeout(() => socket.close(), 10000)
    socket.addEventListener('message', (event) => {
      if (this.socket === socket && socket.readyState === WebSocket.OPEN) this.receive(event.data)
    })
    socket.addEventListener('error', () => socket.close())
    socket.addEventListener('close', ({ code }) => {
      if (this.socket !== socket) return
      this.socket = null
      this.clearTimers()
      switch (code) {
        case 4001:
          this.end('Your room session has ended. Create or join a room to play again.')
          return
        case 4002:
          this.end('This room is open in another tab or device.')
          return
        case 4003:
          this.end('')
          return
      }
      this.change({ status: 'reconnecting', pending: null, error: '' })
      this.retryTimer = window.setTimeout(() => this.connect(), retryDelay(this.attempt++, Math.random()))
    })
  }

  private receive(data: string) {
    let message: ServerMessage
    try {
      message = JSON.parse(data) as ServerMessage
    } catch {
      return
    }
    const { pending, snapshot } = this.state
    switch (message?.type) {
      case 'snapshot': {
        const updated = message.snapshot
        if (updated.code !== this.code || (snapshot && updated.stateVersion < snapshot.stateVersion)) return
        const next = pendingAfterSnapshot(pending, updated.stateVersion)
        window.clearTimeout(this.socketTimer)
        if (!next) window.clearTimeout(this.actionTimer)
        this.attempt = 0
        this.change({ status: 'connected', snapshot: updated, pending: next })
        return
      }
      case 'ack': {
        if (!pending || message.actionId !== pending.id) return
        if (pending.type === 'leave_room') {
          this.end('')
          return
        }
        const next = pendingAfterSnapshot(
          { ...pending, acknowledgedVersion: message.stateVersion },
          snapshot?.stateVersion ?? 0,
        )
        if (!next) window.clearTimeout(this.actionTimer)
        this.change({ pending: next })
        return
      }
      case 'error':
        if (pending && message.actionId === pending.id) {
          window.clearTimeout(this.actionTimer)
          this.change({ pending: null, error: errorMessage(message.code) })
        }
        return
      case 'session_error':
        this.end('Your room session has ended. Create or join a room to play again.')
    }
  }

  private clearTimers() {
    window.clearTimeout(this.actionTimer)
    window.clearTimeout(this.socketTimer)
    window.clearTimeout(this.retryTimer)
  }

  private end(message: string) {
    this.stop()
    this.onEnd(message)
  }

  private online = () => {
    window.clearTimeout(this.retryTimer)
    this.connect()
  }

  private offline = () => {
    this.socket?.close()
    this.change({ status: 'reconnecting', pending: null })
  }
}
