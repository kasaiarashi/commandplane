'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { api, SystemStats, Project } from '@/lib/api'
import { formatBytes } from '@/lib/utils'

export default function DashboardPage() {
  const [stats, setStats] = useState<SystemStats | null>(null)
  const [projects, setProjects] = useState<Project[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([
      api.stats().catch(() => null),
      api.listProjects().catch(() => []),
    ]).then(([s, p]) => {
      setStats(s)
      setProjects(p || [])
      setLoading(false)
    })
  }, [])

  if (loading) {
    return <div className="text-gray-400">Loading...</div>
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-white">Dashboard</h1>
        <p className="text-gray-400 mt-1">System overview and quick actions</p>
      </div>

      {stats && (
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          <StatCard label="Running Containers" value={stats.containers_running} color="text-green-400" />
          <StatCard label="Stopped Containers" value={stats.containers_stopped} color="text-gray-400" />
          <StatCard label="Docker Images" value={stats.images} color="text-blue-400" />
          <StatCard label="Total Memory" value={formatBytes(stats.memory_total)} color="text-purple-400" />
        </div>
      )}

      <div>
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-white">Projects</h2>
          <Link
            href="/dashboard/projects/new"
            className="bg-blue-600 hover:bg-blue-500 text-white text-sm px-4 py-2 rounded-lg transition-colors"
          >
            + New Project
          </Link>
        </div>

        {projects.length === 0 ? (
          <div className="bg-gray-900 border border-gray-800 rounded-xl p-12 text-center">
            <div className="text-4xl mb-3">◫</div>
            <h3 className="text-white font-medium mb-2">No projects yet</h3>
            <p className="text-gray-400 text-sm mb-4">Create your first project to get started</p>
            <Link
              href="/dashboard/projects/new"
              className="bg-blue-600 hover:bg-blue-500 text-white text-sm px-4 py-2 rounded-lg transition-colors inline-block"
            >
              Create Project
            </Link>
          </div>
        ) : (
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {projects.map(project => (
              <Link
                key={project.id}
                href={`/dashboard/projects/${project.id}`}
                className="bg-gray-900 border border-gray-800 rounded-xl p-5 hover:border-gray-700 transition-colors block"
              >
                <h3 className="font-semibold text-white mb-1">{project.name}</h3>
                {project.description && (
                  <p className="text-gray-400 text-sm mb-3">{project.description}</p>
                )}
                <div className="text-xs text-gray-500">{project.slug}</div>
              </Link>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

function StatCard({ label, value, color }: { label: string; value: number | string; color: string }) {
  return (
    <div className="bg-gray-900 border border-gray-800 rounded-xl p-5">
      <div className={`text-2xl font-bold ${color}`}>{value}</div>
      <div className="text-gray-400 text-sm mt-1">{label}</div>
    </div>
  )
}
