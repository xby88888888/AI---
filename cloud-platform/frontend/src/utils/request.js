import axios from 'axios'

const request = axios.create({
  baseURL: '',
  timeout: 650000
})

request.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

request.interceptors.response.use(
  response => formatResponseTime(response.data),
  error => {
    if (error.response?.status === 401) {
      const role = localStorage.getItem('role')
      localStorage.clear()
      window.location.href = role === 'zhanzhang' ? '/#/zz/login' : '/#/admin/login'
    }
    return Promise.reject(error)
  }
)

function formatResponseTime(value) {
  if (Array.isArray(value)) return value.map(formatResponseTime)
  if (!value || typeof value !== 'object') return value
  Object.keys(value).forEach(key => {
    const item = value[key]
    if (key === 'installed') localStorage.setItem('installed', item ? '1' : '0')
    if (typeof item === 'string' && isTimeKey(key) && isISOTime(item)) {
      value[key] = formatDateTime(item)
    } else if (item && typeof item === 'object') {
      value[key] = formatResponseTime(item)
    }
  })
  return value
}

function isTimeKey(key) {
  return key.endsWith('_at') || key.endsWith('_time') || key.endsWith('_exp') || key === 'expire_time'
}

function isISOTime(value) {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z?$/.test(value)
}

function formatDateTime(value) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  const pad = n => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

export default request
