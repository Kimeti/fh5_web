import http from './http'

export const login = (username: string, password: string) =>
  http.post('/login', { username, password })

export const getAdminInfo = () => http.get('/admin/info')
