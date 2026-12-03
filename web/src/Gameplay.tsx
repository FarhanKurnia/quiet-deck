import { CircleAlert, Layers2, Pause, RefreshCw, Sparkles, WifiOff } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { Notice, Resources, Reward } from './components'
import type { Action, Outcome, Snapshot } from './protocol'

export function Hand({ cards, canPlay, onPlay }: {
  cards: number[]
  canPlay: boolean
  onPlay: (card: number) => void
}) {
  return (
    <section className="surface hand" aria-labelledby="hand-title">
      <div className="section-line">
        <h2 id="hand-title"><Layers2 size={17} aria-hidden="true" />Your hand</h2>
        <span>{cards.length} {cards.length === 1 ? 'card' : 'cards'}</span>
      </div>
      {cards.length > 0 ? (
        <>
          <ul className="hand-grid" aria-label="Your private cards">
            {cards.map((card, i) => (
              <li key={card}>
                {i === 0 ? (
                  <button type="button" className="hand-card minimum" aria-label={`Play ${card}`}
                    data-card={card} disabled={!canPlay} onClick={() => onPlay(card)}>
                    <span className="card-corner" aria-hidden="true">✦</span>{card}
                  </button>
                ) : <span className="hand-card" data-card={card}>{card}</span>}
              </li>
            ))}
          </ul>
          {canPlay && <p className="hint hand-hint">Tap your lowest card to play.</p>}
        </>
      ) : <p className="hint hand-empty">No cards left in your hand.</p>}
    </section>
  )
}

function Pile({ snapshot: s }: { snapshot: Snapshot }) {
  const empty = s.pileTop === null
  return (
    <section className="pile" aria-labelledby="pile-title">
      <div className="pile-orbit" aria-hidden="true" />
      <h2 id="pile-title" className="eyebrow">Shared pile</h2>
      <div className="pile-cards" aria-live="polite" aria-atomic="true">
        <span className="pile-layer layer-one" aria-hidden="true" />
        <span className="pile-layer layer-two" aria-hidden="true" />
        <div key={`${s.gameId}:${s.level}:${s.pileCount}`} className={`pile-face ${empty ? 'empty' : 'placed'}`}>
          {empty ? <><span aria-hidden="true">✧</span><small>Empty</small></> : s.pileTop}
        </div>
      </div>
      <p className="pile-count">{s.pileCount} {s.pileCount === 1 ? 'card' : 'cards'} played</p>
    </section>
  )
}

function OutcomeDetails({ outcome }: { outcome?: Outcome }) {
  if (!outcome || (outcome.kind !== 'MISTAKE' && outcome.kind !== 'STAR_USED')) return null
  const mistake = outcome.kind === 'MISTAKE'
  return (
    <div className="outcome-details">
      <p className={mistake ? 'outcome-loss life-loss' : 'outcome-loss sync-loss'}>
        {mistake ? '−1 Life' : '−1 Sync Token'}
      </p>
      {mistake && <p>Played <strong>{outcome.playedCard}</strong>.</p>}
      {!!outcome.discarded?.length && (
        <>
          <p>Discarded cards</p>
          <ul className="discarded-cards" aria-label="Discarded cards">
            {outcome.discarded.map((card) => <li key={card}>{card}</li>)}
          </ul>
        </>
      )}
    </div>
  )
}

function RoundOverlay({ snapshot: s, online, host, canContinue, error, onAction }: {
  snapshot: Snapshot
  online: boolean
  host: boolean
  canContinue: boolean
  error: string
  onAction: (action: Action) => boolean
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  const heading = useRef<HTMLHeadingElement>(null)
  useLayoutEffect(() => {
    const element = dialog.current
    if (!element) return
    element.showModal()
    heading.current?.focus({ preventScroll: true })
    return () => element.close()
  }, [])

  const preparing = s.state === 'PREPARING'
  const complete = s.state === 'LEVEL_CLEAR'
  const connectionPaused = !online || s.state === 'CONNECTION_PAUSED'
  const outcome = s.lastOutcome
  let title = 'Get ready'
  let description = host ? 'Focus together. Your cards appear when you start the round.' : 'Your cards appear when the host starts the round.'
  let Icon = Layers2
  if (connectionPaused) {
    title = 'Connection lost'
    description = online ? 'Waiting for everyone to reconnect.' : 'Reconnecting to the room…'
    Icon = WifiOff
  } else if (complete) {
    title = 'Level complete'
    description = 'Preparing the next level.'
    Icon = Sparkles
  } else if (s.state === 'PAUSED') {
    title = 'Paused'
    description = host ? 'Resume when everyone is ready.' : 'Waiting for the host to resume.'
    Icon = Pause
    if (outcome?.kind === 'MISTAKE') {
      title = 'Mistake'
      Icon = CircleAlert
    } else if (outcome?.kind === 'STAR_USED') {
      title = 'Sync token used'
      Icon = RefreshCw
    }
  }
  return (
    <dialog ref={dialog} className="surface round-dialog" aria-labelledby="round-title" aria-describedby="round-description"
      onCancel={(event) => event.preventDefault()}>
      <header>
        <span className="round-icon"><Icon size={21} aria-hidden="true" /></span>
        <h2 ref={heading} id="round-title" tabIndex={-1}>{title}</h2>
      </header>
      <div className="round-dialog-content" tabIndex={(outcome?.discarded?.length ?? 0) > 8 ? 0 : undefined}>
        <OutcomeDetails outcome={outcome} />
        <Reward reward={outcome?.reward} />
        <p id="round-description">{description}</p>
        <Notice message={error} />
      </div>
      {host && !complete && !connectionPaused && (
        <button className="button primary full-width" disabled={!canContinue}
          onClick={() => onAction({ type: preparing ? 'start_round' : 'resume_round' })}>
          {preparing ? 'Start Round' : 'Resume'}
        </button>
      )}
    </dialog>
  )
}

function SyncTokenControl({ enabled, onUse }: { enabled: boolean; onUse: () => void }) {
  const [open, setOpen] = useState(false)
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const element = dialog.current
    if (!open || !element) return
    element.showModal()
    return () => element.close()
  }, [open])

  return (
    <>
      <button className="button secondary sync-button" disabled={!enabled} onClick={() => setOpen(true)}>
        <RefreshCw size={17} aria-hidden="true" />Use Sync Token
      </button>
      {open && (
        <dialog ref={dialog} className="surface sync-dialog" aria-labelledby="sync-title" aria-describedby="sync-description"
          onCancel={(event) => { event.preventDefault(); setOpen(false) }}>
          <span className="dialog-sync" aria-hidden="true"><RefreshCw size={25} /></span>
          <h2 id="sync-title">Use a sync token?</h2>
          <p id="sync-description">Confirm that everyone at the table agrees. Each player with cards will discard their lowest card.</p>
          <div className="row-buttons">
            <button className="button secondary" onClick={() => setOpen(false)}>Cancel</button>
            <button className="button primary" disabled={!enabled} onClick={() => { setOpen(false); onUse() }}>Confirm</button>
          </div>
        </dialog>
      )}
    </>
  )
}

