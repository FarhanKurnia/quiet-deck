import { expect, test } from '@playwright/test'
import type { Browser, Page } from '@playwright/test'
import type { Snapshot } from '../src/protocol'

const newPlayer = async (browser: Browser, width = 375) => {
  const context = await browser.newContext({ baseURL: 'http://127.0.0.1:4173', viewport: { width, height: 812 } })
  return context.newPage()
}
const cardList = (page: Page) => page.getByRole('list', { name: 'Your private cards' })
const playButton = (page: Page) => page.getByRole('button', { name: /^Play \d+$/ })
const pile = (page: Page) => page.locator('.pile')

async function createTable(host: Page) {
  await host.goto('/')
  await host.getByLabel('Nickname').fill('Alex')
  await expect(host.getByRole('radio')).toHaveCount(0)
  await host.getByRole('button', { name: 'Create Room' }).last().click()
  await expect(host.getByRole('button', { name: 'Start Game' })).toBeDisabled()
  return (await host.getByTestId('room-code').textContent())!
}

async function joinTable(page: Page, code: string, nickname: string) {
  await page.goto(`/?room=${code.toLowerCase()}`)
  await expect(page.getByLabel('Room code')).toHaveValue(code)
  await page.getByLabel('Nickname').fill(nickname)
  await page.getByRole('button', { name: 'Join Room' }).last().click()
  await expect(page.getByTestId('room-code')).toHaveText(code)
}

async function start(host: Page, pages: Page[]) {
  await expect(host.getByText(`${pages.length} / 8`, { exact: true })).toBeVisible()
  await host.getByRole('button', { name: 'Start Game' }).click()
  await Promise.all(pages.map(async (page) => {
    await expect(page.getByRole('dialog', { name: 'Get ready' })).toBeInViewport()
    await expect(page.locator('[data-card]')).toHaveCount(0)
    if (page !== host) await expect(page.getByRole('button', { name: 'Start Round' })).toHaveCount(0)
  }))
  const startRound = host.getByRole('button', { name: 'Start Round' })
  await expect(startRound).toBeInViewport()
  await startRound.click()
  await Promise.all(pages.map((page) => expect(playButton(page)).toBeEnabled()))
}

async function playHigher(a: Page, b: Page) {
  const aCard = Number(await playButton(a).getAttribute('data-card'))
  const bCard = Number(await playButton(b).getAttribute('data-card'))
  await playButton(aCard > bCard ? a : b).click()
  return { lower: Math.min(aCard, bCard), higher: Math.max(aCard, bCard) }
}

