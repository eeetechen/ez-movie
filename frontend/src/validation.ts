export function isValidDownloaderHost(raw: string): boolean {
  const value = raw.trim()
  if (!value) {
    return false
  }
  if (value.includes('#') || value.includes('?')) {
    return false
  }
  let parsed: URL
  try {
    parsed = new URL(value)
  } catch {
    return false
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    return false
  }
  if (!parsed.hostname) {
    return false
  }
  if (parsed.username !== '' || parsed.password !== '') {
    return false
  }
  if (parsed.search !== '' || parsed.hash !== '') {
    return false
  }
  // Reject trailing colon with no port (e.g. http://nas.local:)
  const afterScheme = value.slice(parsed.protocol.length + 2)
  const authority = afterScheme.split('/')[0] ?? ''
  if (authority.endsWith(':')) {
    return false
  }
  if (parsed.port !== '') {
    const portNum = Number(parsed.port)
    if (!Number.isInteger(portNum) || portNum < 1 || portNum > 65535) {
      return false
    }
  }
  return true
}

export function isValidLibraryDir(raw: string): boolean {
  const value = raw.trim()
  if (!value) {
    return false
  }
  if (!value.startsWith('/')) {
    return false
  }
  if (value.includes('\0')) {
    return false
  }
  return true
}

export function isValidPort(raw: string | number): boolean {
  const str = typeof raw === 'number' ? String(raw) : raw.trim()
  if (!/^\d+$/.test(str)) {
    return false
  }
  const num = Number(str)
  return Number.isInteger(num) && num >= 1 && num <= 65535
}
