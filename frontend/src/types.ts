export type ContentType = 'novel' | 'comic'

export interface Work {
  id: number
  title: string
  cover_url: string | null
  description: string
  author_name: string
  category: string | null
  content_type: ContentType
  status: 'draft' | 'published'
  view_count: number
  favorite_count: number
  created_at: string
  updated_at: string
}

export interface CatalogItem {
  id: number
  title: string
  sort_order: number
  published_at: string | null
  content_type: ContentType
}

export interface Chapter extends CatalogItem {
  book_id: number
  content: string
  word_count: number
}

export interface ComicPage {
  id: number
  episode_id: number
  image_url: string
  page_order: number
}

export interface ComicEpisode extends CatalogItem {
  book_id: number
  pages: ComicPage[]
}