test('two players pause, reconnect, use a sync token, lose, and play again', async ({ browser }) => {
  const a = await newPlayer(browser, 375)
  const b = await newPlayer(browser, 320)
  try {
    const code = await createTable(a)
    await joinTable(b, code, 'Blair')
    await start(a, [a, b])
    const aCard = (await playButton(a).getAttribute('data-card'))!
    const bCard = (await playButton(b).getAttribute('data-card'))!
    expect(aCard).not.toBe(bCard)
    await expect(cardList(a).locator(`[data-card="${bCard}"]`)).toHaveCount(0)
    await expect(b.getByRole('button', { name: 'Use Sync Token' })).toHaveCount(0)

    await b.getByRole('button', { name: 'Pause', exact: true }).click()
    await expect(a.getByRole('dialog', { name: 'Paused' })).toBeVisible()
    await expect(b.locator('.hand-card.minimum')).toBeDisabled()
    await a.getByRole('button', { name: 'Resume' }).click()

    await expect(playButton(b)).toBeEnabled()
    // Close the real room socket while keeping the browser connected to Vite.
    await b.context().setOffline(true)
    await expect(a.getByRole('heading', { name: 'Connection lost' })).toBeVisible()
    await expect(a.locator('.hand-card.minimum')).toBeDisabled()
    await b.context().setOffline(false)
    await expect(a.getByRole('button', { name: 'Resume' })).toBeEnabled()
    await b.reload()
    await expect(b.locator('.hand-card.minimum')).toHaveAttribute('data-card', bCard)
    await expect(b.locator('.hand-card.minimum')).toBeDisabled()
    await a.getByRole('button', { name: 'Resume' }).click()
    await expect(playButton(b)).toBeEnabled()

    const firstPlay = await playHigher(a, b)
    const summary = a.getByRole('dialog', { name: 'Level complete' })
    await expect(summary).toContainText('−1 Life')
    await expect(summary.getByRole('list', { name: 'Discarded cards' })).toHaveText(String(firstPlay.lower))
    await expect(pile(b)).toContainText(String(firstPlay.higher))
    await expect(a.getByRole('dialog', { name: 'Get ready' })).toBeVisible()
    await expect(b.getByRole('dialog', { name: 'Get ready' })).toBeVisible()
    await expect(b.locator('[data-card]')).toHaveCount(0)
    await a.getByRole('button', { name: 'Start Round' }).click()
    await expect(playButton(b)).toBeEnabled()

    await a.getByRole('button', { name: 'Use Sync Token' }).click()
    await expect(a.getByRole('dialog', { name: 'Use a sync token?' })).toBeVisible()
    await a.getByRole('button', { name: 'Cancel' }).click()
    await expect(playButton(a)).toBeEnabled()
    await expect(cardList(a).getByRole('listitem')).toHaveCount(2)
    await a.getByRole('button', { name: 'Use Sync Token' }).click()
    await a.getByRole('button', { name: 'Confirm' }).click()
    const tokenOverlay = b.getByRole('dialog', { name: 'Sync token used' })
    await expect(tokenOverlay).toContainText('−1 Sync Token')
    await expect(tokenOverlay.getByRole('listitem')).toHaveCount(2)
    await expect(a.locator('[data-card]')).toHaveCount(1)
    await expect(b.locator('[data-card]')).toHaveCount(1)
    await expect(pile(b)).toContainText('Empty')
    await a.getByRole('button', { name: 'Resume' }).click()
    await expect(playButton(b)).toBeEnabled()
    await playHigher(a, b)
    await expect(a.getByRole('heading', { name: 'Game Over' })).toBeVisible()
    await expect(b.getByRole('heading', { name: 'Game Over' })).toBeVisible()
    await expect(b.getByRole('list', { name: 'Discarded cards' })).toHaveCount(1)

    await a.getByRole('button', { name: 'Play Again' }).click()
    await expect(b.getByTestId('room-code')).toHaveText(code)
    await start(a, [a, b])
  } finally {
    await Promise.all([a.context().close(), b.context().close()])
  }
})

for (const count of [3, 4, 5, 8]) {
  test(`${count} players see the same pile and advance after a sync token`, async ({ browser }) => {
    const pages = await Promise.all(Array.from({ length: count }, () => newPlayer(browser, 320)))
    try {
      const [host, ...others] = pages
      const code = await createTable(host)
      await Promise.all(others.map((page, index) => joinTable(page, code, `Player ${index + 2}`)))
      if (count === 8) {
        const ninth = await newPlayer(browser, 320)
        try {
          await ninth.goto(`/?room=${code}`)
          await ninth.getByLabel('Nickname').fill('Ninth')
          await ninth.getByRole('button', { name: 'Join Room' }).last().click()
          await expect(ninth.getByRole('alert')).toHaveText('This room is full.')
        } finally {
          await ninth.context().close()
        }
      }
      await start(host, pages)
      const hands = await Promise.all(pages.map(async (page) => ({ page, card: Number(await playButton(page).getAttribute('data-card')) })))
      const lowest = hands.reduce((previous, current) => current.card < previous.card ? current : previous)
      await playButton(lowest.page).click()
      await Promise.all(pages.map(async (page) => {
        await expect(pile(page)).toContainText(String(lowest.card))
        await expect(pile(page)).toContainText('1 card played')
      }))
      await host.getByRole('button', { name: 'Use Sync Token' }).click()
      await host.getByRole('button', { name: 'Confirm' }).click()
      await Promise.all(pages.map(async (page) => {
        await expect(page.getByRole('dialog', { name: 'Get ready' })).toBeVisible()
        await expect(page.locator('[data-card]')).toHaveCount(0)
      }))
      await host.getByRole('button', { name: 'Start Round' }).click()
      await Promise.all(pages.map((page) => expect(cardList(page).getByRole('listitem')).toHaveCount(2)))
    } finally {
      await Promise.all(pages.map((page) => page.context().close()))
    }
  })
}

test('dead sessions and invalid room codes recover through Home', async ({ page }) => {
  await page.goto('/room/ABCDEF')
  await expect(page.getByRole('alert')).toContainText('Your room session has ended')
  await page.getByRole('button', { name: 'Join Room' }).first().click()
  await page.getByLabel('Nickname').fill('Alex')
  await page.getByLabel('Room code').fill('ZZZZZZ')
  await page.getByRole('button', { name: 'Join Room' }).last().click()
  await expect(page.getByRole('alert')).toContainText('Room not found')
})

