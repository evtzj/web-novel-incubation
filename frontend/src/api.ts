import type { CatalogItem, Chapter, ComicEpisode, ContentType, Work } from './types'

async function request<T>(path: string): Promise<T> {
  const response = await fetch(`/api${path}`)
  if (!response.ok) throw new Error(`API request failed: ${response.status}`)
  return response.json() as Promise<T>
}

export const api = {
  works: (type?: ContentType) => request<Work[]>(`/works${type ? `?content_type=${type}` : ''}`),
  rankings: (type?: ContentType) => request<Work[]>(`/rankings?limit=5${type ? `&content_type=${type}` : ''}`),
  work: (id: number) => request<Work>(`/works/${id}`),
  catalog: (id: number) => request<CatalogItem[]>(`/works/${id}/catalog`),
  chapter: (id: number) => request<Chapter>(`/chapters/${id}`),
  comicEpisode: (id: number) => request<ComicEpisode>(`/comic-episodes/${id}`),
}
