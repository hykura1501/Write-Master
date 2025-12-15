import { notFound } from 'next/navigation';
import { fetchWritingVocabs } from '@/lib/actions';
import { VocabModal } from '@/components/vocab-modal';

interface VocabModalPageProps {
  params: Promise<{ id: string }>;
}

export default async function VocabModalPage({ params }: VocabModalPageProps) {
  const { id } = await params;
  const writingId = parseInt(id);

  if (isNaN(writingId)) {
    notFound();
  }

  let vocabs;
  try {
    vocabs = await fetchWritingVocabs(writingId);
  } catch (error) {
    console.error('Error fetching vocabularies:', error);
    notFound();
  }

  return <VocabModal writingId={writingId} vocabs={vocabs} />;
}

