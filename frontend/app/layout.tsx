import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";
import Link from 'next/link';

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "English Learning Platform",
  description: "Practice your English writing and sentence skills",
};

export default function RootLayout({
  children,
  modal,
}: Readonly<{
  children: React.ReactNode;
  modal: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body
        className={`${geistSans.variable} ${geistMono.variable} antialiased`}
      >
        <nav className="border-b">
          <div className="container mx-auto px-4 py-4">
            <div className="flex items-center justify-between">
              <Link href="/" className="text-2xl font-bold">
                English Learning
              </Link>
              <div className="flex gap-4">
                <Link href="/writing" className="text-sm font-medium hover:underline">
                  Writing
                </Link>
                <Link href="/ielts" className="text-sm font-medium hover:underline">
                  IELTS
                </Link>
                <Link href="/sentence" className="text-sm font-medium hover:underline">
                  Sentences
                </Link>
              </div>
            </div>
          </div>
        </nav>
        {children}
        {modal}
      </body>
    </html>
  );
}
