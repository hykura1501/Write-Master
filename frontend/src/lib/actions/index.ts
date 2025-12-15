"use server";

import { apiClient } from "@/lib/api";
import type {
  WritingResponse,
  SentenceResponse,
  WritingListItem,
  PaginatedResponse,
  VocabularyResponse,
} from "@/lib/types/types";

// Server actions for fetching data (can be used in server components)
export async function fetchWriting(id: number): Promise<WritingResponse> {
  const response = await apiClient.get<WritingResponse>("/api/v1/writings", {
    queries: { id: id.toString() },
    next: { tags: [`writing-${id}`] },
  });
  return response;
}

export async function fetchIELTSWriting(id: number): Promise<WritingResponse> {
  const response = await apiClient.get<WritingResponse>(
    "/api/v1/ielts/writings",
    {
      queries: { id: id.toString() },
      next: { tags: [`ielts-writing-${id}`] },
    }
  );
  return response;
}

// Server actions for fetching vocabularies separately
export async function fetchWritingVocabs(
  id: number
): Promise<VocabularyResponse[]> {
  const response = await apiClient.get<VocabularyResponse[]>(
    "/api/v1/writings/vocab",
    {
      queries: { id: id.toString() },
      next: { tags: [`writing-vocab-${id}`] },
    }
  );
  return response;
}

export async function fetchIELTSWritingVocabs(
  id: number
): Promise<VocabularyResponse[]> {
  const response = await apiClient.get<VocabularyResponse[]>(
    "/api/v1/ielts/writings/vocab",
    {
      queries: { id: id.toString() },
      next: { tags: [`ielts-writing-vocab-${id}`] },
    }
  );
  return response;
}

// Server actions for fetching lists
export async function fetchWritingsList(params: {
  level_id?: number;
  type_id?: number;
  category_id?: number;
  limit?: number;
  offset?: number;
}): Promise<PaginatedResponse<WritingListItem> | WritingListItem[]> {
  const response = await apiClient.get<
    PaginatedResponse<WritingListItem> | WritingListItem[]
  >("/api/v1/writings/list", {
    queries: params as Record<string, string | number>,
    next: { tags: ["writings-list"] },
  });
  return response;
}

export async function fetchIELTSWritingsList(params: {
  level_id?: number;
  type_id?: number;
  category_id?: number;
  limit?: number;
  offset?: number;
}): Promise<PaginatedResponse<WritingListItem> | WritingListItem[]> {
  const response = await apiClient.get<
    PaginatedResponse<WritingListItem> | WritingListItem[]
  >("/api/v1/ielts/writings/list", {
    queries: params as Record<string, string | number>,
    next: { tags: ["ielts-writings-list"] },
  });
  return response;
}

// Server action for fetching sentences
export async function fetchSentences(
  level: string,
  category: string | number
): Promise<SentenceResponse[]> {
  const response = await apiClient.get<SentenceResponse[]>("/api/v1/sentence", {
    queries: { level, category },
    next: { tags: ["sentences"] },
  });
  return response;
}