test('twelve cards and seven other players fit at 320, 375, 430 and desktop widths with keyboard and reduced motion', async ({ page, browserName }) => {
  const fixture: Snapshot = {
    code: 'ABCDEF', selfId: 'a', hostId: 'a', gameId: 'g', phaseId: 24, stateVersion: 24,
    capacity: 8, players: [
      { id: 'a', nickname: 'Alex', cardCount: 12, connected: true },
      ...Array.from({ length: 7 }, (_, index) => ({
        id: String(index + 2), nickname: `Player${index + 2}ABCDEFGHIJKLM`, cardCount: 12, connected: true,
      })),
    ],
    state: 'PLAYING', level: 12, maxLevel: 12, lives: 5, stars: 1, completedLevels: 11,
    pileTop: 1, pileCount: 1, ownHand: [8, 19, 31, 40, 43, 52, 59, 62, 67, 79, 96, 100],
  }
  await page.emulateMedia({ reducedMotion: 'reduce' })
  // A browser-only fixture exercises the largest hand without a production debug endpoint.
  await page.routeWebSocket('**/ws/ABCDEF', (socket) => {
    socket.send(JSON.stringify({ type: 'snapshot', snapshot: fixture }))
  })
  await page.goto('/room/ABCDEF')
  await expect(cardList(page).getByRole('listitem')).toHaveCount(12)
  await expect(page.getByRole('list', { name: 'Other players' }).getByRole('listitem')).toHaveCount(7)
  for (const width of [320, 375, 430, 1280]) {
    await page.setViewportSize({ width, height: 812 })
    const dimensions = await page.evaluate(() => {
      const viewport = document.documentElement.clientWidth
      return {
        document: document.documentElement.scrollWidth,
        viewport,
        overflow: [...document.querySelectorAll('main *')].filter((element) => element.getBoundingClientRect().right > viewport + 1)
          .map((element) => [element.tagName, element.getAttribute('class'), Math.round(element.getBoundingClientRect().right)]),
      }
    })
    expect(dimensions.document, JSON.stringify(dimensions.overflow)).toBe(dimensions.viewport)
    const card = await playButton(page).boundingBox()
    expect(card?.width).toBeGreaterThanOrEqual(44)
    expect(card?.height).toBeGreaterThanOrEqual(44)
  }
  await page.keyboard.press(browserName === 'webkit' ? 'Alt+Tab' : 'Tab')
  await expect(playButton(page)).toBeFocused()
  const duration = await page.locator('.pile-face').evaluate((element) => getComputedStyle(element).animationDuration)
  expect(parseFloat(duration)).toBeLessThan(0.1)
})

test('long mistake overlay scrolls on a small phone while keeping Resume visible', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 480 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  const fixture: Snapshot = {
    code: 'ABCDEF', selfId: 'a', hostId: 'a', gameId: 'g', phaseId: 25, stateVersion: 25,
    capacity: 8, players: [{ id: 'a', nickname: 'Alex', cardCount: 11, connected: true }],
    state: 'PAUSED', level: 12, maxLevel: 12, lives: 4, stars: 1, completedLevels: 11,
    pileTop: 85, pileCount: 1, ownHand: Array.from({ length: 11 }, (_, i) => i + 86),
    lastOutcome: { kind: 'MISTAKE', playedCard: 85, discarded: Array.from({ length: 84 }, (_, i) => i + 1) },
  }
  await page.routeWebSocket('**/ws/ABCDEF', (socket) => {
    socket.send(JSON.stringify({ type: 'snapshot', snapshot: fixture }))
  })
  await page.goto('/room/ABCDEF')
  const modal = page.getByRole('dialog', { name: 'Mistake' })
  await expect(modal).toBeVisible()
  await expect(modal).toContainText('−1 Life')
  await expect(modal.getByRole('heading')).toBeFocused()
  await expect(modal.getByRole('button', { name: 'Resume' })).toBeInViewport({ ratio: 1 })
  await expect(modal.getByRole('listitem').last()).not.toBeInViewport()
  await modal.getByRole('listitem').last().scrollIntoViewIfNeeded()
  await expect(modal.getByRole('listitem').last()).toBeInViewport()
  await expect(modal.getByRole('button', { name: 'Resume' })).toBeInViewport({ ratio: 1 })
  await page.keyboard.press('Escape')
  await expect(modal).toBeVisible()
  expect(await modal.evaluate((element) => parseFloat(getComputedStyle(element).animationDuration))).toBeLessThan(.1)
})
