'use client';

import { useRouter, useSearchParams } from 'next/navigation';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

interface LevelTypeFilterProps {
  isIELTS?: boolean;
}

// Common levels và types - có thể fetch từ API sau
const LEVELS = [
  { id: 1, slug: 'beginner', name: 'Beginner' },
  { id: 2, slug: 'intermediate', name: 'Intermediate' },
  { id: 3, slug: 'advanced', name: 'Advanced' },
];

const WRITING_TYPES_IELTS = [
  { id: 1, slug: 'task-1', name: 'Task 1' },
  { id: 2, slug: 'task-2', name: 'Task 2' },
];

const WRITING_TYPES_GENERAL = [
  { id: 1, slug: 'email', name: 'Email' },
  { id: 2, slug: 'essay', name: 'Essay' },
  { id: 3, slug: 'report', name: 'Report' },
  { id: 4, slug: 'article', name: 'Article' },
  { id: 5, slug: 'diary', name: 'Diary' },
  { id: 6, slug: 'story', name: 'Story' },
];

export function LevelTypeFilter({ isIELTS = false }: LevelTypeFilterProps) {
  const router = useRouter();
  const searchParams = useSearchParams();
  
  const selectedLevelId = searchParams.get('level_id');
  const selectedTypeId = searchParams.get('type_id');

  const handleSelect = (levelId: number | null, typeId: number | null) => {
    const params = new URLSearchParams();
    
    if (levelId) {
      params.set('level_id', levelId.toString());
    }
    if (typeId) {
      params.set('type_id', typeId.toString());
    }
    
    const queryString = params.toString();
    const url = queryString 
      ? `${isIELTS ? '/ielts' : '/writing'}?${queryString}`
      : (isIELTS ? '/ielts' : '/writing');
    
    router.push(url);
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Select Level and Type</CardTitle>
      </CardHeader>
      <CardContent className="space-y-6">
        {/* Level Selection */}
        <div>
          <h3 className="text-lg font-semibold mb-3">Select Level</h3>
          <div className="flex flex-wrap gap-2">
            {LEVELS.map((level) => (
              <Button
                key={level.id}
                variant={selectedLevelId === level.id.toString() ? "default" : "outline"}
                onClick={() => handleSelect(level.id, selectedTypeId ? parseInt(selectedTypeId) : null)}
              >
                {level.name}
              </Button>
            ))}
          </div>
        </div>

        {/* Type Selection */}
        <div>
          <h3 className="text-lg font-semibold mb-3">Select Writing Type</h3>
          <div className="flex flex-wrap gap-2">
            {(isIELTS ? WRITING_TYPES_IELTS : WRITING_TYPES_GENERAL).map((type) => (
              <Button
                key={type.id}
                variant={selectedTypeId === type.id.toString() ? "default" : "outline"}
                onClick={() => handleSelect(selectedLevelId ? parseInt(selectedLevelId) : null, type.id)}
              >
                {type.name}
              </Button>
            ))}
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
