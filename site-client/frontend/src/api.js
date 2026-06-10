import { ElMessage } from 'element-plus'

export async function request(url, options = {}) {
  const token = localStorage.getItem('zz_token') || ''
  const headers = {
    'Content-Type': 'application/json',
    ...options.headers
  }
  const queryDomain = new URLSearchParams(location.search).get('domain')
  if (queryDomain) localStorage.setItem('zz_site_domain', queryDomain)
  const siteDomain = localStorage.getItem('zz_site_domain') || ''
  if (siteDomain) headers['X-Site-Domain'] = siteDomain
  if (token) headers.Authorization = `Bearer ${token}`
  let res
  try {
    res = await fetch(url, { ...options, headers })
  } catch (e) {
    ElMessage.error('网络连接失败，请检查服务是否运行')
    return { code: 500, msg: e.message || '网络连接失败' }
  }
  const data = await res.json().catch(() => ({ code: res.status, msg: '服务响应解析失败' }))
  if (data.code === 401 && !url.startsWith('/api/h5/')) {
    localStorage.removeItem('zz_token')
    location.href = '/login'
    return data
  }
  if (data.code && data.code !== 200 && !options.silent) {
    ElMessage.error(data.msg || '请求失败')
  }
  return data
}

export function post(url, body = {}) {
  return request(url, { method: 'POST', body: JSON.stringify(body) })
}

export const getPermissions = () => request('/api/permissions', { silent: true })
