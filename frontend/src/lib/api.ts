const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

function getToken(): string | null {
  if (typeof window === 'undefined') return null
  return localStorage.getItem('cp_token')
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken()
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> || {}),
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers })
  
  if (res.status === 401) {
    localStorage.removeItem('cp_token')
    window.location.href = '/login'
    throw new Error('Unauthorized')
  }
  
  if (!res.ok) {
    const error = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(error.error || 'Request failed')
  }
  
  if (res.status === 204) return null as T
  return res.json()
}

export const api = {
  // Auth
  login: (email: string, password: string) =>
    request<{ token: string; user: User }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  register: (email: string, password: string, name: string) =>
    request<{ token: string; user: User }>('/api/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password, name }),
    }),
  me: () => request<User>('/api/auth/me'),
  
  // System
  stats: () => request<SystemStats>('/api/system/stats'),
  
  // Projects
  listProjects: () => request<Project[]>('/api/projects'),
  createProject: (data: { name: string; description?: string }) =>
    request<Project>('/api/projects', { method: 'POST', body: JSON.stringify(data) }),
  getProject: (id: string) => request<Project>(`/api/projects/${id}`),
  updateProject: (id: string, data: { name: string; description?: string }) =>
    request<Project>(`/api/projects/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  deleteProject: (id: string) =>
    request<void>(`/api/projects/${id}`, { method: 'DELETE' }),
  
  // Base Env Vars
  getBaseEnvVars: (projectId: string) =>
    request<EnvVariable[]>(`/api/projects/${projectId}/env-vars`),
  updateBaseEnvVars: (projectId: string, variables: EnvVarInput[]) =>
    request<void>(`/api/projects/${projectId}/env-vars`, {
      method: 'PUT',
      body: JSON.stringify({ variables }),
    }),
  
  // Environments
  listEnvironments: (projectId: string) =>
    request<Environment[]>(`/api/projects/${projectId}/environments`),
  createEnvironment: (projectId: string, data: { name: string; type?: string; clone_from?: string }) =>
    request<Environment>(`/api/projects/${projectId}/environments`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  getEnvironment: (projectId: string, envId: string) =>
    request<Environment>(`/api/projects/${projectId}/environments/${envId}`),
  deleteEnvironment: (projectId: string, envId: string) =>
    request<void>(`/api/projects/${projectId}/environments/${envId}`, { method: 'DELETE' }),
  
  // Env Vars
  getEnvVars: (projectId: string, envId: string) =>
    request<EnvVariable[]>(`/api/projects/${projectId}/environments/${envId}/env-vars`),
  updateEnvVars: (projectId: string, envId: string, variables: EnvVarInput[]) =>
    request<void>(`/api/projects/${projectId}/environments/${envId}/env-vars`, {
      method: 'PUT',
      body: JSON.stringify({ variables }),
    }),
  
  // Services
  listServices: (projectId: string, envId: string) =>
    request<Service[]>(`/api/projects/${projectId}/environments/${envId}/services`),
  createService: (projectId: string, envId: string, data: CreateServiceData) =>
    request<Service>(`/api/projects/${projectId}/environments/${envId}/services`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  getService: (projectId: string, envId: string, serviceId: string) =>
    request<Service>(`/api/projects/${projectId}/environments/${envId}/services/${serviceId}`),
  updateService: (projectId: string, envId: string, serviceId: string, data: CreateServiceData) =>
    request<Service>(`/api/projects/${projectId}/environments/${envId}/services/${serviceId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  deleteService: (projectId: string, envId: string, serviceId: string) =>
    request<void>(`/api/projects/${projectId}/environments/${envId}/services/${serviceId}`, {
      method: 'DELETE',
    }),
  
  // Deployments
  deploy: (projectId: string, envId: string, serviceId: string, dockerImage?: string) =>
    request<{ deployment_id: string; message: string }>(
      `/api/projects/${projectId}/environments/${envId}/services/${serviceId}/deploy`,
      { method: 'POST', body: JSON.stringify({ docker_image: dockerImage }) }
    ),
  rollback: (projectId: string, envId: string, serviceId: string) =>
    request<{ message: string; new_slot: string }>(
      `/api/projects/${projectId}/environments/${envId}/services/${serviceId}/rollback`,
      { method: 'POST', body: '{}' }
    ),
  getLogs: (projectId: string, envId: string, serviceId: string) =>
    request<Deployment[]>(`/api/projects/${projectId}/environments/${envId}/services/${serviceId}/logs`),
  getDeployment: (deploymentId: string) =>
    request<Deployment>(`/api/deployments/${deploymentId}`),
}

// Types
export interface User {
  id: string
  email: string
  name: string
  role: string
  created_at: string
}

export interface SystemStats {
  containers_running: number
  containers_stopped: number
  containers_paused: number
  images: number
  memory_total: number
  ncpu: number
}

export interface Project {
  id: string
  name: string
  slug: string
  description: string
  owner_id: string
  created_at: string
  updated_at: string
  environments?: Environment[]
}

export interface Environment {
  id: string
  project_id: string
  name: string
  slug: string
  type: string
  created_at: string
  updated_at: string
  services?: Service[]
}

export interface EnvVariable {
  id: string
  key: string
  value: string
  is_secret: boolean
  is_inherited?: boolean
  created_at: string
}

export interface EnvVarInput {
  key: string
  value: string
  is_secret: boolean
}

export interface Service {
  id: string
  environment_id: string
  name: string
  slug: string
  docker_image: string
  port: number
  expose_type: string
  exposed_port?: number
  domain_name?: string
  healthcheck_path: string
  replicas: number
  active_slot: string
  status?: string
  created_at: string
  updated_at: string
}

export interface CreateServiceData {
  name: string
  docker_image: string
  port: number
  expose_type: string
  exposed_port?: number
  domain_name?: string
  healthcheck_path: string
  replicas: number
}

export interface Deployment {
  id: string
  service_id: string
  docker_image: string
  status: string
  slot: string
  container_id: string
  logs: string
  created_at: string
  completed_at?: string
}
