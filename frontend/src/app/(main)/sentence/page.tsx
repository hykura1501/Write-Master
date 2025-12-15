import { Metadata } from 'next';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { fetchSentences } from '@/lib/actions';
import { Badge } from '@/components/ui/badge';

export const metadata: Metadata = {
  title: 'Sentence Exercises',
  description: 'Practice English sentences by level and category',
};

interface SentencePageProps {
  searchParams: Promise<{ level?: string; category?: string }>;
}

export default async function SentencePage({ searchParams }: SentencePageProps) {
  const params = await searchParams;
  const level = params.level || 'beginner';
  const category = params.category;

  let sentences = [];
  try {
    sentences = await fetchSentences(level, category);
  } catch (error) {
    console.error('Error fetching sentences:', error);
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="mb-8">
        <h1 className="text-4xl font-bold mb-2">Sentence Exercises</h1>
        <p className="text-muted-foreground mb-4">
          Practice English sentences by level and category
        </p>
        <div className="flex gap-2">
          <Badge variant="secondary">Level: {level}</Badge>
          {category && <Badge variant="outline">Category: {category}</Badge>}
        </div>
      </div>

      {sentences.length === 0 ? (
        <div className="text-center py-12">
          <p className="text-muted-foreground">No sentences found for the selected filters.</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {sentences.map((sentence) => (
            <Card key={sentence.id}>
              <CardHeader>
                <CardTitle className="text-lg">Sentence #{sentence.id}</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-base">{sentence.text}</p>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}

