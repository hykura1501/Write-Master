import Link from 'next/link';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export default function HomePage() {
  return (
    <div className="container mx-auto px-4 py-16">
      <div className="text-center mb-12">
        <h1 className="text-5xl font-bold mb-4">English Learning Platform</h1>
        <p className="text-xl text-muted-foreground">
          Practice your English writing and sentence skills
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 max-w-4xl mx-auto">
        <Card>
          <CardHeader>
            <CardTitle>Writing Exercises</CardTitle>
            <CardDescription>
              Practice various types of writing exercises
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button asChild className="w-full">
              <Link href="/writing">View Writings</Link>
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>IELTS Writing</CardTitle>
            <CardDescription>
              Task 1 and Task 2 IELTS writing exercises
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button asChild className="w-full">
              <Link href="/ielts">View IELTS</Link>
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Sentence Exercises</CardTitle>
            <CardDescription>
              Practice sentences by level and category
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button asChild className="w-full">
              <Link href="/sentence">View Sentences</Link>
            </Button>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
