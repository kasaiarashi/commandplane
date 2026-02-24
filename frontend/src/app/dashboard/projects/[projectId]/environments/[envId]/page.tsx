'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { useParams } from 'next/navigation'
import { api, Environment, Service } from '@/lib/api'
import { getStatusColor } from '@/lib/utils'

export default function EnvironmentPage() {
  const params = useParams()
  const projectId = params.projectId as string
  const envId = params.envId as string
  const [env, setEnv] = useState<Environment | null>(null)
  const [services, setServices] = useState<Service[]>([])
  const [loading, setLoading] = useState(true)
  const [showNewService, setShowNewService] = useState(false)
  const [newService, setNewService] = useState({
    name: '', docker_image: '', port: 3000, expose_type: 'none',
    exposed_port: undefined as number | undefined, domain_name: '',
    healthcheck_path: '/health', replicas: 1,
  })

  useEffect(() => {
    Promise.all([
      api.getEnvironment(projectId, envId),
      api.listServices(projectId, envId),
    ]).then(([e, s]) => {
      setEnv(e)
      setServices(s)
      setLoading(false)
    })
  }, [projectId, envId])

  const createService = async (e: React.FormEvent) => {
    e.preventDefault()
    const svc = await api.createService(projectId, envId, {
      ...newService,
      domain_name: newService.domain_name || undefined,
      exposed_port: newService.expose_type === 'port' ? newService.exposed_port : undefined,
    })
    setServices(prev => [...prev, svc])
    setShowNewService(false)
  }

  const deployService = async (serviceId: string) => {
    await api.deploy(projectId, envId, serviceId)
    alert('Deployment started!')
  }

  if (loading) return <div className="text-gray-400">Loading...</div>
  if (!env) return <div className="text-red-400">Environment not found</div>

  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between">
        <div>
          <Link href={`/dashboard/projects/${projectId}`} className="text-gray-400 hover:text-white text-sm">
            ← {env.name}
          </Link>
          <div className="flex items-center gap-3 mt-1">
            <h1 className="text-2xl font-bold text-white">{env.name}</h1>
            <span className="text-sm text-gray-400 bg-gray-800 px-2 py-0.5 rounded">{env.type}</span>
            {env.type === 'production' && (
              <span className="text-xs text-blue-400 bg-blue-500/10 border border-blue-500/20 px-2 py-0.5 rounded">
                Blue-Green Enabled
              </span>
            )}
          </div>
        </div>
        <Link
          href={`/dashboard/projects/${projectId}/environments/${envId}/env-vars`}
          className="bg-gray-800 hover:bg-gray-700 text-white px-4 py-2 rounded-lg text-sm transition-colors"
        >
          Env Vars
        </Link>
      </div>

      <div>
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-white">Services</h2>
          <button
            onClick={() => setShowNewService(true)}
            className="bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-lg text-sm transition-colors"
          >
            + Add Service
          </button>
        </div>

        {showNewService && (
          <div className="bg-gray-900 border border-gray-800 rounded-xl p-6 mb-4">
            <h3 className="font-medium text-white mb-4">New Service</h3>
            <form onSubmit={createService} className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Service Name</label>
                  <input
                    type="text"
                    value={newService.name}
                    onChange={e => setNewService(s => ({ ...s, name: e.target.value }))}
                    required
                    placeholder="api"
                    className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Docker Image</label>
                  <input
                    type="text"
                    value={newService.docker_image}
                    onChange={e => setNewService(s => ({ ...s, docker_image: e.target.value }))}
                    required
                    placeholder="nginx:latest"
                    className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Container Port</label>
                  <input
                    type="number"
                    value={newService.port}
                    onChange={e => setNewService(s => ({ ...s, port: parseInt(e.target.value) }))}
                    className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Expose Type</label>
                  <select
                    value={newService.expose_type}
                    onChange={e => setNewService(s => ({ ...s, expose_type: e.target.value }))}
                    className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                  >
                    <option value="none">Internal Only</option>
                    <option value="port">Expose via Port</option>
                    <option value="domain">Expose via Domain</option>
                  </select>
                </div>
                {newService.expose_type === 'port' && (
                  <div>
                    <label className="block text-sm text-gray-400 mb-1">Host Port</label>
                    <input
                      type="number"
                      value={newService.exposed_port || ''}
                      onChange={e => setNewService(s => ({ ...s, exposed_port: parseInt(e.target.value) }))}
                      placeholder="3000"
                      className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                    />
                  </div>
                )}
                {newService.expose_type === 'domain' && (
                  <div>
                    <label className="block text-sm text-gray-400 mb-1">Domain Name</label>
                    <input
                      type="text"
                      value={newService.domain_name}
                      onChange={e => setNewService(s => ({ ...s, domain_name: e.target.value }))}
                      placeholder="api.yourdomain.com"
                      className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                    />
                  </div>
                )}
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Health Check Path</label>
                  <input
                    type="text"
                    value={newService.healthcheck_path}
                    onChange={e => setNewService(s => ({ ...s, healthcheck_path: e.target.value }))}
                    className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm text-gray-400 mb-1">Replicas</label>
                  <input
                    type="number"
                    value={newService.replicas}
                    onChange={e => setNewService(s => ({ ...s, replicas: parseInt(e.target.value) }))}
                    min={1}
                    className="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
                  />
                </div>
              </div>
              <div className="flex gap-3">
                <button type="submit" className="bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-lg text-sm">
                  Create Service
                </button>
                <button type="button" onClick={() => setShowNewService(false)} className="text-gray-400 hover:text-white text-sm px-4 py-2">
                  Cancel
                </button>
              </div>
            </form>
          </div>
        )}

        {services.length === 0 && !showNewService ? (
          <div className="bg-gray-900 border border-gray-800 rounded-xl p-8 text-center">
            <p className="text-gray-400">No services yet. Add your first service.</p>
          </div>
        ) : (
          <div className="space-y-3">
            {services.map(svc => (
              <div
                key={svc.id}
                className="bg-gray-900 border border-gray-800 rounded-xl p-5"
              >
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="flex items-center gap-3">
                      <Link
                        href={`/dashboard/projects/${projectId}/environments/${envId}/services/${svc.id}`}
                        className="font-semibold text-white hover:text-blue-400"
                      >
                        {svc.name}
                      </Link>
                      <span className="text-xs text-gray-500 font-mono">{svc.docker_image}</span>
                      {env.type === 'production' && (
                        <span className={`text-xs px-2 py-0.5 rounded border ${
                          svc.active_slot === 'blue'
                            ? 'bg-blue-500/20 text-blue-400 border-blue-500/30'
                            : 'bg-green-500/20 text-green-400 border-green-500/30'
                        }`}>
                          {svc.active_slot}
                        </span>
                      )}
                    </div>
                    <div className="flex items-center gap-4 mt-2 text-xs text-gray-500">
                      <span>Port: {svc.port}</span>
                      {svc.expose_type !== 'none' && (
                        <span className="text-blue-400">
                          {svc.expose_type === 'domain' ? svc.domain_name : `Port ${svc.exposed_port}`}
                        </span>
                      )}
                      <span>{svc.replicas} replica{svc.replicas !== 1 ? 's' : ''}</span>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Link
                      href={`/dashboard/projects/${projectId}/environments/${envId}/services/${svc.id}`}
                      className="text-gray-400 hover:text-white text-sm px-3 py-1.5 rounded border border-gray-700 hover:border-gray-600 transition-colors"
                    >
                      Logs
                    </Link>
                    <button
                      onClick={() => deployService(svc.id)}
                      className="bg-green-600 hover:bg-green-500 text-white text-sm px-4 py-1.5 rounded transition-colors"
                    >
                      Deploy
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
