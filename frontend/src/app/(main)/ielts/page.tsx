import { Metadata } from 'next';
import { WritingList } from '@/components/writing-list';
import { LevelTypeFilter } from '@/components/level-type-filter';
import { Pagination } from '@/components/pagination';
import { fetchIELTSWritingsList } from '@/lib/actions';

export const metadata: Metadata = {
  title: 'IELTS Writing Exercises',
  description: 'Practice IELTS writing tasks with Task 1 and Task 2 exercises',
};

interface IELTSPageProps {
  searchParams: Promise<{ 
    level_id?: string;
    type_id?: string;
    category_id?: string;
    limit?: string;
    offset?: string;
  }>;
}

export default async function IELTSPage({ searchParams }: IELTSPageProps) {
  const params = await searchParams;
  
  // Parse query parameters
  const levelId = params.level_id ? parseInt(params.level_id) : undefined;
  const typeId = params.type_id ? parseInt(params.type_id) : undefined;
  const categoryId = params.category_id ? parseInt(params.category_id) : undefined;
  const limit = params.limit ? parseInt(params.limit) : 9;
  const offset = params.offset ? parseInt(params.offset) : 0;

  // Only fetch writings if level_id and type_id are provided
  const shouldFetchWritings = levelId !== undefined && typeId !== undefined;

  let ieltsWritings: Array<{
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
      const result = await fetchIELTSWritingsList({
        level_id: levelId,
        type_id: typeId,
        category_id: categoryId,
        limit,
        offset,
      });
      // Handle both array response and PaginatedResponse
      if (Array.isArray(result)) {
        ieltsWritings = result;
        pagination = null;
      } else if (result && typeof result === 'object' && 'data' in result) {
        ieltsWritings = result.data || [];
        pagination = result.pagination || null;
      } else {
        ieltsWritings = [];
        pagination = null;
      }
    } catch (error) {
      console.error('Error fetching IELTS writings:', error);
      ieltsWritings = [];
      pagination = null;
    }
  }
  
  return (
    <div className="container mx-auto px-4 py-8">
      <div className="mb-8">
        <h1 className="text-4xl font-bold mb-2">IELTS Writing Exercises</h1>
        <p className="text-muted-foreground">
          Practice IELTS writing tasks with Task 1 and Task 2 exercises
        </p>
      </div>

      <div className="mb-8">
        <LevelTypeFilter isIELTS={true} />
      </div>

      {shouldFetchWritings ? (
        <>
          <WritingList items={ieltsWritings} isIELTS={true} />
          
          {pagination && (
            <Pagination
              pagination={pagination}
              basePath="/ielts"
            />
          )}
          
          {ieltsWritings.length === 0 && (
            <div className="text-center py-12">
              <p className="text-muted-foreground">
                No IELTS writings available for the selected level and type.
              </p>
            </div>
          )}
        </>
      ) : (
        <div className="text-center py-12">
          <p className="text-muted-foreground">
            Please select a level and type to view available IELTS writings.
          </p>
        </div>
      )}
    </div>
  );
}

