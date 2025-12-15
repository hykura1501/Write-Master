import { Metadata } from 'next';
import { WritingList } from '@/components/writing-list';
import { LevelTypeFilter } from '@/components/level-type-filter';
import { Pagination } from '@/components/pagination';
import { fetchWritingsList } from '@/lib/actions';

export const metadata: Metadata = {
  title: 'Writing Exercises',
  description: 'Practice your English writing skills with various exercises',
};

interface WritingPageProps {
  searchParams: Promise<{ 
    level_id?: string;
    type_id?: string;
    category_id?: string;
    limit?: string;
    offset?: string;
  }>;
}

export default async function WritingPage({ searchParams }: WritingPageProps) {
  const params = await searchParams;
  
  // Parse query parameters
  const levelId = params.level_id ? parseInt(params.level_id) : undefined;
  const typeId = params.type_id ? parseInt(params.type_id) : undefined;
  const categoryId = params.category_id ? parseInt(params.category_id) : undefined;
  const limit = params.limit ? parseInt(params.limit) : 9;
  const offset = params.offset ? parseInt(params.offset) : 0;

  // Only fetch writings if level_id and type_id are provided
  const shouldFetchWritings = levelId !== undefined && typeId !== undefined;

  let writings: Array<{
    id: number;
    title: string;
    category?: string | null;
    level?: string | null;
    type?: string | null;
    status?: string | null;
  }> = [];
  let pagination = null;
  
  if (shouldFetchWritings) {
    try {
      const result = await fetchWritingsList({
        level_id: levelId,
        type_id: typeId,
        category_id: categoryId,
        limit,
        offset,
      });
      console.log('Result:', result);
      // Backend returns: { data: [...], pagination: {...} }
      if (result && typeof result === 'object' && 'data' in result && 'pagination' in result) {
        writings = Array.isArray(result.data) ? result.data : [];
        pagination = result.pagination || null;
      } else if (Array.isArray(result)) {
        // Fallback: if backend returns array directly
        writings = result;
        pagination = null;
      } else {
        // Debug: log unexpected format
        console.warn('Unexpected response format:', result);
        writings = [];
        pagination = null;
      }
      
      // Debug pagination
      if (pagination) {
        console.log('Pagination found:', pagination);
      } else {
        console.log('No pagination in response');
      }
    } catch (error) {
      console.error('Error fetching writings:', error);
      writings = [];
      pagination = null;
    }
  }
  return (
    <div className="container mx-auto px-4 py-8">
      <div className="mb-8">
        <h1 className="text-4xl font-bold mb-2">Writing Exercises</h1>
        <p className="text-muted-foreground">
          Practice your English writing skills with various exercises
        </p>
      </div>

      <div className="mb-8">
        <LevelTypeFilter isIELTS={false} />
      </div>

      {shouldFetchWritings ? (
        <>
          <WritingList items={writings} isIELTS={false} />
          
          {pagination && (
            <Pagination
              pagination={pagination}
              basePath="/writing"
            />
          )}
          
          {writings.length === 0 && (
            <div className="text-center py-12">
              <p className="text-muted-foreground">
                No writings available for the selected level and type.
              </p>
            </div>
          )}
        </>
      ) : (
        <div className="text-center py-12">
          <p className="text-muted-foreground">
            Please select a level and type to view available writings.
          </p>
        </div>
      )}
    </div>
  );
}
