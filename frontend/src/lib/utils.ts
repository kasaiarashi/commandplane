import { type ClassValue, clsx } from 'clsx'
import { twMerge } from 'tailwind-merge'

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

export function getStatusColor(status: string): string {
  switch (status) {
    case 'running':
    case 'success': return 'text-green-400'
    case 'pending': return 'text-yellow-400'
    case 'failed': return 'text-red-400'
    case 'stopped': return 'text-gray-400'
    default: return 'text-gray-400'
  }
}

export function getEnvTypeColor(type: string): string {
  switch (type) {
    case 'production': return 'bg-red-500/20 text-red-400 border-red-500/30'
    case 'staging': return 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30'
    case 'dev': return 'bg-blue-500/20 text-blue-400 border-blue-500/30'
    default: return 'bg-purple-500/20 text-purple-400 border-purple-500/30'
  }
}
