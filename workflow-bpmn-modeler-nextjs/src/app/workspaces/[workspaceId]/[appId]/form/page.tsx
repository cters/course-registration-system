'use client';

import React, { use } from 'react';
import { useSearchParams } from 'next/navigation';
import FormEditor from '@/components/FormEditor/FormEditor';

export default function FormEditorPage({ params }: { params: Promise<{ workspaceId: string; appId: string }> }) {
  // Unwrap the params Promise using React.use()
  const resolvedParams = use(params);
  const searchParams = useSearchParams();
  const modelId = searchParams.get('modelId') || 'form-model-1';
  const modelName = searchParams.get('modelName') || 'form1';
  
  return (
    <FormEditor
      modelId={modelId}
      modelName={modelName}
      initialForm={[]}
    />
  );
}
