'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { useParams, useRouter } from 'next/navigation'
import { api, Project, Environment } from '@/lib/api'
import { getEnvTypeColor } from '@/lib/utils'

export default function ProjectPage() {
  const params = useParams()
  const router = useRouter()
  const projectId = params.projectId as string
  const [project, setProject] = useState<Project | null>(null)
  const [environments, setEnvironments] = useState<Environment[]>([])
  const [loading, setLoading] = useState(true)
  const [showNewEnv, setShowNewEnv] = useState(false)
  const [newEnvName, setNewEnvName] = useState('')
  const [newEnvType, setNewEnvType] = useState('custom')

  useEffect(() => {
    Promise.all([
      api.getProject(projectId),
      api.listEnvironments(projectId),
    ]).then(([p, envs]) => {
      setProject(p)
      setEnvironments(envs)
      setLoading(false)
    })
  }, [projectId])

  const createEnvironment = async (e: React.FormEvent) => {
    e.preventDefault()
    const env = await api.createEnvironment(projectId, { name: newEnvName, type: newEnvType })
    setEnvironments(prev => [...prev, env])
    setShowNewEnv(false)
    setNewEnvName('')
  }

  const deleteEnvironment = async (envId: string) => {
    if (!confirm('Delete this environment? This will remove all services.')) return
    await api.deleteEnvironment(projectId, envId)
    setEnvironments(prev => prev.filter(e => e.id !== envId))
  }

  if (loading) return <div className="text-gray-400">Loading...</div>
  if (!project) return <div className="text-red-400">Project not found</div>

  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between">
        <div>
          <Link href="/dashboard/projects" className="text-gray-400 hover:text-white text-sm">
            ← Projects
          </Link>
          <h1 className="text-2xl font-bold text-white mt-1">{project.name}</h1>
          {project.description && <p className="text-gray-400 mt-1">{project.description}</p>}
        </div>
        <Link
          href={`/dashboard/projects/${projectId}/env-vars`}
          className="bg-gray-800 hover:bg-gray-700 text-white px-4 py-2 rounded-lg text-sm transition-colors"
        >
          Base Env Vars
        </Link>
      </div>

      <div>
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-white">Environments</h2>
          <button
            onClick={() => setShowNewEnv(true)}
            className="bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-lg text-sm transition-colors"
          >
            + Add Environment
          </button>
        </div>

        {showNewEnv && (
          <div className="bg-gray-900 border border-gray-800 rounded-xl p-5 mb-4">
            <h3 className="font-medium text-white mb-4">New Environment</h3>
            <form onSubmit={createEnvironment} className="flex gap-3">
              <input
                type="text"
                value={newEnvName}
                onChange={e => setNewEnvName(e.target.value)}
                required
                placeholder="Environment name"
                className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:outline-none focus:border-blue-500 text-sm"
              />
              <select
                value={newEnvType}
                onChange={e => setNewEnvType(e.target.value)}
                className="bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:outline-none focus:border-blue-500 text-sm"
              >
                <option value="dev">Development</option>
                <option value="staging">Staging</option>
                <option value="production">Production</option>
                <option value="custom">Custom</option>
              </select>
              <button type="submit" className="bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-lg text-sm">
                Create
              </button>
              <button type="button" onClick={() => setShowNewEnv(false)} className="text-gray-400 hover:text-white px-3 py-2 text-sm">
                Cancel
              </button>
            </form>
          </div>
        )}

        {environments.length === 0 && !showNewEnv ? (
          <div className="bg-gray-900 border border-gray-800 rounded-xl p-8 text-center">
            <p className="text-gray-400">No environments yet. Create your first one.</p>
          </div>
        ) : (
          <div className="space-y-3">
            {environments.map(env => (
              <div
                key={env.id}
                className="bg-gray-900 border border-gray-800 rounded-xl p-5 flex items-center justify-between hover:border-gray-700 transition-colors"
              >
                <Link href={`/dashboard/projects/${projectId}/environments/${env.id}`} className="flex-1">
                  <div className="flex items-center gap-3">
                    <span className="font-semibold text-white">{env.name}</span>
                    <span className={`text-xs px-2 py-0.5 rounded border ${getEnvTypeColor(env.type)}`}>
                      {env.type}
                    </span>
                    {env.type === 'production' && (
                      <span className="text-xs bg-blue-500/20 text-blue-400 border border-blue-500/30 px-2 py-0.5 rounded">
                        blue-green
                      </span>
                    )}
                  </div>
                  <div className="text-gray-500 text-xs mt-1">{env.slug}</div>
                </Link>
                <div className="flex items-center gap-3">
                  <Link
                    href={`/dashboard/projects/${projectId}/environments/${env.id}/env-vars`}
                    className="text-gray-400 hover:text-white text-sm"
                  >
                    Env Vars
                  </Link>
                  <Link
                    href={`/dashboard/projects/${projectId}/environments/${env.id}`}
                    className="text-blue-400 hover:text-blue-300 text-sm"
                  >
                    Open →
                  </Link>
                  <button
                    onClick={() => deleteEnvironment(env.id)}
                    className="text-red-400 hover:text-red-300 text-sm"
                  >
                    Delete
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
