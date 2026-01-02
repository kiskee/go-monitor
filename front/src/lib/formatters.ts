export function formatInterval(interval: string): string {
  const nanoseconds = parseInt(interval)
  const seconds = nanoseconds / 1000000000
  
  if (seconds < 60) {
    return `${seconds}s`
  } else if (seconds < 3600) {
    return `${Math.floor(seconds / 60)}m ${seconds % 60}s`
  } else {
    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    return `${hours}h ${minutes}m`
  }
}

export function formatLastUpdate(timestamp: string): string {
  const date = new Date(timestamp)
  const now = new Date()
  const diff = now.getTime() - date.getTime()
  const seconds = Math.floor(diff / 1000)
  
  if (seconds < 60) {
    return `hace ${seconds}s`
  } else if (seconds < 3600) {
    return `hace ${Math.floor(seconds / 60)}m`
  } else {
    return date.toLocaleTimeString()
  }
}