import { ReactNode, Suspense } from 'react';

interface WritingLayoutProps {
  children: ReactNode;
  modal: ReactNode;
}

export default function WritingLayout({
  children,
  modal,
}: WritingLayoutProps) {
  return (
    <>
      {children}
      <Suspense fallback={null}>
        {modal}
      </Suspense>
    </>
  );
}

