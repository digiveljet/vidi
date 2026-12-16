// Install before mounting Vue so every API caller (including previews and
// poster refreshes) handles expired sessions before attempting JSON parsing.
export function installSessionFetchGuard(scope = window) {
  const originalFetch = scope.fetch.bind(scope)
  let navigating = false
  scope.fetch = async (input, init) => {
    const url = new URL(typeof input === 'string' || input instanceof URL ? input : input.url, scope.location.href)
    if (url.origin !== scope.location.origin || !url.pathname.startsWith('/api/')) {
      return originalFetch(input, init)
    }
    // Do not follow a proxy's login redirect as an API request. Full navigation
    // through the same current page lets the sign-in proxy perform the login.
    const response = await originalFetch(input, { ...init, redirect: 'manual' })
    const contentType = response.headers.get('content-type') || ''
    if (response.status === 401 || response.type === 'opaqueredirect' ||
        (response.status >= 300 && response.status < 400) || response.redirected ||
        /(?:text\/html|application\/xhtml\+xml)/i.test(contentType)) {
      if (!navigating) {
        navigating = true
        scope.location.assign(scope.location.origin + scope.location.pathname + scope.location.search + scope.location.hash)
      }
      throw new Error('Session expired. Redirecting to sign in…')
    }
    return response
  }
}
