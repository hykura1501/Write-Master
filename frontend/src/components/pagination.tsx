'use client';

import { useRouter, useSearchParams } from 'next/navigation';
import { Button } from '@/components/ui/button';
import type { PaginationInfo } from '@/lib/types/types';

interface PaginationProps {
  pagination: PaginationInfo;
  basePath?: string;
}

export function Pagination({ 
  pagination,
  basePath = ''
}: PaginationProps) {
  const router = useRouter();
  const searchParams = useSearchParams();
  
  const { totalItems, totalPages, limit, offset, hasNext, hasPrevious } = pagination;
  const currentPage = Math.floor(offset / limit) + 1;
  const startItem = totalItems > 0 ? offset + 1 : 0;
  const endItem = Math.min(offset + limit, totalItems);
  
  // Don't show pagination if only one page or no items
  if (totalPages <= 1 || totalItems === 0) {
    return null;
  }

  const handlePageChange = (direction: 'next' | 'prev' | number) => {
    const params = new URLSearchParams(searchParams.toString());
    let newOffset: number;
    
    if (typeof direction === 'number') {
      newOffset = (direction - 1) * limit;
    } else if (direction === 'next') {
      newOffset = offset + limit;
    } else {
      newOffset = Math.max(0, offset - limit);
    }
    
    if (newOffset === 0) {
      params.delete('offset');
    } else {
      params.set('offset', newOffset.toString());
    }
    
    const queryString = params.toString();
    const url = queryString 
      ? `${basePath}?${queryString}`
      : basePath;
    
    router.push(url);
    
    // Scroll to top
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const getVisiblePages = () => {
    const delta = 2;
    const range = [];
    const rangeWithDots = [];

    for (
      let i = Math.max(2, currentPage - delta);
      i <= Math.min(totalPages - 1, currentPage + delta);
      i++
    ) {
      range.push(i);
    }

    if (currentPage - delta > 2) {
      rangeWithDots.push(1, '...');
    } else {
      rangeWithDots.push(1);
    }

    rangeWithDots.push(...range);

    if (currentPage + delta < totalPages - 1) {
      rangeWithDots.push('...', totalPages);
    } else if (totalPages > 1) {
      rangeWithDots.push(totalPages);
    }

    return rangeWithDots;
  };

  return (
    <div className="flex flex-col items-center gap-4 mt-8">
      <div className="flex items-center justify-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange('prev')}
          disabled={!hasPrevious}
        >
          Previous
        </Button>

        <div className="flex items-center gap-1">
          {getVisiblePages().map((page, index) => {
            if (page === '...') {
              return (
                <span key={`dots-${index}`} className="px-2 py-1">
                  ...
                </span>
              );
            }

            const pageNum = page as number;
            return (
              <Button
                key={pageNum}
                variant={currentPage === pageNum ? "default" : "outline"}
                size="sm"
                onClick={() => handlePageChange(pageNum)}
                className="min-w-[40px]"
              >
                {pageNum}
              </Button>
            );
          })}
        </div>

        <Button
          variant="outline"
          size="sm"
          onClick={() => handlePageChange('next')}
          disabled={!hasNext}
        >
          Next
        </Button>
      </div>

      <span className="text-sm text-muted-foreground">
        Page {currentPage} of {totalPages} • Showing {startItem}-{endItem} of {totalItems} items
      </span>
    </div>
  );
}