export function Gameplay({ snapshot: s, online, busy, error, onAction }: {
  snapshot: Snapshot
  online: boolean
  busy: boolean
  error: string
  onAction: (action: Action) => boolean
}) {
  const host = s.hostId === s.selfId
  const available = online && !busy
  const playing = s.state === 'PLAYING'
  const showOverlay = !online || !playing
  const everyoneConnected = s.players.every((player) => player.connected)
  const mayUseSyncToken = available && playing && s.stars > 0 && s.players.some((player) => player.cardCount > 0)
  return (
    <>
      <div className="game-top">
        <h1>Level {s.level}<span> / {s.maxLevel}</span></h1>
        <Resources lives={s.lives} syncTokens={s.stars} />
      </div>
      <Pile snapshot={s} />
      <ul className="table-players" aria-label="Other players">
        {s.players.filter((player) => player.id !== s.selfId).map((player) => (
          <li key={player.id}>
            <span title={player.nickname}>{player.nickname}</span>
            <strong>{player.cardCount}<span className="sr-only"> {player.cardCount === 1 ? 'card' : 'cards'}</span></strong>
            {!player.connected && <WifiOff size={15} aria-label="Offline" />}
          </li>
        ))}
      </ul>
      {s.state !== 'PREPARING' && (playing || s.state === 'PAUSED' || s.ownHand.length > 0) && (
        <Hand cards={s.ownHand} canPlay={available && playing} onPlay={(card) => onAction({ type: 'play_card', card })} />
      )}
      {!showOverlay && <Notice message={error} />}
      {!showOverlay && (
        <div className="row-buttons game-actions">
          {host && (
            <SyncTokenControl key={`${s.gameId}:${s.phaseId}:${online}`} enabled={mayUseSyncToken} onUse={() => onAction({ type: 'use_star' })} />
          )}
          <button className="button secondary" disabled={!available} onClick={() => onAction({ type: 'request_refocus' })}>
            <Pause size={17} aria-hidden="true" />Pause
          </button>
        </div>
      )}
      {showOverlay && (
        <RoundOverlay key={s.phaseId} snapshot={s} online={online} host={host} canContinue={available && everyoneConnected}
          error={error} onAction={onAction} />
      )}
    </>
  )
}

export function Result({ snapshot: s, online, busy, error, onAction, onLeave }: {
  snapshot: Snapshot
  online: boolean
  busy: boolean
  error: string
  onAction: (action: Action) => boolean
  onLeave: () => void
}) {
  const host = s.hostId === s.selfId
  const title = s.state === 'VICTORY' ? 'Victory' : s.state === 'GAME_OVER' ? 'Game Over' : 'Game Interrupted'
  return (
    <>
      <section className="surface result-panel" aria-labelledby="result-title">
        <div className="result-icon" aria-hidden="true">{s.state === 'VICTORY' ? <Sparkles size={32} /> : <Layers2 size={31} />}</div>
        <h1 id="result-title">{title}</h1>
        <p className="result-levels"><strong>{s.completedLevels} / {s.maxLevel}</strong> levels completed</p>
        <Resources lives={s.lives} syncTokens={s.stars} />
        <OutcomeDetails outcome={s.lastOutcome} />
        <Reward reward={s.lastOutcome?.reward} />
      </section>
      <Notice message={error} />
      <div className="lobby-actions">
        {host ? (
          <button className="button primary" disabled={!online || busy} onClick={() => onAction({ type: 'play_again' })}>Play Again</button>
        ) : <p className="hint" role="status">{online ? 'Waiting for the host.' : 'Reconnecting to the room…'}</p>}
        <button className="button secondary" disabled={busy} onClick={onLeave}>Back to Home</button>
      </div>
    </>
  )
}
