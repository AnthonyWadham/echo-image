import type { Received } from '../../engine/net/plain'
import type { Payloads } from '../../generated/shard.gen'

/** echo.EchoSync: shards/game/internal/echo/echo_sync_event.go, as world gen writes it. */
export type EchoSync = Received<Payloads['shard.echo_EchoSync']>
/**
 * echo.EchoState: what an Echo's row in target_sync lacks. Its row has its owner, team, spot, size, tags
 * and when it died in the tick; HP is 0 the tick it dies, when it's sent once more.
 */
export type EchoState = EchoSync['Echoes'][number]
