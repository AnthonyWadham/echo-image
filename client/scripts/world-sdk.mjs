// Packs World's TypeScript SDK (@argus-labs/world) from the world-engine version go.mod pins into
// sdk/, and installs it (moon run client:world-sdk). Rerun it after moving the pin: scripts/check.sh
// fails while package.json names another version.
import { execFileSync } from 'node:child_process'
import { cpSync, mkdtempSync, readdirSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const client = fileURLToPath(new URL('../', import.meta.url))
const run = (cmd, args, cwd) =>
  execFileSync(cmd, args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim()

const [src, version] = run('go', ['list', '-m', '-f', '{{.Dir}} {{.Version}}', 'github.com/argus-labs/world-engine'], client).split(' ')
const tmp = mkdtempSync(join(tmpdir(), 'world-sdk-'))
try {
  // The SDK's build copies the protocol from ../../proto/gen/ts, so keep the repo's layout.
  cpSync(join(src, 'sdk/typescript'), join(tmp, 'sdk/typescript'), { recursive: true })
  cpSync(join(src, 'proto/gen/ts'), join(tmp, 'proto/gen/ts'), { recursive: true })
  run('chmod', ['-R', 'u+w', tmp]) // the module cache is read-only
  const sdk = join(tmp, 'sdk/typescript')
  run('npm', ['ci', '--no-audit', '--no-fund'], sdk)
  const packed = run('npm', ['pack', '--silent', '--pack-destination', tmp], sdk).split('\n').at(-1)
  for (const old of readdirSync(join(client, 'sdk'), { withFileTypes: true }))
    if (old.name.endsWith('.tgz')) rmSync(join(client, 'sdk', old.name))
  const name = `argus-labs-world-${version}.tgz`
  cpSync(join(tmp, packed), join(client, 'sdk', name))
  run('bun', ['add', `@argus-labs/world@file:./sdk/${name}`], client)
  console.log(`packed sdk/${name}`)
} finally {
  rmSync(tmp, { recursive: true, force: true })
}
