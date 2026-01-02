import { useEffect, useState } from 'react'

interface HealthCheck {
  endpoint_id: string
  status: string
  response_time: number
  status_code: number
  error?: string
  checked_at: string
}

export function useWebSocket() {
  const [healthChecks, setHealthChecks] = useState<Record<string, HealthCheck>>({})
  const [connected, setConnected] = useState(false)

  useEffect(() => {
    const ws = new WebSocket('ws://localhost:8080/public/ws')
    
    ws.onopen = () => setConnected(true)
    ws.onclose = () => setConnected(false)
    
    ws.onmessage = (event) => {
      const data = JSON.parse(event.data)
      if (data.type === 'health_check') {
        setHealthChecks(prev => ({
          ...prev,
          [data.data.endpoint_id]: data.data
        }))
      }
    }

    return () => ws.close()
  }, [])

  return { healthChecks, connected }
}