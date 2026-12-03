import { StrictMode, useCallback, useEffect, useRef, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { Shell } from './components'
import { Gameplay, Result } from './Gameplay'
import { Home } from './Home'
import { Lobby } from './Lobby'
import { isRoomCode, normalizeCode } from './protocol'
import type { Action } from './protocol'
import { initialRoomState, RoomClient } from './roomClient'
import './styles.css'

function currentRoom() {
  const code = /^\/room\/([A-Z2-9]{6})\/?$/.exec(window.location.pathname)?.[1]
  return code && isRoomCode(code) ? code : ''
}

function Room({ code, onExit }: { code: string; onExit: (message: string) => void }) {
  const [room, setRoom] = useState(initialRoomState)
  const client = useRef<RoomClient | null>(null)
  useEffect(() => {
    const connection = new RoomClient(code, setRoom, onExit)
    client.current = connection
    return () => {
      connection.stop()
      client.current = null
    }
  }, [code, onExit])

  const online = room.status === 'connected'
  const snapshot = room.snapshot
  const onAction = (action: Action) => client.current?.send(action) ?? false
  function leave() {
    if (!onAction({ type: 'leave_room' })) onExit('')
  }
  const props = snapshot ? { snapshot, online, busy: room.pending !== null, error: room.error, onAction } : null

  return (
    <Shell room={code} connected={online}>
      {!props ? (
        <section className="surface waiting-panel" role="status">
          <h1>{room.status === 'reconnecting' ? 'Reconnecting to your room…' : 'Connecting to your room…'}</h1>
          <button className="button text-button" onClick={leave}>Back to Home</button>
        </section>
      ) : props.snapshot.state === 'WAITING' ? (
        <Lobby {...props} onLeave={leave} />
      ) : ['VICTORY', 'GAME_OVER', 'GAME_ABORTED'].includes(props.snapshot.state) ? (
        <Result {...props} onLeave={leave} />
      ) : <Gameplay {...props} />}
    </Shell>
  )
}

function App() {
  const [room, setRoom] = useState(currentRoom)
  const [notice, setNotice] = useState('')
  const exit = useCallback((message: string) => {
    window.history.replaceState(null, '', '/')
    setNotice(message)
    setRoom('')
  }, [])

  function enter(code: string) {
    window.history.replaceState(null, '', `/room/${code}`)
    setNotice('')
    setRoom(code)
  }

  if (room) return <Room key={room} code={room} onExit={exit} />
  const inviteCode = normalizeCode(new URLSearchParams(window.location.search).get('room') ?? '')
  return <Shell><Home inviteCode={isRoomCode(inviteCode) ? inviteCode : ''} notice={notice} onJoin={enter} /></Shell>
}

createRoot(document.getElementById('root')!).render(<StrictMode><App /></StrictMode>)
