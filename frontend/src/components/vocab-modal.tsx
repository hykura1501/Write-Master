"use client";

import { useRouter } from "next/navigation";
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ScrollArea } from "@/components/ui/scroll-area";
import { X, Plus } from "lucide-react";
import type { VocabularyResponse } from "@/lib/types/types";

interface VocabModalProps {
  writingId: number;
  vocabs: VocabularyResponse[];
}

// Helper function to highlight keyword in example
function highlightKeyword(example: string, keyword: string): React.ReactNode {
  if (!example || !keyword) return example;

  const regex = new RegExp(`(${keyword})`, "gi");
  const parts = example.split(regex);

  return parts.map((part, index) => {
    if (part.toLowerCase() === keyword.toLowerCase()) {
      return (
        <span key={index} className="text-pink-500 font-semibold">
          {part}
        </span>
      );
    }
    return <span key={index}>{part}</span>;
  });
}

export function VocabModal({ vocabs }: VocabModalProps) {
  const router = useRouter();

  const handleClose = () => {
    router.back();
  };

  const handleAddToList = (vocabId: number) => {
    // TODO: Implement add to list functionality
    console.log("Add vocab to list:", vocabId);
  };

  // Split vocabs into three columns
  const leftColumn = vocabs.filter((_, index) => index % 3 === 0);
  const middleColumn = vocabs.filter((_, index) => index % 3 === 1);
  const rightColumn = vocabs.filter((_, index) => index % 3 === 2);

  return (
    <Dialog open={true} onOpenChange={(open) => !open && handleClose()}>
      <DialogContent className="max-w-[90vw] sm:max-w-[90vw] w-[90vw] max-h-[90vh] p-0 bg-white">
        {/* Header */}
        <DialogTitle>
          <div className="flex items-center justify-between px-6 pt-4">
            <h2 className="text-xl font-bold text-slate-900">Dictionary</h2>
          </div>
        </DialogTitle>

        {/* Content */}
        <ScrollArea className="flex-1 px-6 py-4 max-h-[calc(90vh-140px)]">
          {vocabs.length === 0 ? (
            <div className="text-center py-12 text-muted-foreground">
              No vocabulary available for this writing.
            </div>
          ) : (
            <div className="grid grid-cols-3 gap-4">
              {/* Left Column */}
              <div className="space-y-4">
                {leftColumn.map((vocab) => (
                  <VocabEntry
                    key={vocab.id}
                    vocab={vocab}
                    onAddToList={handleAddToList}
                  />
                ))}
              </div>

              {/* Middle Column */}
              <div className="space-y-4">
                {middleColumn.map((vocab) => (
                  <VocabEntry
                    key={vocab.id}
                    vocab={vocab}
                    onAddToList={handleAddToList}
                  />
                ))}
              </div>

              {/* Right Column */}
              <div className="space-y-4">
                {rightColumn.map((vocab) => (
                  <VocabEntry
                    key={vocab.id}
                    vocab={vocab}
                    onAddToList={handleAddToList}
                  />
                ))}
              </div>
            </div>
          )}
        </ScrollArea>
      </DialogContent>
    </Dialog>
  );
}

interface VocabEntryProps {
  vocab: VocabularyResponse;
  onAddToList: (vocabId: number) => void;
}

function VocabEntry({ vocab, onAddToList }: VocabEntryProps) {
  return (
    <div className="bg-white rounded-lg p-4 border-2 hover:border-slate-300 hover:shadow-md transition-all">
      <div className="flex items-start justify-between mb-3">
        <div className="flex-1">
          <h3 className="text-lg font-bold text-slate-900 mb-2">
            {vocab.keyword}:
          </h3>
          <Badge variant="secondary">{vocab.type}</Badge>
        </div>
        <Button
          onClick={() => onAddToList(vocab.id)}
          variant="ghost"
          size="sm"
          className="h-8 px-3"
        >
          <Plus className="h-4 w-4 mr-1" />
          Add to List
        </Button>
      </div>

      <div className="space-y-2">
        <div>
          <p className="text-sm text-slate-600 mb-1">Meaning:</p>
          <p className="text-slate-900 text-sm leading-relaxed">
            {vocab.details.meaning}
          </p>
        </div>

        {vocab.example && (
          <div>
            <p className="text-sm text-slate-600 mb-1">Example:</p>
            <p className="text-slate-900 text-sm leading-relaxed italic">
              {highlightKeyword(vocab.example, vocab.keyword)}
            </p>
          </div>
        )}
      </div>
    </div>
  );
}
