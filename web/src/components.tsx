import { CircleAlert, Heart, Star, Wifi, WifiOff } from 'lucide-react'
import type { ReactNode } from 'react'
import type { Outcome } from './protocol'

export function Shell({ children, room, connected }: { children: ReactNode; room?: string; connected?: boolean }) {
  return (
    <div className="shell">
      <header className="masthead">
        <div className="brand">
          <span className="brand-mark" aria-hidden="true"><span>✦</span></span>
          <span>Quiet Deck</span>
        </div>
        {room && (
          <div className="room-indicator">
            <span className="room-tag">{room}</span>
            <span className={connected ? 'connection online' : 'connection'}>
              {connected ? <Wifi size={15} aria-hidden="true" /> : <WifiOff size={15} aria-hidden="true" />}
              <span>{connected ? 'Connected' : 'Connecting'}</span>
            </span>
          </div>
        )}
      </header>
      <main className={room ? 'content room-content' : 'content home-content'}>{children}</main>
    </div>
  )
}

export function Notice({ message }: { message: string }) {
  if (!message) return null
  return <p className="notice" role="alert"><CircleAlert size={18} aria-hidden="true" />{message}</p>
}

export function Resources({ lives, stars }: { lives: number; stars: number }) {
  return (
    <div className="resources">
      <div className="resource lives"><Heart size={17} aria-hidden="true" fill="currentColor" /> <strong>{lives}</strong> <span>Lives</span></div>
      <div className="resource stars"><Star size={17} aria-hidden="true" fill="currentColor" /> <strong>{stars}</strong> <span>Stars</span></div>
    </div>
  )
}

export function Reward({ reward }: { reward?: Outcome['reward'] }) {
  if (!reward) return null
  const isLife = reward.kind === 'LIFE'
  const label = isLife ? 'life' : 'star'
  const Icon = isLife ? Heart : Star
  return (
    <p className={`reward ${isLife ? 'life-reward' : 'star-reward'}`}>
      <Icon size={16} aria-hidden="true" />
      {reward.added ? `+${reward.added} ${label}` : isLife ? 'Lives already at maximum' : 'Stars already at maximum'}
    </p>
  )
}
