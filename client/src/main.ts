import { Controls } from './engine/input/controls'
import { ShardLink } from './engine/net/shard_link'
import { Stage } from './engine/render/stage'
import { Timelines } from './engine/sync/timeline'
import { cooldowns } from './game/ability/cooldown'
import type { Cooldown } from './game/ability/cooldown'
import { MapView } from './game/arena/map_view'
import type { EchoState } from './game/echo/echo_sync_event'
import { newEchoViews } from './game/echo/echo_view'
import { bodySync } from './game/player/body_sync_event'
import { newBodyViews } from './game/player/body_view'
import type { Input } from './game/player/input_command'
import { newSession } from './game/player/input_stream'
import { LocalPlayer } from './game/player/local_player'
import { loadPredictor } from './game/player/predictor'
import type { ProjectileState } from './game/projectile/projectile_sync_event'
import { newProjectileViews } from './game/projectile/projectile_view'
import { showHome } from './game/ui/home'
import { Hud } from './game/ui/hud'
import { connect } from './generated/shard.gen'

// The DEV-auth player. With none in the URL, the home screen picks one; a second tab with another
// ID takes the other Body.
const playerId = new URLSearchParams(location.search).get('player')
if (playerId) void play(playerId)
else showHome(document.body)

async function play(playerId: string): Promise<void> {
  const hudElement = document.getElementById('hud')
  if (!hudElement) throw new Error('index.html has no #hud')
  // The predictor runs from the first frame, so load it before connecting.
  const predictor = await loadPredictor().catch((error: unknown) => {
    hudElement.textContent = `Loading the predictor failed: ${String(error)}. Reload to retry.`
    throw error
  })

  // One timeline per sync event. They start over together.
  const timelines = new Timelines(predictor.interpolationSeconds)
  const player = new LocalPlayer(timelines, newSession(), predictor)
  const echoes = timelines.create<EchoState[]>()
  const abilities = timelines.create<Cooldown[]>()
  const shots = timelines.create<ProjectileState[]>()

  const stage = new Stage(document.body)
  const map = new MapView(stage.scene, (id) => predictor.shapes(id))
  const bodyViews = newBodyViews(stage.scene, player)
  const echoViews = newEchoViews(stage.scene, echoes, player)
  // Shots draw last, so one that ended on a Body or Echo ends where this frame draws it.
  const targetAt = (id: bigint) => bodyViews.at(id) ?? echoViews.at(id)
  const views = [bodyViews, echoViews, newProjectileViews(stage, shots, player, targetAt)]
  const controls = new Controls(stage.canvas)
  const hud = new Hud(hudElement, playerId, { player, echoes, abilities })

  const sendJoin = (join: Input | undefined) => {
    if (join) link.send(({ commands }) => commands.player_Input(join))
  }
  // As this player, through Vite's proxy to the shard (vite.config.ts). The SDK resumes a session
  // that drops; one that ends, the HUD says to reload.
  const link = new ShardLink({
    open: (onStatus, onFrame) => connect({ devPlayer: playerId, reconnect: true, onStatus, onFrame }),
    subscribe: ({ events }) => {
      events.player_BodySync((m) => {
        const s = bodySync(m)
        if (s) player.onBodySync(s)
      })
      events.echo_EchoSync((s) => timelines.add(echoes, s.Tick, s.Echoes))
      events.ability_AbilitySync((s) => timelines.add(abilities, s.Tick, cooldowns(s)))
      events.projectile_ProjectileSync((s) => timelines.add(shots, s.Tick, s.Projectiles))
      events.history_TargetSync((s) => player.onTargetSync(s))
    },
    onRunReset: () => sendJoin(player.onRunReset(controls.move)),
  })
  link.onStatus((status) => sendJoin(player.setConnected(status.state === 'connected', controls.move)))

  let last: number | undefined
  let drawn: number | undefined // the render tick on screen, which this frame's inputs were made seeing
  function frame(now: number): void {
    requestAnimationFrame(frame)
    const dt = last === undefined ? 0 : (now - last) / 1000
    last = now
    const pointer = controls.pointer
    const held = {
      move: controls.move,
      ground: pointer && stage.groundPoint(pointer),
      takeButtons: () => controls.takeButtons(),
      view: drawn,
    }
    for (const input of player.inputsToSend(dt, held)) link.send(({ commands }) => commands.player_Input(input))
    drawn = timelines.renderTick(dt, player.tickSeconds)
    for (const view of views) view.draw(drawn)
    map.show(player.mapID)
    const at = player.drawn
    if (at && map.bounds) stage.follow(at, map.bounds)
    stage.render()
    hud.draw(link.status)
  }
  requestAnimationFrame(frame)
}
