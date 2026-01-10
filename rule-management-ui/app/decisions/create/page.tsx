'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import { DecisionEditorContainer } from '@/components/decisions/DecisionEditorContainer';

export default function CreateDecisionPage() {
  const router = useRouter();

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white border-b border-gray-200 sticky top-0 z-40">
        <div className="max-w-7xl mx-auto px-6 py-4 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">Create New Decision</h1>
            <p className="text-sm text-gray-600 mt-1">
              Define logic and metadata for a new business decision
            </p>
          </div>
          <button
            onClick={() => router.push('/')}
            className="text-gray-600 hover:text-gray-900 text-sm font-medium"
          >
            Back to Home
          </button>
        </div>
      </div>

      {/* Main content */}
      <div className="max-w-7xl mx-auto px-6 py-8">
        {/* Note: For create mode, we need a special container or modified behavior */}
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6 mb-4">
          <p className="text-gray-600 text-sm">
            Create a new decision by defining the decision logic and metadata. The decision will be saved as a draft initially.
          </p>
        </div>
        
        {/* Use a new decision creation component or modify DecisionEditorContainer */}
        <CreateDecisionEditor />
      </div>
    </div>
  );
}

// Simple decision creation form
function CreateDecisionEditor() {
  const router = useRouter();
  const [decisionName, setDecisionName] = React.useState('');
  const [description, setDescription] = React.useState('');
  const [userId, setUserId] = React.useState('');
  const [isCreating, setIsCreating] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);

  const handleCreate = async () => {
    if (!decisionName.trim()) {
      setError('Decision name is required');
      return;
    }

    if (!userId.trim()) {
      setError('User ID is required');
      return;
    }

    setIsCreating(true);
    setError(null);

    try {
      const baseUrl = process.env.NEXT_PUBLIC_API_BASE_URL || '';
      const url = baseUrl ? `${baseUrl}/decisions` : '/decisions';

      // Create an empty decision graph as the initial payload
      const emptyPayload = {
        nodes: [],
        edges: [],
      };

      // Convert payload to JSON string, then encode as base64
      const payloadString = JSON.stringify(emptyPayload);
      const payloadBase64 = Buffer.from(payloadString).toString('base64');

      const response = await fetch(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          name: decisionName.trim(),
          description: description.trim(),
          payload: payloadBase64,
          created_by: userId.trim(),
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.message || 'Failed to create decision');
      }

      const wrappedData = await response.json();
      const data = wrappedData.data;
      
      if (!data || !data.id) {
        throw new Error('Failed to get decision ID from response');
      }
      
      // Navigate to the edit page of the newly created decision using the numeric ID
      router.push(`/decisions/${data.id}/edit`);
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to create decision';
      setError(message);
      console.error('Error creating decision:', err);
    } finally {
      setIsCreating(false);
    }
  };

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-8 max-w-md">
      <h2 className="text-xl font-semibold text-gray-900 mb-6">New Decision Details</h2>

      {error && (
        <div className="bg-red-50 border border-red-200 rounded-lg p-4 mb-4">
          <p className="text-sm text-red-700">{error}</p>
        </div>
      )}

      <div className="space-y-4">
        {/* Decision Name */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Decision Name *
          </label>
          <input
            type="text"
            value={decisionName}
            onChange={(e) => setDecisionName(e.target.value)}
            placeholder="e.g., Eligibility Check"
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none transition"
            disabled={isCreating}
          />
          <p className="text-xs text-gray-500 mt-1">Unique identifier for the decision</p>
        </div>

        {/* Description */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            Description (optional)
          </label>
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Describe what this decision does..."
            rows={3}
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none transition resize-none"
            disabled={isCreating}
          />
        </div>

        {/* User ID */}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-2">
            User ID *
          </label>
          <input
            type="text"
            value={userId}
            onChange={(e) => setUserId(e.target.value)}
            placeholder="e.g., user123 or john@example.com"
            className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none transition"
            disabled={isCreating}
          />
          <p className="text-xs text-gray-500 mt-1">User creating this decision (for audit tracking)</p>
        </div>

        {/* Create Button */}
        <button
          onClick={handleCreate}
          disabled={isCreating || !decisionName.trim() || !userId.trim()}
          className="w-full px-4 py-2 bg-green-600 text-white rounded-lg font-medium hover:bg-green-700 disabled:bg-gray-400 disabled:cursor-not-allowed transition mt-6"
        >
          {isCreating ? 'Creating...' : 'Create Decision'}
        </button>
      </div>

      <p className="text-xs text-gray-500 mt-4">
        The decision will be created with an empty decision graph. You can edit the logic and payload after creation.
      </p>
    </div>
  );
}
