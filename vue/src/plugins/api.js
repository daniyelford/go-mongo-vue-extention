
import axios from 'axios'

import {
  getToken,
  getRefreshToken,
  setToken,
  setTokens,
  removeTokens as clearStoredTokens
} from '@/plugins/authStorage'

const isExtension =
  import.meta.env.MODE === 'extension' ||
  import.meta.env.VITE_EXTENSION === 'true'

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ||
  (isExtension
    ? 'http://127.0.0.1:3000/api'
    : '/api')

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 5000
})

api.interceptors.response.use(
  response => response,
  error => {
    if (error.response) {
      console.error('API Error Response:', {
        status: error.response.status,
        data: error.response.data,
        url: error.config?.url,
        method: error.config?.method
      })
    } else if (error.request) {
      console.error('API No Response:', error.request)
    } else {
      console.error('API Setup Error:', error.message)
    }

    return Promise.reject(error)
  }
)

let sessionExpiredHandled = false

export async function resetSessionExpiredState() {
  sessionExpiredHandled = false
}

async function handleSessionExpired() {
  if (sessionExpiredHandled) return

  sessionExpiredHandled = true

  try {
    await clearStoredTokens()

    if (isExtension) {
      window.dispatchEvent(
        new CustomEvent('session-expired')
      )
      return
    }

    const { default: router } = await import('@/router')

    if (router.currentRoute.value.name !== 'login') {
      await router.replace({ name: 'login' })
    }
  } catch (error) {
    console.error('Session expiration handling failed:', error)
  }
}

async function validateToken(token) {
  const response = await api.get('/auth/validate', {
    headers: {
      Authorization: `Bearer ${token}`
    }
  })

  return response.data
}

async function refreshAccessToken(refreshToken) {
  const response = await api.post(
    '/token/refresh',
    { refreshToken },
    {
      headers: {
        'Content-Type': 'application/json'
      }
    }
  )

  const accessToken = response.data?.accessToken
  const newRefreshToken = response.data?.refreshToken

  if (!accessToken) {
    throw new Error('Refresh token did not return an access token')
  }

  if (newRefreshToken) {
    await setTokens(accessToken, newRefreshToken)
  } else {
    await setToken(accessToken)
  }

  return accessToken
}

async function getValidAccessToken() {
  let token = await getToken()

  if (!token) {
    return {
      token: null,
      error: 'NO_TOKEN'
    }
  }

  const refreshToken = await getRefreshToken()

  try {
    const validation = await validateToken(token)

    if (!validation?.expired) {
      return {
        token,
        validation
      }
    }
  } catch (error) {
    if (error.response?.status !== 401) {
      return {
        token,
        error: 'VALIDATION_FAILED',
        message: error.message
      }
    }
  }

  if (!refreshToken) {
    await handleSessionExpired()

    return {
      token: null,
      error: 'SESSION_EXPIRED'
    }
  }

  try {
    token = await refreshAccessToken(refreshToken)

    const validation = await validateToken(token)

    if (validation?.expired) {
      throw new Error('New access token is expired')
    }

    return {
      token,
      validation
    }
  } catch (error) {
    await handleSessionExpired()

    return {
      token: null,
      error: 'SESSION_EXPIRED',
      message: error.message
    }
  }
}

export async function sendApi({
  method = 'get',
  url = '',
  data = {},
  headers = {},
  autoCheckToken = false
}) {
  try {
    let token = null

    if (autoCheckToken) {
      const auth = await getValidAccessToken()

      if (auth.error === 'VALIDATION_FAILED') {
        return {
          error: true,
          code: auth.error,
          message: auth.message
        }
      }

      if (!auth.token) {
        return {
          error: true,
          code: auth.error,
          message: auth.message || 'Authentication required'
        }
      }

      token = auth.token

      if (
        method.toLowerCase() === 'get' &&
        url.replace(/\/+$/, '') === '/auth/validate'
      ) {
        return auth.validation
      }
    }

    const requestHeaders = {
      ...headers
    }

    if (autoCheckToken && token) {
      requestHeaders.Authorization = `Bearer ${token}`
    }

    const response = await api({
      method,
      url,
      data,
      headers: requestHeaders
    })

    return response.data

  } catch (error) {
    if (
      autoCheckToken &&
      error.response?.status === 401
    ) {
      await handleSessionExpired()
    }

    console.error('API Error:', error)

    return {
      error: true,
      message: error.response?.data || error.message
    }
  }
}

export async function removeTokensOut() {
  await handleSessionExpired()
}

export default api
