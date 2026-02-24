'use client'

import { useState } from 'react'
import { EnvVarInput } from '@/lib/api'

interface EnvVarEditorProps {
  vars: Array<EnvVarInput & { id?: string; is_inherited?: boolean }>
  onChange: (vars: Array<EnvVarInput & { id?: string; is_inherited?: boolean }>) => void
  readOnly?: boolean
}

export function EnvVarEditor({ vars, onChange, readOnly = false }: EnvVarEditorProps) {
  const addVar = () => {
    onChange([...vars, { key: '', value: '', is_secret: false }])
  }

  const removeVar = (index: number) => {
    onChange(vars.filter((_, i) => i !== index))
  }

  const updateVar = (index: number, field: string, value: string | boolean) => {
    onChange(vars.map((v, i) => i === index ? { ...v, [field]: value, is_inherited: false } : v))
  }

  return (
    <div className="space-y-3">
      {vars.map((v, i) => (
        <div key={i} className={`flex gap-2 ${v.is_inherited ? 'opacity-50' : ''}`}>
          {v.is_inherited && (
            <span className="text-xs text-gray-500 self-center px-1" title="Inherited from base">↑</span>
          )}
          <input
            type="text"
            value={v.key}
            onChange={e => updateVar(i, 'key', e.target.value)}
            placeholder="KEY"
            readOnly={readOnly || v.is_inherited}
            className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm font-mono focus:outline-none focus:border-blue-500 read-only:cursor-default read-only:opacity-70"
          />
          <input
            type={v.is_secret ? 'password' : 'text'}
            value={v.value}
            onChange={e => updateVar(i, 'value', e.target.value)}
            placeholder="value"
            readOnly={readOnly}
            className="flex-1 bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white text-sm font-mono focus:outline-none focus:border-blue-500 read-only:cursor-default read-only:opacity-70"
          />
          {!readOnly && (
            <>
              <button
                type="button"
                onClick={() => updateVar(i, 'is_secret', !v.is_secret)}
                title={v.is_secret ? 'Secret (click to toggle)' : 'Plain text (click to toggle)'}
                className={`px-3 py-2 rounded-lg text-sm border transition-colors ${
                  v.is_secret
                    ? 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30'
                    : 'bg-gray-800 text-gray-400 border-gray-700 hover:border-gray-600'
                }`}
              >
                {v.is_secret ? 'S' : 'P'}
              </button>
              {!v.is_inherited && (
                <button
                  type="button"
                  onClick={() => removeVar(i)}
                  className="px-3 py-2 text-red-400 hover:text-red-300 text-sm"
                >
                  x
                </button>
              )}
            </>
          )}
        </div>
      ))}
      {!readOnly && (
        <button
          type="button"
          onClick={addVar}
          className="text-blue-400 hover:text-blue-300 text-sm"
        >
          + Add Variable
        </button>
      )}
    </div>
  )
}
