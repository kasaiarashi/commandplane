import axios, { AxiosInstance } from 'axios'
import { getToken, getApiUrl } from './config'

export function createApiClient(): AxiosInstance {
  const client = axios.create({
    baseURL: getApiUrl(),
    timeout: 30000,
    headers: {
      'Content-Type': 'application/json',
    },
  })

  client.interceptors.request.use((config) => {
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  })

  client.interceptors.response.use(
    (response) => response,
    (error) => {
      if (error.response?.status === 401) {
        console.error('\nAuthentication failed. Run: commandplane login')
        process.exit(1)
      }
      const message = error.response?.data?.error || error.message
      return Promise.reject(new Error(message))
    }
  )

  return client
}

export interface DeploymentStatus {
  id: string
  status: string
  slot: string
  logs: string
  completed_at?: string
}

export async function pollDeployment(
  client: AxiosInstance,
  deploymentId: string,
  onUpdate: (status: DeploymentStatus) => void
): Promise<DeploymentStatus> {
  return new Promise((resolve, reject) => {
    const interval = setInterval(async () => {
      try {
        const res = await client.get<DeploymentStatus>(`/api/deployments/${deploymentId}`)
        onUpdate(res.data)
        if (res.data.status !== 'running' && res.data.status !== 'pending') {
          clearInterval(interval)
          resolve(res.data)
        }
      } catch (err) {
        clearInterval(interval)
        reject(err)
      }
    }, 2000)
  })
}
