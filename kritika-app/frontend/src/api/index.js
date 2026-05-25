import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  withCredentials: true,
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      window.dispatchEvent(new CustomEvent('unauthorized'))
    }
    return Promise.reject(err)
  }
)

export const auth = {
  register: (data) => api.post('/auth/register', data),
  login: (data) => api.post('/auth/login', data),
  logout: () => api.post('/auth/logout'),
  me: () => api.get('/auth/me'),
}

export const media = {
  list: (params) => api.get('/media', { params }),
  get: (id) => api.get(`/media/${id}`),
  create: (data) => api.post('/media', data),
  update: (id, data) => api.put(`/media/${id}`, data),
  delete: (id) => api.delete(`/media/${id}`),
  uploadCover: (id, formData) =>
    api.post(`/media/${id}/cover`, formData, { headers: { 'Content-Type': 'multipart/form-data' } }),
  listReviews: (id, params) => api.get(`/media/${id}/reviews`, { params }),
  createReview: (id, data) => api.post(`/media/${id}/reviews`, data),
  getAdaptations: (id) => api.get(`/media/${id}/adaptations`),
  addAdaptation: (id, data) => api.post(`/media/${id}/adaptations`, data),
  updateAdaptation: (id, aid, data) => api.put(`/media/${id}/adaptations/${aid}`, data),
  removeAdaptation: (id, aid) => api.delete(`/media/${id}/adaptations/${aid}`),
}

export const reviews = {
  get: (id) => api.get(`/reviews/${id}`),
  update: (id, data) => api.put(`/reviews/${id}`, data),
  delete: (id) => api.delete(`/reviews/${id}`),
  like: (id) => api.post(`/reviews/${id}/like`),
  unlike: (id) => api.delete(`/reviews/${id}/like`),
}

export const users = {
  get: (usernameOrId) => api.get(`/users/${usernameOrId}`),
  getUserReviews: (usernameOrId, params) => api.get(`/users/${usernameOrId}/reviews`, { params }),
  updateMe: (data) => api.put('/users/me', data),
  uploadAvatar: (formData) =>
    api.post('/users/me/avatar', formData, { headers: { 'Content-Type': 'multipart/form-data' } }),
  exportReviews: () => api.get('/users/me/reviews/export', { responseType: 'blob' }),
  follow: (id) => api.post(`/users/${id}/follow`),
  unfollow: (id) => api.delete(`/users/${id}/follow`),
  followers: (id, params) => api.get(`/users/${id}/followers`, { params }),
  following: (id, params) => api.get(`/users/${id}/following`, { params }),
}

export const admin = {
  listUsers: (params) => api.get('/admin/users', { params }),
  updateUser: (id, data) => api.put(`/admin/users/${id}`, data),
  blockUser: (id) => api.post(`/admin/users/${id}/block`),
  unblockUser: (id) => api.delete(`/admin/users/${id}/block`),
  listPendingReviews: (params) => api.get('/admin/reviews', { params }),
  moderateReview: (id, action) => api.put(`/admin/reviews/${id}/moderate`, { action }),
}

export const genres = {
  list: () => api.get('/genres'),
  create: (data) => api.post('/genres', data),
}

export const authors = {
  list: (params) => api.get('/authors', { params }),
  create: (data) => api.post('/authors', data),
}

export const feed = {
  get: (params) => api.get('/feed', { params }),
}

export const stats = {
  top: (params) => api.get('/stats/top', { params }),
}

export default api
