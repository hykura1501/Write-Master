// API Response type - can be the data itself or a wrapper
export type ApiResponse<T> = T;

// Writing API Types
export interface WritingResponse {
  id: number;
  title: string;
  paragraph: string;
  vocabs: VocabularyResponse[];
  segment: string[];
}

export interface VocabularyResponse {
  id: number;
  keyword: string;
  type: string;
  details: {
    meaning: string;
    pronunciation: string;
  };
  example: string;
  status: string | null;
}

export interface SentenceResponse {
  id: number;
  text: string;
}

export interface WritingListItem {
  id: number;
  title: string;
  category?: string | null;
  level?: string | null;
  type?: string | null;
  status?: string | null;
}

export interface PaginationInfo {
  totalItems: number;
  totalPages: number;
  limit: number;
  offset: number;
  hasNext: boolean;
  hasPrevious: boolean;
}

export interface PaginatedResponse<T> {
  data: T[];
  pagination: PaginationInfo;
}

// Auth Types
export interface User {
  id: number;
  email: string;
  name?: string | null;
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  access_token: string;
  refresh_token: string;
  user: User;
}
