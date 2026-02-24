'use client'

import { Deployment } from '@/lib/api'
import { formatDate, getStatusColor } from '@/lib/utils'

interface DeploymentStatusProps {
  deployment: Deployment
}

export function DeploymentStatus({ deployment }: DeploymentStatusProps) {
  return (
    <div className="flex items-center justify-between py-3 border-b border-gray-800 last:border-0">
      <div className="flex items-center gap-3">
        <div className={`w-2 h-2 rounded-full ${
          deployment.status === 'success' ? 'bg-green-400' :
          deployment.status === 'failed' ? 'bg-red-400' :
          deployment.status === 'running' ? 'bg-yellow-400 animate-pulse' :
          'bg-gray-400'
        }`} />
        <div>
          <div className="flex items-center gap-2">
            <span className={`text-sm font-medium ${getStatusColor(deployment.status)}`}>
              {deployment.status}
            </span>
            {deployment.slot && (
              <span className="text-xs text-gray-500">slot: {deployment.slot}</span>
            )}
          </div>
          <div className="text-xs text-gray-500 font-mono mt-0.5">{deployment.docker_image}</div>
        </div>
      </div>
      <div className="text-xs text-gray-500">{formatDate(deployment.created_at)}</div>
    </div>
  )
}
