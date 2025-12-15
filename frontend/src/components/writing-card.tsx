import Link from 'next/link';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';

interface WritingCardProps {
  id: number;
  title: string;
  category?: string;
  level?: string;
  type?: string;
  status?: string;
  isIELTS?: boolean;
}

export function WritingCard({ id, title, category, level, type, status, isIELTS }: WritingCardProps) {
  const basePath = isIELTS ? '/ielts' : '/writing';
  const href = `${basePath}/${id}`;

  return (
    <Card className="hover:shadow-lg transition-shadow">
      <CardHeader>
        <CardTitle className="line-clamp-2">{title}</CardTitle>
        <CardDescription className="flex flex-wrap gap-2 items-center">
          {category && (
            <span className="text-sm text-muted-foreground">| {category}</span>
          )}
        </CardDescription>
      </CardHeader>
      <CardContent>
        <div className="flex flex-wrap gap-2 mb-4">
          {level && (
            <Badge variant="secondary">{level}</Badge>
          )}
          {type && (
            <Badge variant="outline">{type}</Badge>
          )}
          {status && (
            <Badge variant={status === 'completed' ? 'default' : 'secondary'}>
              {status}
            </Badge>
          )}
        </div>
        <Button asChild className="w-full">
          <Link href={href}>View Details</Link>
        </Button>
      </CardContent>
    </Card>
  );
}

