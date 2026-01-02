import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { apiService } from '@/services/api'
import { Plus, CheckCircle, AlertCircle, X } from 'lucide-react'

interface AddEndpointProps {
  onEndpointAdded: () => void
}

export function AddEndpoint({ onEndpointAdded }: AddEndpointProps) {
  const [open, setOpen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [alert, setAlert] = useState<{ type: 'success' | 'error', message: string } | null>(null)
  
  const [formData, setFormData] = useState({
    id: '',
    name: '',
    url: '',
    interval: '30',
    active: true,
    is_public: false
  })

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setAlert(null)

    try {
      await apiService.addEndpoint({
        ...formData,
        interval: `${formData.interval}s`
      })
      
      setAlert({ type: 'success', message: 'Endpoint creado exitosamente' })
      onEndpointAdded()
      
      setTimeout(() => {
        setOpen(false)
        setFormData({ id: '', name: '', url: '', interval: '30', active: true, is_public: false })
        setAlert(null)
      }, 1500)
    } catch (err: any) {
      setAlert({ type: 'error', message: err.message || 'Error al crear endpoint' })
    } finally {
      setLoading(false)
    }
  }

  if (!open) {
    return (
      <Button 
        onClick={() => setOpen(true)}
        className="bg-black hover:bg-gray-800 text-white"
      >
        <Plus className="w-4 h-4 mr-2" />
        Nuevo Endpoint
      </Button>
    )
  }

  return (
    <>
      <Button 
        onClick={() => setOpen(true)}
        className="bg-black hover:bg-gray-800 text-white"
      >
        <Plus className="w-4 h-4 mr-2" />
        Nuevo Endpoint
      </Button>
      
      <div className="fixed inset-0 z-50 bg-black/80 flex items-center justify-center p-4">
        <div className="bg-white rounded-lg shadow-xl w-full max-w-md p-6 relative">
          <button
            onClick={() => setOpen(false)}
            className="absolute right-4 top-4 rounded-sm opacity-70 hover:opacity-100"
          >
            <X className="h-4 w-4" />
          </button>
          
          <div className="mb-6">
            <h2 className="text-xl font-bold text-gray-900">Crear Nuevo Endpoint</h2>
          </div>
          
          {alert && (
            <Alert variant={alert.type === 'success' ? 'success' : 'destructive'} className="mb-4">
              {alert.type === 'success' ? <CheckCircle className="h-4 w-4" /> : <AlertCircle className="h-4 w-4" />}
              <AlertDescription>{alert.message}</AlertDescription>
            </Alert>
          )}

          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="id">ID</Label>
              <Input
                id="id"
                value={formData.id}
                onChange={(e) => setFormData(prev => ({ ...prev, id: e.target.value }))}
                placeholder="mi-endpoint"
                required
                disabled={loading}
              />
            </div>
            
            <div className="space-y-2">
              <Label htmlFor="name">Nombre</Label>
              <Input
                id="name"
                value={formData.name}
                onChange={(e) => setFormData(prev => ({ ...prev, name: e.target.value }))}
                placeholder="Mi Endpoint"
                required
                disabled={loading}
              />
            </div>
            
            <div className="space-y-2">
              <Label htmlFor="url">URL</Label>
              <Input
                id="url"
                type="url"
                value={formData.url}
                onChange={(e) => setFormData(prev => ({ ...prev, url: e.target.value }))}
                placeholder="https://ejemplo.com"
                required
                disabled={loading}
              />
            </div>
            
            <div className="space-y-2">
              <Label htmlFor="interval">Intervalo (segundos)</Label>
              <Input
                id="interval"
                type="number"
                min="10"
                value={formData.interval}
                onChange={(e) => setFormData(prev => ({ ...prev, interval: e.target.value }))}
                required
                disabled={loading}
              />
            </div>
            
            <div className="flex items-center space-x-4">
              <label className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={formData.active}
                  onChange={(e) => setFormData(prev => ({ ...prev, active: e.target.checked }))}
                  disabled={loading}
                  className="rounded border-gray-300"
                />
                <span className="text-sm">Activo</span>
              </label>
              
              <label className="flex items-center space-x-2">
                <input
                  type="checkbox"
                  checked={formData.is_public}
                  onChange={(e) => setFormData(prev => ({ ...prev, is_public: e.target.checked }))}
                  disabled={loading}
                  className="rounded border-gray-300"
                />
                <span className="text-sm">Público</span>
              </label>
            </div>
            
            <div className="flex justify-end space-x-2 pt-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => setOpen(false)}
                disabled={loading}
              >
                Cancelar
              </Button>
              <Button
                type="submit"
                className="bg-black hover:bg-gray-800 text-white"
                disabled={loading}
              >
                {loading ? 'Creando...' : 'Crear Endpoint'}
              </Button>
            </div>
          </form>
        </div>
      </div>
    </>
  )
}