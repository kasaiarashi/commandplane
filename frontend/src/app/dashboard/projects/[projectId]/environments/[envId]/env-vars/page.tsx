'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { useParams } from 'next/navigation'
import { api, EnvVarInput } from '@/lib/api'

export default function EnvVarsPage() {
  const params = useParams()
  const projectId = params.projectId as string
  const envId = params.envId as string
  const [vars, setVars] = useState<Array<EnvVarInput & { id?: string; is_inherited?: boolean }>>([])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    api.getEnvVars(projectId, envId).then(v => {
      setVars(v.map(ev => ({ id: ev.id, key: ev.key, value: ev.value, is_secret: ev.is_secret, is_inherited: ev.is_inherited })))
      if (v.length === 0) setVars([{ key: '', value: '', is_secret: false }])
      setLoading(false)
    })
  }, [projectId, envId])

  const addVar = () => setVars(prev => [...prev, { key: '', value: '', is_secret: false }])
  const removeVar = (i: number) => setVars(prev => prev.filter((_, idx) => idx !== i))
  const updateVar = (i: number, field: string, value: string | boolean) => {
    setVars(prev => prev.map((v, idx) => idx === i ? { ...v, [field]: value, is_inherited: false } : v))
  }

  const handleSave = async () => {
    setSaving(true)
    const toSave = vars.filter(v => v.key && !v.is_inherited)
    await api.updateEnvVars(projectId, envId, toSave)
    setSaved(true)
    setTimeout(() => setSaved(false), 2000)
    setSaving(false)
  }

  if (loading) return <div className="text-gray-400">Loading...</div>

  return (
    <div className="max-w-3xl space-y-6">
      <div>
        <Link href={`/dashboard/projects/${projectId}/environments/${envId}`} className="text-gray-400 hover:text-white text-sm">
          ← Back to Environment
        </Link>
        <h1 className="text-2xl font-bold text-white mt-1">Environment Variables</h1>
        <p className="text-gray-400 text-sm mt-1">
          Inherited variables from base are shown in gray. Override them here.
        </p>
      </div>

      <div className="bg-gray-900 border border-gray-800 rounded-xl p-6 space-y-3">
        {vars.map((v, i) => (
          <div key={i} className={`flex gap-2 ${v.is_inherited ? 'opacity-50' : ''}`}>
            {v.is_inherited && (
              <span className="text-xs text-gray-500 self-center px-1">↑</span>
            )}
            <input
              type="text"
              value={v.key}
              onChange={e => updateVar(i, 'key', e.target.value)}
              placeholder="KEY"
              readOnly={v.is_inherited}
              className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm font-mono focus:outline-none focus:border-blue-500 read-only:cursor-default"
            />
            <input
              type={v.is_secret ? 'password' : 'text'}
              value={v.value}
              onChange={e => updateVar(i, 'value', e.target.value)}
              placeholder="value"
              className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm font-mono focus:outline-none focus:border-blue-500"
            />
            <button
              onClick={() => updateVar(i, 'is_secret', !v.is_secret)}
              className={`px-3 py-2 rounded-lg text-sm border transition-colors ${
                v.is_secret
                  ? 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30'
                  : 'bg-gray-800 text-gray-400 border-gray-700'
              }`}
            >
              {v.is_secret ? 'S' : 'P'}
            </button>
            {!v.is_inherited && (
              <button onClick={() => removeVar(i)} className="px-3 py-2 text-red-400 text-sm">x</button>
            )}
          </div>
        ))}
        <button onClick={addVar} className="text-blue-400 hover:text-blue-300 text-sm">
          + Add Variable
        </button>
      </div>

      <button
        onClick={handleSave}
        disabled={saving}
        className="bg-blue-600 hover:bg-blue-500 disabled:bg-blue-800 text-white px-6 py-2.5 rounded-lg text-sm font-medium"
      >
        {saved ? 'Saved' : saving ? 'Saving...' : 'Save Changes'}
      </button>
    </div>
  )
}
