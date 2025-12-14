'use server';

import { revalidateTag } from 'next/cache';
import { apiClient } from '@/lib/api';
import type { 
  WritingResponse, 
  SentenceResponse, 
  WritingListItem,
  PaginatedResponse,
  VocabularyResponse
} from '@/lib/types';

// Server actions for revalidation
export async function revalidateWriting(id: number) {
  'use server';
  revalidateTag(`writing-${id}`, 'max');
}

export async function revalidateIELTSWriting(id: number) {
  'use server';
  revalidateTag(`ielts-writing-${id}`, 'max');
}

export async function revalidateSentences(level: string, category?: string | number) {
  'use server';
  revalidateTag(`sentences-${level}-${category || 'all'}`, 'max');
}

// Server actions for fetching data (can be used in server components)
export async function fetchWriting(id: number): Promise<WritingResponse> {
  const response = await apiClient.get<WritingResponse>('/api/v1/writings', {
    queries: { id: id.toString() },
    next: { tags: [`writing-${id}`] }
  });
  return response;
}

export async function fetchIELTSWriting(id: number): Promise<WritingResponse> {
  const response = await apiClient.get<WritingResponse>('/api/v1/ielts/writings', {
    queries: { id: id.toString() },
    next: { tags: [`ielts-writing-${id}`] }
  });
  return response;
}

// Server actions for fetching vocabularies separately
export async function fetchWritingVocabs(id: number): Promise<VocabularyResponse[]> {
  const response = await apiClient.get<VocabularyResponse[]>('/api/v1/writings/vocab', {
    queries: { id: id.toString() },
    next: { tags: [`writing-vocab-${id}`] }
  });
  return response;
}

export async function fetchIELTSWritingVocabs(id: number): Promise<VocabularyResponse[]> {
  const response = await apiClient.get<VocabularyResponse[]>('/api/v1/ielts/writings/vocab', {
    queries: { id: id.toString() },
    next: { tags: [`ielts-writing-vocab-${id}`] }
  });
  return response;
}

export async function fetchSentences(
  level: string, 
  category?: string | number
): Promise<SentenceResponse[]> {
  const formData = new URLSearchParams();
  formData.append('level', level);
  if (category) {
    formData.append('category', String(category));
  }

  const response = await fetch(
    `${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/v2/sentences`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded',
      },
      body: formData.toString(),
      next: { tags: [`sentences-${level}-${category || 'all'}`] },
    }
  );

  if (!response.ok) {
    throw new Error(`Failed to fetch sentences for level ${level}`);
  }

  return response.json();
}

// Server actions for fetching lists
export async function fetchWritingsList(params?: {
  level_id?: number;
  type_id?: number;
  category_id?: number;
  limit?: number;
  offset?: number;
}): Promise<PaginatedResponse<WritingListItem> | WritingListItem[]> {
  const queries: Record<string, string | number> = {};
  if (params?.level_id) queries.level_id = params.level_id;
  if (params?.type_id) queries.type_id = params.type_id;
  if (params?.category_id) queries.category_id = params.category_id;
  if (params?.limit) queries.limit = params.limit;
  if (params?.offset) queries.offset = params.offset;

  const response = await apiClient.get<PaginatedResponse<WritingListItem> | WritingListItem[]>('/api/v1/writings/list', {
    queries,
    next: { tags: ['writings-list'] }
  });
  
  return response;
}

export async function fetchIELTSWritingsList(params?: {
  level_id?: number;
  type_id?: number;
  category_id?: number;
  limit?: number;
  offset?: number;
}): Promise<PaginatedResponse<WritingListItem> | WritingListItem[]> {
  const queries: Record<string, string | number> = {};
  if (params?.level_id) queries.level_id = params.level_id;
  if (params?.type_id) queries.type_id = params.type_id;
  if (params?.category_id) queries.category_id = params.category_id;
  if (params?.limit) queries.limit = params.limit;
  if (params?.offset) queries.offset = params.offset;

  const response = await apiClient.get<PaginatedResponse<WritingListItem> | WritingListItem[]>('/api/v1/ielts/writings/list', {
    queries,
    next: { tags: ['ielts-writings-list'] }
  });
  
  return response;
}
