#!/usr/bin/env node

import { Command } from 'commander'
import { loginCommand } from './commands/login'
import { deployCommand } from './commands/deploy'
import { initCommand } from './commands/init'

const program = new Command()

program
  .name('commandplane')
  .description('CommandPlane CLI - Self-hosted Docker PaaS')
  .version('0.1.0')

program.addCommand(loginCommand())
program.addCommand(deployCommand())
program.addCommand(initCommand())

program.parse(process.argv)
