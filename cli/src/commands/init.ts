import { Command } from 'commander'
import * as readline from 'readline'
import * as fs from 'fs'
import { writeProjectConfig } from '../lib/config'

function prompt(question: string): Promise<string> {
  return new Promise((resolve) => {
    const rl = readline.createInterface({ input: process.stdin, output: process.stdout })
    rl.question(question, (answer) => { rl.close(); resolve(answer) })
  })
}

export function initCommand(): Command {
  const cmd = new Command('init')
  cmd
    .description('Initialize a CommandPlane project config file')
    .option('--project <id>', 'Project ID')
    .option('--name <name>', 'Service name')
    .action(async (options) => {
      if (fs.existsSync('commandplane.json')) {
        console.log('commandplane.json already exists.')
        return
      }

      const projectId = options.project || await prompt('Project ID: ')
      const name = options.name || await prompt('Service name: ')

      writeProjectConfig({ project: projectId, name })
      console.log('Created commandplane.json')
    })
  return cmd
}
