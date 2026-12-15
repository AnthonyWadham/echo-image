/** A session the generated connect opened: closed settles when it ends for good. */
export interface Session {
  readonly closed: Promise<Error | undefined>
}

/** Where a ShardLink is. */
export type LinkStatus =
  /** No session yet. After a failed try (error), it tries again. */
  | { readonly state: 'connecting'; readonly error?: string }
  | { readonly state: 'connected' }
  /** The SDK is resuming the session. */
  | { readonly state: 'reconnecting' }
  /** The session ended: another tab took the player, or the shard stayed away. Reload to connect again. */
  | { readonly state: 'ended'; readonly error: string }

/** How a ShardLink opens its session. */
export interface LinkOptions<S> {
  /** Opens one session (the generated connect), passing it the SDK's status and frame calls. */
  open: (
    onStatus: (status: 'connected' | 'reconnecting') => void,
    onFrame: (tick: bigint, reset: boolean) => void,
  ) => Promise<S>
  /** Gets the session once it opens, before the status says connected: subscribe to events here. */
  subscribe: (shard: S) => void
  /**
   * Called after a frame that ends the run (World's reset), once its events are handled: every entity is
   * gone and entity IDs start again, but ticks go on.
   */
  onRunReset?: () => void
  /** How long to wait after a failed try. Default 1 s. */
  retryMs?: number
}

/**
 * One session with a shard. It tries to open one until it does, then lets the SDK keep it. It never
 * opens a second: a session that ended may have been replaced by another tab of the same player,
 * which a new one would replace in turn.
 */
export class ShardLink<S extends Session> {
  #status: LinkStatus = { state: 'connecting' }
  #shard: S | undefined
  readonly #listeners: ((status: LinkStatus) => void)[] = []
  readonly #warned = new Set<string>()

  /** Starts opening. */
  constructor(options: LinkOptions<S>) {
    void this.#open(options)
  }

  get status(): LinkStatus {
    return this.#status
  }

  /** Calls listener with the status now and on every change. */
  onStatus(listener: (status: LinkStatus) => void): void {
    this.#listeners.push(listener)
    listener(this.#status)
  }

  /** Sends while connected, without waiting; otherwise drops it. A failure is only logged. */
  send(command: (shard: S) => Promise<void>): void {
    if (this.#status.state !== 'connected' || !this.#shard) return
    command(this.#shard).catch((error: unknown) => this.#warnOnce(error))
  }

  async #open({ open, subscribe, onRunReset, retryMs = 1000 }: LinkOptions<S>): Promise<void> {
    // The SDK says connected before connect resolves, when there is no session to send on yet.
    const onStatus = (status: 'connected' | 'reconnecting') => {
      if (this.#shard) this.#set({ state: status })
    }
    // Before connect resolves nothing is subscribed, so there is nothing to forget.
    const onFrame = (_tick: bigint, reset: boolean) => {
      if (reset && this.#shard) onRunReset?.()
    }
    for (;;) {
      try {
        this.#shard = await open(onStatus, onFrame)
        break
      } catch (error) {
        this.#set({ state: 'connecting', error: messageOf(error) })
        await new Promise((resolve) => setTimeout(resolve, retryMs))
      }
    }
    subscribe(this.#shard)
    this.#set({ state: 'connected' })
    const error = await this.#shard.closed
    this.#set({ state: 'ended', error: error ? messageOf(error) : 'Session closed' })
  }

  #set(status: LinkStatus): void {
    this.#status = status
    for (const listener of this.#listeners) listener(status)
  }

  // One warning per message, so a shard that's away doesn't flood the console.
  #warnOnce(error: unknown): void {
    const message = messageOf(error)
    if (this.#warned.has(message)) return
    this.#warned.add(message)
    console.warn(`Sending a command failed: ${message} (not logged again)`)
  }
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}
