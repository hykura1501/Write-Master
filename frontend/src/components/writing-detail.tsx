import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import type { WritingResponse } from '@/lib/types/types';

interface WritingDetailProps {
  writing: WritingResponse;
}

export function WritingDetail({ writing }: WritingDetailProps) {
  return (
    <div className="space-y-6">
      {/* Title */}
      <div>
        <h1 className="text-3xl font-bold mb-2">{writing.title}</h1>
      </div>

      {/* Paragraph */}
      <Card>
        <CardHeader>
          <CardTitle>Content</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="prose max-w-none whitespace-pre-wrap">
            {writing.paragraph}
          </div>
        </CardContent>
      </Card>

      {/* Segments */}
      {writing.segment && writing.segment.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Segments</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              {writing.segment.map((segment, index) => (
                <div key={index} className="p-4 bg-muted rounded-lg">
                  <p className="text-sm font-medium mb-1">Segment {index + 1}</p>
                  <p className="whitespace-pre-wrap">{segment}</p>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      {/* Vocabularies */}
      {writing.vocabs && writing.vocabs.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>Vocabularies</CardTitle>
            <CardDescription>{writing.vocabs.length} vocabulary items</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              {writing.vocabs.map((vocab) => (
                <div key={vocab.id} className="p-4 border rounded-lg">
                  <div className="flex items-start justify-between mb-2">
                    <div>
                      <h3 className="font-semibold text-lg">{vocab.keyword}</h3>
                      <Badge variant="secondary" className="mt-1">{vocab.type}</Badge>
                    </div>
                    {vocab.status && (
                      <Badge variant="outline">{vocab.status}</Badge>
                    )}
                  </div>
                  <div className="space-y-2 mt-3">
                    <div>
                      <p className="text-sm font-medium text-muted-foreground">Meaning:</p>
                      <p>{vocab.details.meaning}</p>
                    </div>
                    {vocab.details.pronunciation && (
                      <div>
                        <p className="text-sm font-medium text-muted-foreground">Pronunciation:</p>
                        <p className="font-mono">{vocab.details.pronunciation}</p>
                      </div>
                    )}
                    {vocab.example && (
                      <div>
                        <p className="text-sm font-medium text-muted-foreground">Example:</p>
                        <p className="italic">{vocab.example}</p>
                      </div>
                    )}
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

