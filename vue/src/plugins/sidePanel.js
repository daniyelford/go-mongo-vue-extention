
export async function openSidePanel(route = '/login') {
  if (
    typeof chrome === 'undefined' ||
    !chrome.sidePanel ||
    !chrome.windows
  ) {
    throw new Error('Chrome Side Panel API is unavailable')
  }

  const windowId = chrome.windows.WINDOW_ID_CURRENT

  await chrome.sidePanel.setOptions({
    path: `index.html#${route}`,
    enabled: true
  })

  await chrome.sidePanel.open({ windowId })
}
