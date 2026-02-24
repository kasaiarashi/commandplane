import * as fs from 'fs'
import * as path from 'path'
import * as os from 'os'

const CONFIG_DIR = path.join(os.homedir(), '.commandplane')
const CONFIG_FILE = path.join(CONFIG_DIR, 'config.json')

interface CLIConfig {
  apiUrl: string
  token: string
}

export function getConfig(): Partial<CLIConfig> {
  try {
    if (!fs.existsSync(CONFIG_FILE)) return {}
    const data = fs.readFileSync(CONFIG_FILE, 'utf-8')
    return JSON.parse(data)
  } catch {
    return {}
  }
}

export function saveConfig(config: Partial<CLIConfig>): void {
  if (!fs.existsSync(CONFIG_DIR)) {
    fs.mkdirSync(CONFIG_DIR, { recursive: true })
  }
  const existing = getConfig()
  fs.writeFileSync(CONFIG_FILE, JSON.stringify({ ...existing, ...config }, null, 2))
}

export function getToken(): string | undefined {
  return getConfig().token
}

export function getApiUrl(): string {
  return getConfig().apiUrl || 'http://localhost:8080'
}

export interface ProjectConfig {
  project: string
  name: string
  apiUrl?: string
}

export function readProjectConfig(filePath: string = 'commandplane.json'): ProjectConfig {
  const fullPath = path.resolve(filePath)
  if (!fs.existsSync(fullPath)) {
    throw new Error(`commandplane.json not found. Run 'commandplane init' first.`)
  }
  const data = fs.readFileSync(fullPath, 'utf-8')
  return JSON.parse(data)
}

export function writeProjectConfig(config: ProjectConfig, filePath: string = 'commandplane.json'): void {
  fs.writeFileSync(filePath, JSON.stringify(config, null, 2))
}
