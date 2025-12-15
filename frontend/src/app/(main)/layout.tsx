import Link from "next/link";

export default function MainLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div>
      <nav className="border-b">
        <div className="container mx-auto px-4 py-4">
          <div className="flex items-center justify-between">
            <Link href="/" className="text-2xl font-bold">
              English Learning
            </Link>
            <div className="flex gap-4">
              <Link
                href="/writing"
                className="text-sm font-medium hover:underline"
              >
                Writing
              </Link>
              <Link
                href="/ielts"
                className="text-sm font-medium hover:underline"
              >
                IELTS
              </Link>
              <Link
                href="/sentence"
                className="text-sm font-medium hover:underline"
              >
                Sentences
              </Link>
            </div>
          </div>
        </div>
      </nav>
      {children}
    </div>
  );
}
