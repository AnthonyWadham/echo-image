import { afterEach, expect, test, vi } from 'vitest'
import { ShardLink } from './shard_link'
import type { LinkStatus } from './shard_link'

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

/** A session as the generated connect gives it: sent holds what was sent, end ends it. */
function fakeShard() {
  let end: (error: Error | undefined) => void = () => {}
  const closed = new Promise<Error | undefined>((resolve) => (end = resolve))
  const sent: string[] = []
  const send = (what: string) => {
    sent.push(what)
    return Promise.resolve()
  }
  return { closed, end, sent, send }
}
type Shard = ReturnType<typeof fakeShard>

function watch(link: ShardLink<Shard>): LinkStatus[] {
  const seen: LinkStatus[] = []
  link.onStatus((s) => seen.push(s))
  return seen
}

test('tries again until a session opens, saying why each try failed', async () => {
  vi.useFakeTimers()
  const shard = fakeShard()
  let tries = 0
  const link = new ShardLink({
    open: () => (++tries < 3 ? Promise.reject(new Error(`try ${tries}`)) : Promise.resolve(shard)),
    subscribe: () => {},
  })
  const seen = watch(link)
  await vi.advanceTimersByTimeAsync(2000)
  expect(tries).toBe(3)
  expect(seen).toEqual([
    { state: 'connecting' },
    { state: 'connecting', error: 'try 1' },
    { state: 'connecting', error: 'try 2' },
    { state: 'connected' },
  ])
})

test('subscribes before it says connected, and the first send goes out on that call', async () => {
  const shard = fakeShard()
  const order: string[] = []
  const link = new ShardLink({
    open: (onStatus) => {
      onStatus('connected') // the SDK's, before connect resolves: there is no session to send on
      return Promise.resolve(shard)
    },
    subscribe: () => order.push('subscribe'),
  })
  link.onStatus((s) => {
    order.push(s.state)
    if (s.state === 'connected') link.send((sh) => sh.send('join'))
  })
  await vi.waitFor(() => expect(link.status.state).toBe('connected'))
  expect(order).toEqual(['connecting', 'subscribe', 'connected'])
  expect(shard.sent).toEqual(['join'])
})

test('sends only while connected', async () => {
  const shard = fakeShard()
  let sdk: (s: 'connected' | 'reconnecting') => void = () => {}
  const link = new ShardLink({
    open: (onStatus) => {
      sdk = onStatus
      return Promise.resolve(shard)
    },
    subscribe: () => {},
  })
  link.send((sh) => sh.send('too early'))
  await vi.waitFor(() => expect(link.status.state).toBe('connected'))
  link.send((sh) => sh.send('a'))
  sdk('reconnecting')
  link.send((sh) => sh.send('while away'))
  sdk('connected')
  link.send((sh) => sh.send('b'))
  shard.end(new Error('session superseded by a newer session for this identity'))
  await vi.waitFor(() => expect(link.status.state).toBe('ended'))
  link.send((sh) => sh.send('after'))
  expect(shard.sent).toEqual(['a', 'b'])
})

test('passes on each frame that ends the run once the session is open, and no other frame', async () => {
  const shard = fakeShard()
  let frame: (tick: bigint, reset: boolean) => void = () => {}
  let resets = 0
  const link = new ShardLink({
    open: (_, onFrame) => {
      frame = onFrame
      onFrame(1n, true) // before connect resolves: nothing is subscribed yet
      return Promise.resolve(shard)
    },
    subscribe: () => {},
    onRunReset: () => resets++,
  })
  await vi.waitFor(() => expect(link.status.state).toBe('connected'))
  expect(resets).toBe(0)
  frame(2n, false)
  expect(resets).toBe(0)
  frame(3n, true)
  frame(4n, false)
  expect(resets).toBe(1)
})

test('a session that ends stays ended, with its reason', async () => {
  vi.useFakeTimers()
  const shard = fakeShard()
  let tries = 0
  const link = new ShardLink({
    open: () => {
      tries++
      return Promise.resolve(shard)
    },
    subscribe: () => {},
  })
  const seen = watch(link)
  await vi.advanceTimersByTimeAsync(0)
  shard.end(new Error('session superseded by a newer session for this identity'))
  await vi.advanceTimersByTimeAsync(10_000)
  expect(tries).toBe(1) // another would take the player back from the tab that took it
  expect(seen.at(-1)).toEqual({ state: 'ended', error: 'session superseded by a newer session for this identity' })
})

test('warns once for each kind of failed send', async () => {
  const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
  const link = new ShardLink({ open: () => Promise.resolve(fakeShard()), subscribe: () => {} })
  await vi.waitFor(() => expect(link.status.state).toBe('connected'))
  for (const message of ['Waiting for earlier commands', 'Waiting for earlier commands', 'Rejected']) {
    link.send(() => Promise.reject(new Error(message)))
  }
  await vi.waitFor(() => expect(warn).toHaveBeenCalledTimes(2))
  expect(warn.mock.calls.map(([m]) => String(m))).toEqual([
    'Sending a command failed: Waiting for earlier commands (not logged again)',
    'Sending a command failed: Rejected (not logged again)',
  ])
})
