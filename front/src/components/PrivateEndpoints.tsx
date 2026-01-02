import { useEffect, useState } from 'react'
import { apiService } from '@/services/api'
import { formatInterval, formatLastUpdate } from '@/lib/formatters'
import { AddEndpoint } from '@/components/AddEndpoint'

interface Endpoint {
  id: string
  name: string
  url: string
  interval: string
  active: boolean
  is_public: boolean
  user_id?: number
}

interface HealthCheck {
  endpoint_id: string
  status: string
  response_time: number
  status_code: number
  error?: string
  checked_at: string
}

export function PrivateEndpoints() {
  const [endpoints, setEndpoints] = useState<Endpoint[]>([])
  const [healthChecks, setHealthChecks] = useState<Record<string, HealthCheck>>({})

  const refreshData = () => {
    apiService.getEndpoints().then((data) => setEndpoints(data as any))
    apiService.getHealthStatus().then((data) => setHealthChecks(data as any))
  }

  useEffect(() => {
    refreshData()
  }, [])

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold text-gray-900">Mis Endpoints</h2>
        <AddEndpoint onEndpointAdded={refreshData} />
      </div>
      
      <div className="grid gap-4">
        {endpoints.map(endpoint => {
          const health = healthChecks[endpoint.id]
          const isUp = health?.status === 'UP'
          
          return (
            <div key={endpoint.id} className="bg-white/90 backdrop-blur-sm rounded-xl p-6 shadow-lg border border-gray-200/50 hover:shadow-xl transition-all duration-300">
              <div className="flex items-start justify-between mb-4">
                <div className="flex-1">
                  <div className="flex items-center gap-3 mb-2">
                    <h3 className="font-bold text-gray-900 text-lg">{endpoint.name}</h3>
                    <div className={`w-3 h-3 rounded-full ${isUp ? 'bg-green-400 animate-pulse' : 'bg-red-400'}`}></div>
                  </div>
                  <p className="text-sm text-gray-600 font-mono bg-gray-50 px-3 py-1 rounded-lg">{endpoint.url}</p>
                  <div className="flex flex-wrap items-center gap-2 mt-3">
                    <span className={`text-xs px-3 py-1.5 rounded-full font-medium ${endpoint.is_public ? 'bg-blue-100 text-blue-700 border border-blue-200' : 'bg-purple-100 text-purple-700 border border-purple-200'}`}>
                      {endpoint.is_public ? '🌐 Público' : '🔒 Privado'}
                    </span>
                    <span className={`text-xs px-3 py-1.5 rounded-full font-medium ${endpoint.active ? 'bg-emerald-100 text-emerald-700 border border-emerald-200' : 'bg-red-100 text-red-700 border border-red-200'}`}>
                      {endpoint.active ? '✅ Activo' : '⏸️ Inactivo'}
                    </span>
                    <span className="text-xs px-3 py-1.5 rounded-full bg-gray-100 text-gray-700 border border-gray-200 font-medium">
                      ⏱️ {formatInterval(endpoint.interval)}
                    </span>
                  </div>
                </div>
                <div className="text-right ml-4">
                  <div className={`px-4 py-2 rounded-full text-sm font-bold shadow-sm ${isUp ? 'bg-gradient-to-r from-green-400 to-green-500 text-white' : 'bg-gradient-to-r from-red-400 to-red-500 text-white'}`}>
                    {health?.status || 'CHECKING'}
                  </div>
                  {health && (
                    <div className="mt-2 space-y-1">
                      <div className="text-xs text-gray-600 font-medium">
                        ⚡ {Math.round(health.response_time / 1000000)}ms
                      </div>
                      {health.status_code && (
                        <div className={`text-xs font-medium ${health.status_code >= 200 && health.status_code < 300 ? 'text-green-600' : 'text-red-600'}`}>
                          HTTP {health.status_code}
                        </div>
                      )}
                      <div className="text-xs text-gray-500">
                        🕒 {formatLastUpdate(health.checked_at)}
                      </div>
                    </div>
                  )}
                </div>
              </div>
              {health?.error && (
                <div className="text-xs text-red-700 bg-red-50 border border-red-200 p-3 rounded-lg font-medium">
                  ❌ {health.error}
                </div>
              )}
            </div>
          )
        })}
      </div>
    </div>
  )
}