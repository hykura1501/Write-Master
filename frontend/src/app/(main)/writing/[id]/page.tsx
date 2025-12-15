import { notFound } from 'next/navigation';
import { fetchWriting } from '@/lib/actions';
import { WritingPractice } from '@/components/writing-practice';

interface WritingPageProps {
  params: Promise<{ id: string }>;
}

export async function generateMetadata({ params }: WritingPageProps) {
  const { id } = await params;
  const writingId = parseInt(id);

  if (isNaN(writingId)) {
    return {
      title: 'Writing Not Found',
    };
  }

  try {
    const writing = await fetchWriting(writingId);
    return {
      title: writing.title,
      description: writing.paragraph.substring(0, 160),
    };
  } catch {
    return {
      title: 'Writing Not Found',
    };
  }
}

export default async function WritingPage({ params }: WritingPageProps) {
  const { id } = await params;
  const writingId = parseInt(id);

  if (isNaN(writingId)) {
    notFound();
  }

  let writing;
  try {
    writing = await fetchWriting(writingId);
  } catch (error) {
    console.error('Error fetching writing:', error);
    notFound();
  }

  return <WritingPractice writing={writing} />;
}

