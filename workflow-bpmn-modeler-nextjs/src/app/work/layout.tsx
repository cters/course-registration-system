'use client';

import { useRouter, usePathname } from 'next/navigation';
import { useEffect } from 'react';

export default function WorkLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    // If user visits /work, redirect to /work/document-tabs
    if (pathname === '/work') {
      router.replace('/work/document-tabs');
    }
  }, [pathname, router]);

  return <>{children}</>;
}
