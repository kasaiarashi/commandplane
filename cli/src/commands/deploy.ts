import { Command } from 'commander'
import { createApiClient, pollDeployment } from '../lib/api'
import { readProjectConfig } from '../lib/config'
import { buildImage, pushImage, checkDockerAvailable } from '../lib/docker'

export function deployCommand(): Command {
  const cmd = new Command('deploy')
  cmd
    .description('Deploy a service to CommandPlane')
    .option('--env <environment>', 'Target environment', 'production')
    .option('--image <image>', 'Docker image to deploy (skips build)')
    .option('--build', 'Build Docker image before deploying', false)
    .option('--config <path>', 'Config file path', 'commandplane.json')
    .action(async (options) => {
      let config
      try {
        config = readProjectConfig(options.config)
      } catch (err: any) {
        console.error(err.message)
        process.exit(1)
      }

      const client = createApiClient()

      // Get project details
      let project: any
      try {
        const res = await client.get(`/api/projects/${config.project}`)
        project = res.data
        console.log(`Project: ${project.name}`)
      } catch {
        console.error('Failed to get project. Check your project ID and authentication.')
        process.exit(1)
      }

      // Find environment
      const envRes = await client.get(`/api/projects/${config.project}/environments`)
      const environments: any[] = envRes.data
      const env = environments.find((e: any) => e.slug === options.env || e.name === options.env)

      if (!env) {
        console.error(`Environment '${options.env}' not found. Available: ${environments.map((e: any) => e.slug).join(', ')}`)
        process.exit(1)
      }

      // Find service
      const svcRes = await client.get(`/api/projects/${config.project}/environments/${env.id}/services`)
      const services: any[] = svcRes.data
      const service = services.find((s: any) => s.slug === config.name || s.name === config.name)

      if (!service) {
        console.error(`Service '${config.name}' not found in environment '${env.name}'.`)
        process.exit(1)
      }

      let imageToUse = options.image

      // Build if requested
      if (options.build) {
        const hasDocker = await checkDockerAvailable()
        if (!hasDocker) {
          console.error('Docker is not available. Install Docker to use --build.')
          process.exit(1)
        }
        const tag = imageToUse || service.docker_image
        await buildImage(tag, '.')
        if (imageToUse) {
          await pushImage(tag)
        }
      }

      // Deploy
      console.log(`\nDeploying ${service.name} to ${env.name} (${env.type})...`)
      
      const deployRes = await client.post(
        `/api/projects/${config.project}/environments/${env.id}/services/${service.id}/deploy`,
        { docker_image: imageToUse }
      )

      const { deployment_id } = deployRes.data
      console.log(`Deployment ID: ${deployment_id}`)

      // Poll for status
      console.log('Waiting for deployment to complete...')
      const finalStatus = await pollDeployment(client, deployment_id, (status) => {
        process.stdout.write(`\r  Status: ${status.status.padEnd(20)}`)
      })

      console.log('')
      if (finalStatus.status === 'success') {
        console.log(`\nDeployment successful! Active slot: ${finalStatus.slot}`)
      } else {
        console.error(`\nDeployment failed: ${finalStatus.logs || 'Unknown error'}`)
        process.exit(1)
      }
    })
  return cmd
}
