import { Command } from 'commander'
import * as readline from 'readline'
import { createApiClient } from '../lib/api'
import { saveConfig } from '../lib/config'

function prompt(question: string, isPassword = false): Promise<string> {
  return new Promise((resolve) => {
    const rl = readline.createInterface({
      input: process.stdin,
      output: process.stdout,
    })
    if (isPassword) {
      process.stdout.write(question)
      process.stdin.setRawMode(true)
      let password = ''
      process.stdin.on('data', (char) => {
        const c = char.toString()
        if (c === '\n' || c === '\r') {
          process.stdin.setRawMode(false)
          process.stdout.write('\n')
          rl.close()
          resolve(password)
        } else if (c === '\u0003') {
          process.exit()
        } else if (c === '\u007f') {
          password = password.slice(0, -1)
        } else {
          password += c
        }
      })
    } else {
      rl.question(question, (answer) => {
        rl.close()
        resolve(answer)
      })
    }
  })
}

export function loginCommand(): Command {
  const cmd = new Command('login')
  cmd
    .description('Login to CommandPlane')
    .option('--url <url>', 'API URL', 'http://localhost:8080')
    .option('--email <email>', 'Email address')
    .option('--password <password>', 'Password')
    .action(async (options) => {
      const apiUrl = options.url
      saveConfig({ apiUrl })

      const email = options.email || await prompt('Email: ')
      const password = options.password || await prompt('Password: ', true)

      const client = createApiClient()
      try {
        const res = await client.post('/api/auth/login', { email, password })
        saveConfig({ token: res.data.token, apiUrl })
        console.log(`\nLogged in as ${res.data.user.email}`)
      } catch (err: any) {
        console.error(`Login failed: ${err.message}`)
        process.exit(1)
      }
    })
  return cmd
}
