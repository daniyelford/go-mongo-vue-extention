chrome.runtime.onInstalled.addListener(() => {
  chrome.sidePanel.setOptions({
    path: 'index.html#/login',
    enabled: true
  }).catch(console.error)
})
