"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import type { WritingResponse } from "@/lib/types/types";
import {
  ArrowLeft,
  HelpCircle,
  Coins,
  Star,
  Flame,
  Lightbulb,
  BookOpen,
  Target,
} from "lucide-react";
import { useRouter } from "next/navigation";
import Link from "next/link";

interface WritingPracticeProps {
  writing: WritingResponse;
  onQuit?: () => void;
}

export function WritingPractice({ writing, onQuit }: WritingPracticeProps) {
  const router = useRouter();
  const [translation, setTranslation] = useState("");
  const [credits] = useState(7);
  const [points] = useState(20);
  const [progress] = useState(0);
  const totalSentences = 15;

  const handleQuit = () => {
    if (onQuit) {
      onQuit();
    } else {
      router.push("/writing");
    }
  };

  const handleSubmit = () => {
    // TODO: Implement submit logic
    console.log("Submitting translation:", translation);
  };

  const handleHint = () => {
    // TODO: Implement hint logic
    console.log("Showing hint");
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-white to-slate-50">
      {/* Header */}
      <div className="sticky top-0 z-50 border-b bg-white/80 backdrop-blur-md shadow-sm">
        <div className="container mx-auto px-6 py-5">
          <div className="flex items-center justify-between">
            {/* Title */}
            <div className="flex-1">
              <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
                {writing.title}
              </h1>
            </div>

            {/* Stats */}
            <div className="flex items-center gap-6">
              {/* Credits */}
              <div className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-yellow-50 border border-yellow-200">
                <Coins className="h-4 w-4 text-yellow-600" />
                <span className="font-semibold text-sm text-slate-900">
                  {credits} credits
                </span>
              </div>

              {/* Points */}
              <div className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-amber-50 border border-amber-200">
                <Star className="h-4 w-4 text-amber-600 fill-amber-600" />
                <span className="font-semibold text-sm text-slate-900">
                  {points} points
                </span>
              </div>

              {/* Progress */}
              <div className="flex items-center gap-3 min-w-[220px]">
                <span className="text-sm font-medium text-slate-600 whitespace-nowrap">
                  {progress}/{totalSentences} sentences
                </span>
                <div className="flex-1">
                  <Progress
                    value={(progress / totalSentences) * 100}
                    className="h-2 w-full"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="container mx-auto px-6 py-10 max-w-7xl">
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Left Panel - Main Content */}
          <div className="lg:col-span-2 space-y-6">
            {/* Paragraph Display */}
            <Card className="border-2 shadow-lg hover:shadow-xl transition-shadow duration-300">
              <CardContent className="p-8">
                <div className="prose prose-lg max-w-none">
                  <div className="whitespace-pre-wrap leading-relaxed text-slate-700 text-base font-normal text-justify">
                    {writing.paragraph}
                  </div>
                </div>
              </CardContent>
            </Card>

            {/* Translation Input */}
            <Card className="border-2 shadow-lg hover:shadow-xl transition-shadow duration-300">
              <CardContent className="p-8">
                <label className="block text-sm font-semibold text-slate-700 mb-4 tracking-wide">
                  Enter your English translation here... (Only highlighted
                  sentence)
                </label>
                <textarea
                  value={translation}
                  onChange={(e) => setTranslation(e.target.value)}
                  placeholder="Type your translation here..."
                  rows={4}
                  className="w-full bg-slate-50 border-2 border-slate-200 rounded-lg text-slate-900 placeholder:text-slate-400 resize-none text-base p-5 focus:outline-none focus:ring-4 focus:ring-yellow-400/20 focus:border-yellow-400 transition-all duration-200 font-medium leading-relaxed"
                />
                <div className="mt-4 flex items-center justify-between text-xs text-slate-500">
                  <span>Press Enter for new line</span>
                  <span>{translation.length} characters</span>
                </div>
              </CardContent>
            </Card>

            {/* Bottom Navigation - Moved up */}
            <div className="border-t-2 bg-white shadow-lg rounded-lg">
              <div className="px-6 py-4">
                <div className="flex items-center justify-between">
                  {/* Quit Button */}
                  <Button
                    variant="ghost"
                    onClick={handleQuit}
                    className="text-slate-600 hover:text-slate-900 hover:bg-slate-100 px-4"
                  >
                    <ArrowLeft className="h-4 w-4 mr-2" />
                    <span className="font-medium">Quit</span>
                  </Button>

                  {/* Center Buttons */}
                  <div className="flex items-center gap-4">
                    <Button
                      variant="outline"
                      onClick={handleHint}
                      className="px-6 border-2 hover:bg-slate-50 hover:border-slate-300 transition-all duration-200"
                    >
                      <HelpCircle className="h-4 w-4 mr-2" />
                      <span className="font-medium">Hint</span>
                    </Button>
                    <Button
                      onClick={handleSubmit}
                      className="bg-gradient-to-r from-yellow-400 to-yellow-500 hover:from-yellow-500 hover:to-yellow-600 text-slate-900 font-bold px-8 py-2.5 shadow-lg hover:shadow-xl transition-all duration-200 border-2 border-yellow-400"
                    >
                      <Coins className="h-4 w-4 mr-2" />
                      Submit 1
                    </Button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Right Sidebar */}
          <div className="space-y-6">
            {/* Feedback Section */}
            <Card className="border-2 shadow-lg">
              <CardContent className="p-6">
                <h2 className="text-lg font-bold text-slate-900 mb-5">
                  Feedback
                </h2>
                <div className="grid grid-cols-2 gap-3 mb-5">
                  <Button
                    variant="outline"
                    className="h-24 flex-col gap-2 hover:bg-slate-50 hover:border-slate-300 transition-all duration-200"
                    asChild
                  >
                    <Link href={`/writing/${writing.id}/vocab`}>
                      <BookOpen className="h-6 w-6 text-slate-600" />
                      <span className="text-sm font-medium">Dictionary</span>
                    </Link>
                  </Button>
                  <Button
                    variant="outline"
                    className="h-24 flex-col gap-2 border-yellow-400 bg-yellow-50 hover:bg-yellow-100 hover:border-yellow-500 transition-all duration-200 ring-2 ring-yellow-400/30"
                  >
                    <Target className="h-6 w-6 text-yellow-600" />
                    <span className="text-sm font-medium text-yellow-900">
                      Accuracy
                    </span>
                  </Button>
                </div>
                <p className="text-sm text-slate-600 leading-relaxed">
                  Click <strong className="text-slate-900">Submit</strong> to
                  get feedback from{" "}
                  <strong className="text-slate-900">AI</strong>. The system
                  will review your translation and point out its strengths and
                  areas for improvement.
                </p>
              </CardContent>
            </Card>

            {/* Achievements Section */}
            <Card className="border-2 shadow-lg bg-gradient-to-br from-slate-50 to-white">
              <CardContent className="p-6">
                <h2 className="text-lg font-bold text-slate-900 mb-5">
                  Today&apos;s Achievements
                </h2>
                <div className="space-y-3">
                  <Badge
                    variant="outline"
                    className="w-full justify-start h-auto py-3.5 px-4 bg-gradient-to-r from-orange-50 to-amber-50 border-orange-200 hover:border-orange-300 transition-all duration-200"
                  >
                    <Flame className="h-5 w-5 mr-3 text-orange-500" />
                    <span className="font-medium text-slate-900">
                      1 Day Streak
                    </span>
                  </Badge>
                  <Badge
                    variant="outline"
                    className="w-full justify-start h-auto py-3.5 px-4 bg-gradient-to-r from-yellow-50 to-amber-50 border-yellow-200 hover:border-yellow-300 transition-all duration-200"
                  >
                    <Lightbulb className="h-5 w-5 mr-3 text-yellow-500" />
                    <span className="font-medium text-slate-900">
                      Bright Mind
                    </span>
                  </Badge>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}
