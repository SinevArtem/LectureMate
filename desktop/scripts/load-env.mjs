import fs from 'node:fs'

export function parseDotEnv(content) {
  const result = {}
  for (const rawLine of content.split(/\r?\n/)) {
    const line = rawLine.trim()
    if (!line || line.startsWith('#')) continue
    const match = line.match(/^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$/)
    if (!match) continue
    const [, key, rawValue] = match
    let value = rawValue.trim()
    const quoted = (value.startsWith('"') && value.endsWith('"')) || (value.startsWith("'") && value.endsWith("'"))
    if (quoted && value.length >= 2) {
      value = value.slice(1, -1)
    } else {
      value = value.replace(/\s+#.*$/, '').trim()
    }
    result[key] = value
  }
  return result
}

export function loadEnvFiles(files, env = process.env) {
  for (const file of files) {
    if (!fs.existsSync(file)) continue
    const parsed = parseDotEnv(fs.readFileSync(file, 'utf8'))
    for (const [key, value] of Object.entries(parsed)) {
      if (env[key] === undefined) env[key] = value
    }
  }
  return env
}
