
const isExtension =
  import.meta.env.MODE === 'extension' ||
  import.meta.env.VITE_EXTENSION === 'true'

function hasExtensionStorage() {
  return (
    isExtension &&
    typeof chrome !== 'undefined' &&
    Boolean(chrome.storage?.local)
  )
}

export async function getToken() {
  if (hasExtensionStorage()) {
    const result = await chrome.storage.local.get('jwt')
    return result.jwt || null
  }

  return localStorage.getItem('jwt')
}

export async function getRefreshToken() {
  if (hasExtensionStorage()) {
    const result = await chrome.storage.local.get('refresh')
    return result.refresh || null
  }

  return localStorage.getItem('refresh')
}

export async function setToken(token) {
  if (hasExtensionStorage()) {
    await chrome.storage.local.set({ jwt: token })
    return
  }

  localStorage.setItem('jwt', token)
}

export async function setTokens(jwt, refresh) {
  if (hasExtensionStorage()) {
    await chrome.storage.local.set({
      jwt,
      refresh
    })
    return
  }

  localStorage.setItem('jwt', jwt)
  localStorage.setItem('refresh', refresh)
}

export async function removeTokens() {
  if (hasExtensionStorage()) {
    await chrome.storage.local.remove([
      'jwt',
      'refresh'
    ])
    return
  }

  localStorage.removeItem('jwt')
  localStorage.removeItem('refresh')
}
