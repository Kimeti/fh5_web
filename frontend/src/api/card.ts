import http from './http'

// Card Types
export const listCardTypes = () => http.get('/admin/card-types')
export const createCardType = (data: { name: string; description: string }) =>
  http.post('/admin/card-types', data)
export const updateCardType = (id: number, data: { name: string; description: string }) =>
  http.put(`/admin/card-types/${id}`, data)
export const deleteCardType = (id: number) => http.delete(`/admin/card-types/${id}`)

// Cards
export const listCards = (params: Record<string, any>) =>
  http.get('/admin/cards', { params })
export const batchGenerateCards = (data: {
  card_type_id: number
  count: number
  max_uses: number
  prefix: string
  duration: string
}) => http.post('/admin/cards/batch', data)
export const toggleCardStatus = (id: number) => http.put(`/admin/cards/${id}/toggle`)
export const deleteCard = (id: number) => http.delete(`/admin/cards/${id}`)
export const batchDeleteCards = (ids: number[]) => http.post('/admin/cards/batch-delete', { ids })
