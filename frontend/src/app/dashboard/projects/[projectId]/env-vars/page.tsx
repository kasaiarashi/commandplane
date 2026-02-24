'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import { useParams } from 'next/navigation'
import { api, EnvVarInput } from '@/lib/api'

export default function BaseEnvVarsPage() {
  const params = useParams()
  const projectId = params.projectId as string
  const [vars, setVars] = useState<Array<EnvVarInput & { id?: string }>>([{ key: '', value: '', is_secret: false }])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    api.getBaseEnvVars(projectId).then(v => {
      if (v.length > 0) {
        setVars(v.map(ev => ({ id: ev.id, key: ev.key, value: ev.value, is_secret: ev.is_secret })))
      }
      setLoading(false)
    })
  }, [projectId])

  const addVar = () => setVars(prev => [...prev, { key: '', value: '', is_secret: false }])
  const removeVar = (i: number) => setVars(prev => prev.filter((_, idx) => idx !== i))
  const updateVar = (i: number, field: keyof EnvVarInput, value: string | boolean) => {
    setVars(prev => prev.map((v, idx) => idx === i ? { ...v, [field]: value } : v))
  }

  const handleSave = async () => {
    setSaving(true)
    await api.updateBaseEnvVars(projectId, vars.filter(v => v.key))
    setSaved(true)
    setTimeout(() => setSaved(false), 2000)
    setSaving(false)
  }

  if (loading) return <div className="text-gray-400">Loading...</div>

  return (
    <div className="max-w-3xl space-y-6">
      <div>
        <Link href={`/dashboard/projects/${projectId}`} className="text-gray-400 hover:text-white text-sm">
          ← Back to Project
        </Link>
        <h1 className="text-2xl font-bold text-white mt-1">Base Environment Variables</h1>
        <p className="text-gray-400 text-sm mt-1">
          These variables are inherited by all environments. Override specific values in each environment.
        </p>
      </div>

      <div className="bg-gray-900 border border-gray-800 rounded-xl p-6 space-y-3">
        {vars.map((v, i) => (
          <div key={i} className="flex gap-2">
            <input
              type="text"
              value={v.key}
              onChange={e => updateVar(i, 'key', e.target.value)}
              placeholder="KEY"
              className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm font-mono focus:outline-none focus:border-blue-500"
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
              title="Toggle secret"
              className={`px-3 py-2 rounded-lg text-sm border transition-colors ${
                v.is_secret
                  ? 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30'
                  : 'bg-gray-800 text-gray-400 border-gray-700 hover:border-gray-600'
              }`}
            >
              {v.is_secret ? 'S' : 'P'}
            </button>
            <button
              onClick={() => removeVar(i)}
              className="px-3 py-2 text-red-400 hover:text-red-300 text-sm"
            >
              x
            </button>
          </div>
        ))}

        <button
          onClick={addVar}
          className="text-blue-400 hover:text-blue-300 text-sm"
        >
          + Add Variable
        </button>
      </div>

      <button
        onClick={handleSave}
        disabled={saving}
        className="bg-blue-600 hover:bg-blue-500 disabled:bg-blue-800 text-white px-6 py-2.5 rounded-lg text-sm font-medium transition-colors"
      >
        {saved ? 'Saved' : saving ? 'Saving...' : 'Save Changes'}
      </button>
    </div>
  )
}
