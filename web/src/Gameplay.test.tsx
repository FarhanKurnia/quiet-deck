// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { Gameplay, Hand } from './Gameplay'
import type { Snapshot } from './protocol'

afterEach(cleanup)

// jsdom has no dialog top layer. Browser tests cover native modal behavior.
Object.assign(HTMLDialogElement.prototype, {
  showModal(this: HTMLDialogElement) { this.open = true },
  close(this: HTMLDialogElement) { this.open = false },
})

const game: Snapshot = {
  code: 'ABCDEF', selfId: 'a', hostId: 'a', players: [
    { id: 'a', nickname: 'Alex', cardCount: 2, connected: true },
    { id: 'b', nickname: 'Blair', cardCount: 1, connected: true },
  ], capacity: 8, state: 'PLAYING', gameId: 'g', phaseId: 2, stateVersion: 4, ownHand: [34, 75],
  pileCount: 1, pileTop: 12, level: 2, maxLevel: 12, lives: 2, stars: 1, completedLevels: 1,
}

it('renders all cards but only sends the minimum when play is allowed', () => {
  const onPlay = vi.fn()
  const { rerender } = render(<Hand cards={[23, 34, 86]} canPlay onPlay={onPlay} />)
  const button = screen.getByRole('button', { name: 'Play 23' })
  expect(within(screen.getByRole('list', { name: 'Your private cards' })).getAllByRole('listitem')).toHaveLength(3)
  expect(screen.getAllByRole('button')).toHaveLength(1)
  fireEvent.click(button)
  expect(onPlay).toHaveBeenCalledExactlyOnceWith(23)
  rerender(<Hand cards={[23, 34, 86]} canPlay={false} onPlay={onPlay} />)
  expect(button).toBeDisabled()
})

it('shows public mistake details and keeps the existing pile visible during connection loss', () => {
  const onAction = vi.fn(() => true)
  render(<Gameplay snapshot={{ ...game, state: 'CONNECTION_PAUSED', lastOutcome: { kind: 'MISTAKE', playedCard: 12, discarded: [8, 9] } }}
    online busy={false} error="" onAction={onAction} />)
  const dialog = screen.getByRole('dialog', { name: 'Connection lost' })
  expect(dialog).toHaveTextContent('−1 Life')
  expect(within(dialog).getByRole('list', { name: 'Discarded cards' })).toHaveTextContent('89')
  expect(within(screen.getByRole('region', { name: 'Shared pile' })).getByText('12')).toBeVisible()
  expect(screen.getByRole('button', { name: 'Play 34' })).toBeDisabled()
  expect(screen.queryByRole('button', { name: 'Use Sync Token' })).not.toBeInTheDocument()
})
