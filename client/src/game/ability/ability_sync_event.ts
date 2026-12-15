import type { Received } from '../../engine/net/plain'
import type { Payloads } from '../../generated/shard.gen'

/** ability.AbilitySync: shards/game/internal/ability/ability_sync_event.go, as world gen writes it. */
export type AbilitySync = Received<Payloads['shard.ability_AbilitySync']>
/** ability.AbilityState: one ally's kit slot. */
export type AbilityState = AbilitySync['Abilities'][number]
