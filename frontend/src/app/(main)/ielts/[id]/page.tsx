import { notFound } from 'next/navigation';
import { fetchIELTSWriting } from '@/lib/actions';
import { WritingDetail } from '@/components/writing-detail';
import { Button } from '@/components/ui/button';
import Link from 'next/link';

interface IELTSWritingPageProps {
  params: Promise<{ id: string }>;
}

export async function generateMetadata({ params }: IELTSWritingPageProps) {
  const { id } = await params;
  const writingId = parseInt(id);

  if (isNaN(writingId)) {
    return {
      title: 'IELTS Writing Not Found',
    };
  }

  try {
    const writing = await fetchIELTSWriting(writingId);
    return {
      title: writing.title,
      description: writing.paragraph.substring(0, 160),
    };
  } catch {
    return {
      title: 'IELTS Writing Not Found',
    };
  }
}

export default async function IELTSWritingPage({ params }: IELTSWritingPageProps) {
  const { id } = await params;
  const writingId = parseInt(id);

  if (isNaN(writingId)) {
    notFound();
  }

  let writing;
  try {
    writing = await fetchIELTSWriting(writingId);
  } catch (error) {
    console.error('Error fetching IELTS writing:', error);
    notFound();
  }

  return (
    <div className="container mx-auto px-4 py-8 max-w-4xl">
      <div className="mb-6">
        <Button variant="ghost" asChild>
          <Link href="/ielts">← Back to IELTS Writings</Link>
        </Button>
      </div>
      <WritingDetail writing={writing} />
    </div>
  );
}

