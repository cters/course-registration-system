'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';

export default function WorkPage() {
  const router = useRouter();

  useEffect(() => {
    // Redirect to document-tabs as the default
    router.replace('/work/document-tabs');
  }, [router]);

  return null;
}
