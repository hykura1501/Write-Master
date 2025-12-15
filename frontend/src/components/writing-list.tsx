import { WritingCard } from './writing-card';

interface WritingItem {
  id: number;
  title: string;
  category?: string | null;
  level?: string | null;
  type?: string | null;
  status?: string | null;
}

interface WritingListProps {
  items: WritingItem[];
  isIELTS?: boolean;
}

export function WritingList({ items, isIELTS = false }: WritingListProps) {
  if (items.length === 0) {
    return (
      <div className="text-center py-12">
        <p className="text-muted-foreground">No writings found.</p>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      {items.map((item) => (
        <WritingCard
          key={item.id}
          id={item.id}
          title={item.title}
          category={item.category}
          level={item.level}
          type={item.type}
          status={item.status}
          isIELTS={isIELTS}
        />
      ))}
    </div>
  );
}

