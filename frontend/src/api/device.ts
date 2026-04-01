import http from './http'

export const listDevices = (params: Record<string, any>) =>
  http.get('/admin/devices', { params })
export const getDeviceStats = () => http.get('/admin/devices/stats')
export const deleteDevice = (id: number) => http.delete(`/admin/devices/${id}`)
