import axios from 'axios'

const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

apiClient.interceptors.response.use(
  (res) => res.data.data,
  (err) => {
    const errorData = err.response?.data?.error ?? {}
    const { code, message, retryable } = errorData
    return Promise.reject({ code, message, retryable })
  },
)

export default apiClient
