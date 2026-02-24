import { execa } from 'execa'

export async function buildImage(tag: string, context: string = '.'): Promise<void> {
  console.log(`Building Docker image: ${tag}`)
  await execa('docker', ['build', '-t', tag, context], { stdio: 'inherit' })
}

export async function pushImage(tag: string): Promise<void> {
  console.log(`Pushing image: ${tag}`)
  await execa('docker', ['push', tag], { stdio: 'inherit' })
}

export async function tagImage(source: string, target: string): Promise<void> {
  await execa('docker', ['tag', source, target])
}

export async function checkDockerAvailable(): Promise<boolean> {
  try {
    await execa('docker', ['info'], { stdio: 'pipe' })
    return true
  } catch {
    return false
  }
}
