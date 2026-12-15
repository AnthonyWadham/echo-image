import type { Received } from '../../engine/net/plain'
import type { Payloads } from '../../generated/shard.gen'

/** player.BodySync: shards/game/internal/player/body_sync_event.go, as world gen writes it. */
export type BodySync = Received<Payloads['shard.player_BodySync']>
/** player.YouState: everything your predictor starts from. */
export type YouState = BodySync['You']
/** input.Health: what went wrong with your input stream. */
export type InputHealth = YouState['InputHealth']
/** player.ShotState: one of your shots in flight. Ability, Seq and Launch are its key. */
export type ShotState = YouState['Shots'][number]
/** player.BodyState: what a Body's row in target_sync lacks. */
export type BodyState = BodySync['Bodies'][number]
/** status.Shown: an effect kind as other screens see it. */
export type ShownEffect = BodyState['Effects'][number]

const noTrouble: InputHealth = { Coasts: 0, DroppedFrames: 0, OversizedInputs: 0, FlooredViews: 0 }

/**
 * The body_sync the client reads, from the wire's. A nested message the shard left at its zero value
 * doesn't come, so this fills your input stream's health, which is all zero while nothing goes wrong.
 * You always comes, since a body_sync goes only to a player with a Body: undefined without it.
 */
export function bodySync(m: Payloads['shard.player_BodySync']): BodySync | undefined {
  const you = m.You
  return you && { ...m, You: { ...you, InputHealth: you.InputHealth ?? noTrouble } }
}
