'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { useParams } from 'next/navigation'
import { api, Service, Deployment } from '@/lib/api'
import { formatDate, getStatusColor } from '@/lib/utils'

export default function ServicePage() {
  const params = useParams()
  const projectId = params.projectId as string
  const envId = params.envId as string
  const serviceId = params.serviceId as string
  const [service, setService] = useState<Service | null>(null)
  const [deployments, setDeployments] = useState<Deployment[]>([])
  const [loading, setLoading] = useState(true)
  const [deploying, setDeploying] = useState(false)
  const [customImage, setCustomImage] = useState('')

  useEffect(() => {
    Promise.all([
      api.getService(projectId, envId, serviceId),
      api.getLogs(projectId, envId, serviceId),
    ]).then(([s, d]) => {
      setService(s)
      setDeployments(d)
      setLoading(false)
    })
  }, [projectId, envId, serviceId])

  const handleDeploy = async () => {
    setDeploying(true)
    try {
      const res = await api.deploy(projectId, envId, serviceId, customImage || undefined)
      // Poll for status
      const pollInterval = setInterval(async () => {
        const deployment = await api.getDeployment(res.deployment_id)
        if (deployment.status !== 'running') {
          clearInterval(pollInterval)
          setDeployments(prev => [deployment, ...prev.filter(d => d.id !== deployment.id)])
          setDeploying(false)
        }
      }, 2000)
    } catch (err: any) {
      alert(err.message)
      setDeploying(false)
    }
  }

  const handleRollback = async () => {
    if (!confirm('Roll back to previous deployment?')) return
    await api.rollback(projectId, envId, serviceId)
    const updatedService = await api.getService(projectId, envId, serviceId)
    setService(updatedService)
    alert('Rolled back successfully')
  }

  if (loading) return <div className="text-gray-400">Loading...</div>
  if (!service) return <div className="text-red-400">Service not found</div>

  return (
    <div className="space-y-6">
      <div>
        <Link href={`/dashboard/projects/${projectId}/environments/${envId}`} className="text-gray-400 hover:text-white text-sm">
          ← Environment
        </Link>
        <h1 className="text-2xl font-bold text-white mt-1">{service.name}</h1>
        <p className="text-gray-400 text-sm mt-1 font-mono">{service.docker_image}</p>
      </div>

      <div className="grid grid-cols-3 gap-4">
        <InfoCard label="Active Slot" value={service.active_slot} />
        <InfoCard label="Replicas" value={service.replicas.toString()} />
        <InfoCard label="Port" value={service.port.toString()} />
      </div>

      <div className="bg-gray-900 border border-gray-800 rounded-xl p-6">
        <h2 className="font-semibold text-white mb-4">Deploy</h2>
        <div className="flex gap-3">
          <input
            type="text"
            value={customImage}
            onChange={e => setCustomImage(e.target.value)}
            placeholder={`Custom image (default: ${service.docker_image})`}
            className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
          />
          <button
            onClick={handleDeploy}
            disabled={deploying}
            className="bg-green-600 hover:bg-green-500 disabled:bg-green-800 text-white px-6 py-2 rounded-lg text-sm font-medium transition-colors"
          >
            {deploying ? 'Deploying...' : 'Deploy'}
          </button>
          <button
            onClick={handleRollback}
            className="bg-gray-700 hover:bg-gray-600 text-white px-4 py-2 rounded-lg text-sm transition-colors"
          >
            Rollback
          </button>
        </div>
        {deploying && (
          <div className="mt-3 flex items-center gap-2 text-yellow-400 text-sm">
            <div className="w-2 h-2 bg-yellow-400 rounded-full animate-pulse" />
            Deployment in progress...
          </div>
        )}
      </div>

      <div className="bg-gray-900 border border-gray-800 rounded-xl p-6">
        <h2 className="font-semibold text-white mb-4">Deployment History</h2>
        {deployments.length === 0 ? (
          <p className="text-gray-400 text-sm">No deployments yet</p>
        ) : (
          <div className="space-y-3">
            {deployments.map(d => (
              <div key={d.id} className="flex items-center justify-between py-2 border-b border-gray-800 last:border-0">
                <div>
                  <div className="flex items-center gap-2">
                    <span className={`text-sm font-medium ${getStatusColor(d.status)}`}>
                      {d.status}
                    </span>
                    <span className="text-gray-500 text-xs">{d.slot && `-> ${d.slot}`}</span>
                  </div>
                  <div className="text-gray-400 text-xs mt-0.5 font-mono">{d.docker_image}</div>
                </div>
                <div className="text-gray-500 text-xs">{formatDate(d.created_at)}</div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

function InfoCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="bg-gray-900 border border-gray-800 rounded-xl p-4">
      <div className="text-gray-400 text-xs mb-1">{label}</div>
      <div className="text-white font-semibold">{value}</div>
    </div>
  )
}
