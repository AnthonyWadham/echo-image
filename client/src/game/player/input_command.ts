import type { Plain } from '../../engine/net/plain'
import type { Payloads } from '../../generated/shard.gen'

/** player.Input: shards/game/internal/player/input_command.go, as world gen writes it. */
export type Input = Plain<Payloads['shard.player_Input']>
/** component.InputFrame: move, aim, buttons (bit N casts kit slot N) and the render tick on screen. */
export type InputFrame = Input['Frames'][number]
