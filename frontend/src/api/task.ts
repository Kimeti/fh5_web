import http from './http'

// Front-end APIs
export const verifyCard = (code: string) => http.post('/verify', { code })
export const submitTask = (data: {
  code: string
  account: string
  password: string
  purchase_quantity: number
}) => http.post('/submit', data)
export const getTaskStatus = (id: number) => http.get(`/task/${id}`)
export const getTasksByCard = (code: string) => http.get('/tasks', { params: { code } })

// Admin APIs
export const listAllTasks = (params: Record<string, any>) =>
  http.get('/admin/tasks', { params })
