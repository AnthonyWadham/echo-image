import type { Received } from '../../engine/net/plain'
import type { Payloads } from '../../generated/shard.gen'

/** projectile.ProjectileSync: shards/game/internal/projectile/projectile_sync_event.go, as world gen writes it. */
export type ProjectileSync = Received<Payloads['shard.projectile_ProjectileSync']>
/**
 * projectile.ProjectileState. It flew this tick from PrevX, PrevY (its launch point on its first tick) to
 * X, Y, and Until is the part of the tick that took: 1 in flight, and for an Ended shot when it got
 * there. An Ended shot that met a Body or Echo (OnTarget) ends on Target, Offset from its center, where
 * each screen draws it (endOn). Your own predicted shots aren't sent to you: your predictor draws them.
 */
export type ProjectileState = ProjectileSync['Projectiles'][number]
