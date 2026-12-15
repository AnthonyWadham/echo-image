import type { Received } from '../../engine/net/plain'
import type { Payloads } from '../../generated/shard.gen'

/** interact.Body and interact.Echo: the kinds of row. */
export const BodyKind = 2n
export const EchoKind = 4n

/**
 * history.TargetSync: pkg/history/target_sync_event.go, as world gen writes it. Screens draw every Body
 * and Echo from its rows, and your predictor places them by it.
 */
export type TargetSync = Received<Payloads['shard.history_TargetSync']>
/** history.TargetState: a recorded thing's row this tick, the record the server's shots meet it by. */
export type TargetState = TargetSync['Targets'][number]
