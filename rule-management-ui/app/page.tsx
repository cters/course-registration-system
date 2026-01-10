'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';

interface Decision {
  ID?: string | number;
  id?: string | number;
  Name?: string;
  Description?: string;
  name?: string;
  description?: string;
  metadata?: {
    name: string;
    description: string;
    status: 'draft' | 'published' | 'archived';
  };
  Status?: string;
  CreatedBy?: string;
  CreatedAt?: string;
}

export default function Home() {
  const router = useRouter();
  const [searchName, setSearchName] = useState('');
  const [decisions, setDecisions] = useState<Decision[]>([]);
  const [isLoadingDecisions, setIsLoadingDecisions] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Filter decisions based on search name
  const filteredDecisions = decisions.filter((decision) => {
    const decisionName = (decision.metadata?.name || decision.Name || '').toLowerCase();
    return decisionName.includes(searchName.toLowerCase());
  });

  // Fetch decisions on component mount
  useEffect(() => {
    const fetchDecisions = async () => {
      try {
        setIsLoadingDecisions(true);
        setError(null);
        
        const baseUrl = process.env.NEXT_PUBLIC_API_BASE_URL || '';
        const url = baseUrl ? `${baseUrl}/decisions` : '/decisions';
        
        const response = await fetch(url, {
          method: 'GET',
          headers: {
            'Content-Type': 'application/json',
          },
        });

        if (!response.ok) {
          throw new Error('Failed to fetch decisions');
        }

        const data = await response.json();

        // Handle various response formats from backend
        let decisionsList: Decision[] = [];
        if (Array.isArray(data)) {
          decisionsList = data;
        } else if (data && typeof data === 'object') {
          // Check for wrapped response format (status, message, data)
          if (data.data && typeof data.data === 'object') {
            const wrappedData = data.data;
            if (Array.isArray(wrappedData)) {
              decisionsList = wrappedData;
            } else if (wrappedData.Decisions && Array.isArray(wrappedData.Decisions)) {
              decisionsList = wrappedData.Decisions;
            } else if (wrappedData.decisions && Array.isArray(wrappedData.decisions)) {
              decisionsList = wrappedData.decisions;
            }
          }
          // Direct response format (no wrapper)
          else if (data.Decisions && Array.isArray(data.Decisions)) {
            decisionsList = data.Decisions;
          } else if (data.decisions && Array.isArray(data.decisions)) {
            decisionsList = data.decisions;
          }
        }

        // Ensure it's always an array
        setDecisions(Array.isArray(decisionsList) ? decisionsList : []);
      } catch (err) {
        const message = err instanceof Error ? err.message : 'Failed to fetch decisions';
        setError(message);
        console.error('Error fetching decisions:', err);
      } finally {
        setIsLoadingDecisions(false);
      }
    };

    fetchDecisions();
  }, []);

  const handleSearchKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && searchName.trim()) {
      // Find the first matching decision and navigate to it
      const firstMatch = filteredDecisions[0];
      if (firstMatch) {
        const id = firstMatch.id || firstMatch.ID;
        router.push(`/decisions/${id}/edit`);
      }
    }
  };

  const handleDecisionClick = (id: string) => {
    router.push(`/decisions/${id}/edit`);
  };

  const getStatusBadgeColor = (status: string) => {
    switch (status) {
      case 'published':
        return 'bg-green-100 text-green-800';
      case 'draft':
        return 'bg-yellow-100 text-yellow-800';
      case 'archived':
        return 'bg-gray-100 text-gray-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 flex items-center justify-center p-4">
      <div className="bg-white rounded-lg shadow-xl p-8 max-w-2xl w-full max-h-[90vh] overflow-y-auto">
        <h1 className="text-3xl font-bold text-gray-900 mb-2 text-center">
          Decision Management
        </h1>
        <p className="text-gray-600 text-center mb-8">
          Edit and manage your business decisions
        </p>

        <div className="space-y-6">
          {/* Action Buttons */}
          <div className="flex gap-3">
            <button
              onClick={() => router.push('/decisions/create')}
              className="flex-1 px-4 py-2 bg-green-600 text-white rounded-lg font-medium hover:bg-green-700 transition"
            >
              + Create Decision
            </button>
          </div>

          {/* Search for decision by name */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              Search Decision by Name
            </label>
            <input
              type="text"
              value={searchName}
              onChange={(e) => setSearchName(e.target.value)}
              onKeyPress={handleSearchKeyPress}
              placeholder="Type decision name to search..."
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none transition"
            />
          </div>

          {/* Decisions List Section */}
          <div className="border-t pt-6">
            <h2 className="text-lg font-semibold text-gray-900 mb-4">Available Decisions</h2>
            
            {isLoadingDecisions ? (
              <div className="flex items-center justify-center py-8">
                <div className="text-center">
                  <div className="inline-block animate-spin">⟳</div>
                  <p className="text-gray-600 mt-2 text-sm">Loading decisions...</p>
                </div>
              </div>
            ) : error ? (
              <div className="bg-red-50 border border-red-200 rounded-lg p-4">
                <p className="text-sm text-red-700">
                  <span className="font-semibold">Error:</span> {error}
                </p>
              </div>
            ) : decisions.length === 0 ? (
              <div className="bg-gray-50 border border-gray-200 rounded-lg p-6 text-center">
                <p className="text-gray-600 text-sm">No decisions available yet.</p>
                <p className="text-gray-500 text-xs mt-1">Create your first decision to get started.</p>
              </div>
            ) : filteredDecisions.length === 0 ? (
              <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-6 text-center">
                <p className="text-gray-600 text-sm">No decisions match your search.</p>
                <p className="text-gray-500 text-xs mt-1\">Try a different search term.</p>
              </div>
            ) : (
              <div className="space-y-2 max-h-64 overflow-y-auto">
                {filteredDecisions.map((decision) => {
                  // Support both response formats: Go struct (ID, Name) and JS format (id, metadata)
                  const decisionId = decision.id || decision.ID || '';
                  const decisionName = decision.metadata?.name || decision.Name || 'Unnamed';
                  const decisionDescription = decision.metadata?.description || decision.Description || '';
                  const decisionStatus = decision.metadata?.status || decision.Status || 'draft';
                  
                  return (
                    <div
                      key={decisionId}
                      className="px-4 py-3 border border-gray-200 rounded-lg hover:border-blue-300 hover:bg-gray-50 transition flex items-start justify-between"
                    >
                      <div className="flex-1 min-w-0">
                        <h3 className="font-medium text-gray-900">
                          {decisionName}
                        </h3>
                        <p className="text-sm text-gray-600 mt-1 line-clamp-2">
                          {decisionDescription || 'No description'}
                        </p>
                        <p className="text-xs text-gray-500 mt-1 font-mono">{decisionId}</p>
                      </div>
                      <div className="flex items-center gap-2 ml-2 flex-shrink-0">
                        <span
                          className={`px-2 py-1 rounded text-xs font-medium whitespace-nowrap ${getStatusBadgeColor(
                            decisionStatus
                          )}`}
                        >
                          {decisionStatus}
                        </span>
                        <button
                          onClick={() => handleDecisionClick(String(decisionId))}
                          className="px-3 py-1 bg-blue-600 text-white text-xs rounded font-medium hover:bg-blue-700 transition"
                        >
                          Edit
                        </button>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Info */}
          <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
            <p className="text-xs text-gray-600">
              <span className="font-semibold text-gray-900">Tip:</span> Search for a decision by name or click the Edit button to start editing.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
