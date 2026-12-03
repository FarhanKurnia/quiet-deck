import { useState } from 'react'
import type { FormEvent } from 'react'
import { Notice } from './components'
import { errorMessage, isRoomCode, normalizeCode } from './protocol'

export function Home({ inviteCode, notice, onJoin }: {
  inviteCode: string
  notice: string
  onJoin: (code: string) => void
}) {
  const [mode, setMode] = useState<'create' | 'join'>(inviteCode ? 'join' : 'create')
  const [nickname, setNickname] = useState('')
  const [code, setCode] = useState(inviteCode)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const creating = mode === 'create'

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    const name = nickname.trim()
    const roomCode = normalizeCode(code)
    if ([...name].length < 2 || [...name].length > 20) {
      setError('Enter a nickname with 2–20 characters.')
      return
    }
    if (!creating && !isRoomCode(roomCode)) {
      setError('Enter the six-character room code.')
      return
    }
    setError('')
    setBusy(true)
    try {
      const response = await fetch(creating ? '/api/rooms' : `/api/rooms/${roomCode}/join`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ nickname: name }),
      })
      const result = await response.json()
      if (!response.ok) {
        setError(errorMessage(result.code))
      } else if (isRoomCode(result.roomCode)) {
        onJoin(result.roomCode)
      } else {
        setError('Room information could not be loaded. Try again.')
      }
    } catch {
      setError('Could not reach the server. Check your connection and try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <section className="home-intro" aria-labelledby="home-title">
        <div className="deck-figure" aria-hidden="true">
          <span className="deck-orbit" />
          <span className="figure-card figure-back" />
          <span className="figure-card figure-middle"><span>✧</span></span>
          <span className="figure-card figure-front"><span>✦</span></span>
        </div>
        <h1 id="home-title">Quiet Deck</h1>
        <p>A cooperative card game for 2–8 friends at the same table.</p>
      </section>
      <section className="surface home-panel" aria-label="Set up a room">
        <div className="mode-switch" role="group" aria-label="Room setup">
          <button type="button" aria-pressed={creating} disabled={busy} onClick={() => { setMode('create'); setError('') }}>Create Room</button>
          <button type="button" aria-pressed={!creating} disabled={busy} onClick={() => { setMode('join'); setError('') }}>Join Room</button>
        </div>
        <form className="setup-form" onSubmit={submit} noValidate>
          <label className="field" htmlFor="nickname">
            <span>Nickname</span>
            <input id="nickname" autoComplete="nickname" placeholder="Your name" value={nickname} disabled={busy}
              onChange={(event) => setNickname(event.target.value)} required />
          </label>
          {!creating && (
            <label className="field" htmlFor="invite-code">
              <span>Room code</span>
              <input id="invite-code" className="code-field" maxLength={6} autoCapitalize="characters" autoComplete="off"
                spellCheck={false} placeholder="6 characters" value={code} disabled={busy}
                onChange={(event) => setCode(normalizeCode(event.target.value))} required />
            </label>
          )}
          <Notice message={error || notice} />
          <button className="button primary" type="submit" disabled={busy}>
            {busy ? (creating ? 'Creating…' : 'Joining…') : creating ? 'Create Room' : 'Join Room'}
          </button>
        </form>
      </section>
    </>
  )
}
