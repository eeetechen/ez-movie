export type DownloaderType = 'qbittorrent' | 'transmission'
export type LinkMethod = 'hardlink' | 'copy'
export type LanguageCode = 'zh' | 'en'
export type MediaType = 'movie' | 'tv'
export type DownloadStatus = 'queued' | 'downloading' | 'organizing' | 'completed' | 'failed'

export interface DownloaderInput {
  type: DownloaderType
  host: string
  username: string
  password?: string
}

export interface DownloaderView {
  type: DownloaderType
  host: string
  username: string
}

export interface SettingsView {
  port: number
  downloader: DownloaderView
  libraryDir: string
  language: LanguageCode | ''
  linkMethod: LinkMethod
  mteamApiKey?: string
  tmdbApiKey?: string
}

export interface ConfigState {
  setupRequired: boolean
  requiresRestart?: boolean
  settings: SettingsView
}

export interface SettingsUpdate {
  port: number
  downloader: DownloaderInput
  libraryDir: string
  language: LanguageCode
  linkMethod: LinkMethod
  mteamApiKey?: string
  tmdbApiKey?: string
}

export interface TestDownloaderResponse {
  connected: boolean
}

export interface TMDBCard {
  cardId: string
  tmdbType: MediaType
  tmdbId: number
  title: string
  year: number | null
  posterPath: string | null
}

export interface CandidateStatus {
  seeders: number
  leechers: number
  timesCompleted: number
  discount: string
  discountEndTime: string
  status: string
}

export interface CandidateSummary {
  id: string
  name: string
  smallDescr: string
  size: string
  category: string
  labelsNew: string[]
  status: CandidateStatus
}

export interface SearchResult {
  tmdbCard: TMDBCard
  candidates: CandidateSummary[]
}

export interface CardDetail {
  tmdbCard: TMDBCard
  synopsis: string
  candidates: CandidateSummary[]
  downloadAvailable: boolean
}

export interface QuotaInfo {
  uploaded: string
  downloaded: string
  expectedSize: string
  projectedRatio: number | null
}

export interface ConfirmRequiredDetails {
  cardId: string
  quota: QuotaInfo
}

export interface DownloadError {
  code: string
  message: string
}

export interface Download {
  id: string
  cardId: string
  title: string
  torrentName: string
  progress: number
  status: DownloadStatus
  linkMethod: LinkMethod | null
  createdAt: string
  updatedAt: string
  error: DownloadError | null
}

export interface ApiErrorEnvelope {
  error?: {
    code?: string
    message?: string
    details?: ConfirmRequiredDetails
  }
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details?: ConfirmRequiredDetails
  readonly isNetwork: boolean

  constructor(
    status: number,
    code: string,
    message: string,
    details?: ConfirmRequiredDetails,
    isNetwork = false,
  ) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
    this.isNetwork = isNetwork
  }
}

export function isApiError(err: unknown): err is ApiError {
  return err instanceof ApiError
}

async function requestJson<T>(
  path: string,
  options: { method?: string; body?: unknown; signal?: AbortSignal } = {},
): Promise<T> {
  const headers: Record<string, string> = {
    Accept: 'application/json',
  }
  const init: RequestInit = {
    method: options.method ?? 'GET',
    headers,
    signal: options.signal,
  }
  if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    init.body = JSON.stringify(options.body)
  }

  let response: Response
  try {
    response = await fetch(path, init)
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw err
    }
    throw new ApiError(0, 'network', 'Network request failed', undefined, true)
  }

  let parsed: unknown = null
  const contentType = response.headers.get('content-type') ?? ''
  if (contentType.includes('application/json')) {
    try {
      parsed = await response.json()
    } catch {
      parsed = null
    }
  } else {
    try {
      const text = await response.text()
      if (text) {
        parsed = JSON.parse(text)
      }
    } catch {
      parsed = null
    }
  }

  if (!response.ok) {
    const envelope = (parsed && typeof parsed === 'object' ? parsed : {}) as ApiErrorEnvelope
    const code = typeof envelope.error?.code === 'string' ? envelope.error.code : 'internal_error'
    const message = typeof envelope.error?.message === 'string' ? envelope.error.message : response.statusText
    const details = envelope.error?.details
    throw new ApiError(response.status, code, message, details, false)
  }

  return parsed as T
}

export function getConfig(signal?: AbortSignal): Promise<ConfigState> {
  return requestJson<ConfigState>('/api/config', { signal })
}

export function putConfig(payload: SettingsUpdate): Promise<ConfigState> {
  return requestJson<ConfigState>('/api/config', {
    method: 'PUT',
    body: payload,
  })
}

export function testDownloader(downloader: DownloaderInput): Promise<TestDownloaderResponse> {
  return requestJson<TestDownloaderResponse>('/api/config/test-downloader', {
    method: 'POST',
    body: { downloader },
  })
}

export function getDiscover(max: number, signal?: AbortSignal): Promise<TMDBCard[]> {
  const params = new URLSearchParams({ max: String(max) })
  return requestJson<TMDBCard[]>(`/api/discover?${params.toString()}`, { signal })
}

export function postSearch(q: string, signal?: AbortSignal): Promise<SearchResult[]> {
  return requestJson<SearchResult[]>('/api/search', {
    method: 'POST',
    body: { q },
    signal,
  })
}

export function getCardDetail(
  tmdbType: MediaType,
  tmdbId: number | string,
  signal?: AbortSignal,
): Promise<CardDetail> {
  return requestJson<CardDetail>(`/api/card/${encodeURIComponent(tmdbType)}/${encodeURIComponent(String(tmdbId))}`, {
    signal,
  })
}

export function postDownload(cardId: string): Promise<Download> {
  return requestJson<Download>('/api/download', {
    method: 'POST',
    body: { cardId },
  })
}

export function postDownloadConfirm(cardId: string): Promise<Download> {
  return requestJson<Download>('/api/download/confirm', {
    method: 'POST',
    body: { cardId },
  })
}

export function getDownloads(signal?: AbortSignal): Promise<Download[]> {
  return requestJson<Download[]>('/api/downloads', { signal })
}

export function posterUrl(posterPath: string | null | undefined): string | null {
  if (!posterPath) {
    return null
  }
  return `/api/img?path=${encodeURIComponent(posterPath)}`
}
