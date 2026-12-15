---
paths:
  - "client/**"
  - "shards/game/predictor/**"
  - "go.mod"
  - "sim.go"
---

# Client build and toolchain

- **The client needs Go too.** `bun run dev` and `bun run build` (in `client/`) first build
  `predictor.wasm` and copy that toolchain's `wasm_exec.js` (`client/scripts/predictor.mjs`, both
  gitignored). Vitest runs the same script as its global setup, so its tests never use a stale build.
  It stamps the wasm with the tree's sim version (see client sync), so after a Go or content change
  that reaches the shard, restart `bun run dev` too.
- **World's TypeScript SDK** (`@argus-labs/world`) has no npm release: `client/scripts/world-sdk.mjs`
  (`moon run client:world-sdk`) packs it from the world-engine version go.mod pins into `client/sdk/`
  and installs it. Rerun it in the commit that moves the pin; `scripts/check.sh` fails while
  `package.json` names another version.
- **`world gen` writes the client's half of the wire,** `client/src/generated/shard.gen.ts`
  (`[clients]` in `world.toml`): `connect` and `Payloads`, every message's type. Each sync's type is
  its payload as `Received` (`engine/net/plain.ts`: no `To`, `$typeName` or `$unknown`), so a field
  added in Go reaches the client with the next `world gen`. A shard leaves out a nested message at its
  zero value, so the event's reader fills it (`bodySync` fills `InputHealth`).
- **The client reaches the shard through Vite.** The SDK opens its session on the page's origin, and
  `vite.config.ts` passes `/worldengine.world.v2.SessionService/` to the shard's player address:
  `WORLD_LISTEN`, which `world dev --listen` reads too, default `127.0.0.1:5000`.
- **One session per page** (`engine/net/shard_link.ts`, `ShardLink`). It tries to open one every
  second until one opens, and the SDK resumes it after a drop. Once it ends (another tab took the
  player, or the shard stayed away past the SDK's retries), the HUD says to reload: a second session
  would take the player back from the tab that took it.
- **Toolchain:** go.mod's go line (1.27.4) is the Go the shard's Docker build runs (the world CLI's
  golang image), and `SimVersion` hashes the release. `predictor.mjs` builds with exactly that Go
  (`GOTOOLCHAIN`), whatever is installed. Bump it with the CLI's image.
- **Client pairing.** The Unity client (`/mnt/z/Echo`) still uses `dev.world.sdk` v0.6.0 and its
  generated protobuf C#, made for Cardinal. It needs World's session protocol and `world gen`'s
  schema before it can talk to this shard again.
