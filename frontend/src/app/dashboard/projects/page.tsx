'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { api, Project } from '@/lib/api'
import { formatDate } from '@/lib/utils'

export default function ProjectsPage() {
  const [projects, setProjects] = useState<Project[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.listProjects().then(setProjects).finally(() => setLoading(false))
  }, [])

  const handleDelete = async (id: string, e: React.MouseEvent) => {
    e.preventDefault()
    if (!confirm('Delete this project? This will remove all environments and services.')) return
    await api.deleteProject(id)
    setProjects(prev => prev.filter(p => p.id !== id))
  }

  if (loading) return <div className="text-gray-400">Loading...</div>

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white">Projects</h1>
          <p className="text-gray-400 mt-1">Manage your deployment projects</p>
        </div>
        <Link
          href="/dashboard/projects/new"
          className="bg-blue-600 hover:bg-blue-500 text-white px-4 py-2 rounded-lg text-sm transition-colors"
        >
          + New Project
        </Link>
      </div>

      {projects.length === 0 ? (
        <div className="bg-gray-900 border border-gray-800 rounded-xl p-12 text-center">
          <h3 className="text-white font-medium mb-2">No projects yet</h3>
          <Link href="/dashboard/projects/new" className="text-blue-400 hover:text-blue-300 text-sm">
            Create your first project →
          </Link>
        </div>
      ) : (
        <div className="space-y-2">
          {projects.map(project => (
            <div
              key={project.id}
              className="bg-gray-900 border border-gray-800 rounded-xl p-5 flex items-center justify-between hover:border-gray-700 transition-colors"
            >
              <Link href={`/dashboard/projects/${project.id}`} className="flex-1">
                <div className="font-semibold text-white">{project.name}</div>
                <div className="text-gray-400 text-sm mt-0.5">{project.description || project.slug}</div>
                <div className="text-gray-600 text-xs mt-1">Created {formatDate(project.created_at)}</div>
              </Link>
              <div className="flex items-center gap-3">
                <Link
                  href={`/dashboard/projects/${project.id}`}
                  className="text-blue-400 hover:text-blue-300 text-sm"
                >
                  Open →
                </Link>
                <button
                  onClick={(e) => handleDelete(project.id, e)}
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
  )
}
