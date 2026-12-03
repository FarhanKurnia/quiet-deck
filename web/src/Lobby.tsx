import { Copy, Link2 } from 'lucide-react'
import { useState } from 'react'
import { Notice } from './components'
import type { Action, Snapshot } from './protocol'

async function copyText(value: string) {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(value)
      return true
    } catch {
      // Plain HTTP LAN access can fall back to a manually selectable value.
    }
  }
  return false
}

export function Lobby({ snapshot: s, online, busy, error, onAction, onLeave }: {
  snapshot: Snapshot
  online: boolean
  busy: boolean
  error: string
  onAction: (action: Action) => boolean
  onLeave: () => void
}) {
  const [copyStatus, setCopyStatus] = useState('')
  const [manualCopy, setManualCopy] = useState('')
  const host = s.selfId === s.hostId
  const connected = s.players.every((player) => player.connected)
  const enoughPlayers = s.players.length >= 2
  const canStart = online && !busy && enoughPlayers && connected
  const hint = !online ? 'Reconnecting to the room…'
    : !enoughPlayers ? 'At least two players are needed to start.'
      : !connected ? 'Wait until every player is connected.'
        : host ? '' : 'Waiting for the host to start.'

  async function share(link: boolean) {
    const value = link ? new URL(`/?room=${s.code}`, window.location.href).href : s.code
    const success = await copyText(value)
    setCopyStatus(success ? (link ? 'Invite link copied.' : 'Room code copied.') : '')
    setManualCopy(success ? '' : value)
  }

  return (
    <>
      <section className="surface lobby-invite" aria-labelledby="lobby-title">
        <h1 id="lobby-title" className="eyebrow">Room code</h1>
        <p className="invite-code" data-testid="room-code">{s.code}</p>
        <div className="row-buttons">
          <button className="button secondary" onClick={() => void share(false)}><Copy size={16} aria-hidden="true" />Copy Code</button>
          <button className="button secondary" onClick={() => void share(true)}><Link2 size={18} aria-hidden="true" />Invite Link</button>
        </div>
        <p className="copy-status" role="status">{copyStatus}</p>
        {manualCopy && (
          <label className="field manual-copy">
            <span>Select and copy</span>
            <input readOnly value={manualCopy} onFocus={(event) => event.target.select()} onClick={(event) => event.currentTarget.select()} />
          </label>
        )}
      </section>
      <section className="surface lobby-players" aria-labelledby="players-title">
        <div className="section-line">
          <h2 id="players-title">Players</h2>
          <span>{s.players.length} / {s.capacity}</span>
        </div>
        <ul className="roster">
          {s.players.map((player) => (
            <li key={player.id}>
              <span className="avatar" aria-hidden="true">{[...player.nickname][0]?.toUpperCase()}</span>
              <span className="player-name">
                <strong>{player.nickname}{player.id === s.selfId && <span className="you"> (you)</span>}</strong>
                {player.id === s.hostId && <span className="host-tag">Host</span>}
              </span>
              <span className={`player-status ${player.connected ? 'present' : ''}`}>
                <span className="status-dot" aria-hidden="true" />{player.connected ? 'Connected' : 'Offline'}
              </span>
            </li>
          ))}
        </ul>
      </section>
      <Notice message={error} />
      <div className="lobby-actions">
        <p className="hint" role="status">{hint}</p>
        {host && <button className="button primary" disabled={!canStart} onClick={() => onAction({ type: 'start_game' })}>Start Game</button>}
        <button className="button text-button" disabled={busy} onClick={onLeave}>Leave</button>
      </div>
    </>
  )
}
