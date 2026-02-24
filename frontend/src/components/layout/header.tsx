'use client'

import { useEffect, useState } from 'react'
import { api, User } from '@/lib/api'

export function Header({ title }: { title?: string }) {
  const [user, setUser] = useState<User | null>(null)

  useEffect(() => {
    api.me().then(setUser).catch(() => null)
  }, [])

  return (
    <header className="h-16 border-b border-gray-800 flex items-center justify-between px-6">
      {title && <h1 className="text-lg font-semibold text-white">{title}</h1>}
      <div className="ml-auto flex items-center gap-3">
        {user && (
          <div className="text-sm text-gray-400">
            {user.email}
          </div>
        )}
      </div>
    </header>
  )
}
