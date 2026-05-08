'use client';

import { useState, useEffect, useCallback } from 'react';
import { useRouter } from 'next/navigation';
import { deleteDecision } from '@/lib/api/decisionApiClient';
import { DeleteConfirmModal, type DeleteDecisionInfo } from '@/components/modals/DeleteConfirmModal';

interface Decision {
  id?: string | number;
  name?: string;
  description?: string;
  // name: string;
  // description: string;
  // status: 'draft' | 'published' | 'archived';
  status?: string;
  createdBy?: string;
  createdAt?: string;
}

export default function Home() {
  const router = useRouter();
  const [searchName, setSearchName] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [decisions, setDecisions] = useState<Decision[]>([]);
  const [isLoadingDecisions, setIsLoadingDecisions] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);
  const [decisionToDelete, setDecisionToDelete] = useState<DeleteDecisionInfo | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);
  const [deleteSuccess, setDeleteSuccess] = useState<string | null>(null);

  // Debounce search input to avoid excessive API calls
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedSearch(searchName);
    }, 300); // 300ms debounce delay

    return () => clearTimeout(timer);
  }, [searchName]);

  // Fetch decisions from API (server-side search)
  const fetchDecisions = useCallback(async () => {
    try {
      setIsLoadingDecisions(true);
      setError(null);
      
      const baseUrl = process.env.NEXT_PUBLIC_API_BASE_URL || '';
      const params = new URLSearchParams();
      if (debouncedSearch.trim()) {
        params.set('search', debouncedSearch.trim());
      }
      const queryString = params.toString();
      const url = baseUrl 
        ? `${baseUrl}/decisions${queryString ? `?${queryString}` : ''}`
        : `/decisions${queryString ? `?${queryString}` : ''}`;
      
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
  }, [debouncedSearch]);

  useEffect(() => {
    fetchDecisions();
  }, [fetchDecisions]);

  const handleSearchKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && searchName.trim()) {
      // Find the first matching decision and navigate to it
      const firstMatch = decisions[0];
      if (firstMatch) {
        const id = firstMatch.id;
        router.push(`/decisions/${id}/edit`);
      }
    }
  };

  const handleDecisionClick = (id: string) => {
    router.push(`/decisions/${id}/edit`);
  };

  const handleDeleteClick = (decision: Decision) => {
    if (!decision.id) return;
    setDecisionToDelete({
      id: String(decision.id),
      name: decision.name || 'Unnamed',
      status: decision.status,
      created_by: decision.createdBy,
    });
    setDeleteModalOpen(true);
  };

  const handleDeleteConfirm = async () => {
    if (!decisionToDelete) return;

    setIsDeleting(true);
    try {
      await deleteDecision(decisionToDelete.id);
      setDeleteSuccess(`Decision "${decisionToDelete.name}" deleted successfully`);
      setDeleteModalOpen(false);
      setDecisionToDelete(null);
      await fetchDecisions();
      setTimeout(() => setDeleteSuccess(null), 3000);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete decision');
    } finally {
      setIsDeleting(false);
    }
  };

  const handleDeleteCancel = () => {
    setDeleteModalOpen(false);
    setDecisionToDelete(null);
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
      {/* Skip link for keyboard users */}
      <a href="#decision-list" className="skip-link">
        Skip to decision list
      </a>
      
      <main className="bg-white rounded-lg shadow-xl p-8 max-w-2xl w-full max-h-[90vh] overflow-y-auto" role="main">
        <header className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900 mb-2 text-center">
            Decision Management
          </h1>
          <p className="text-gray-600 text-center">
            Create, edit, and manage your business decision rules
          </p>
        </header>

        <div className="space-y-6">
          {/* Primary Action */}
          <div className="flex gap-3">
            <button
              onClick={() => router.push('/decisions/create')}
              className="flex-1 px-4 py-3 bg-blue-600 text-white rounded-lg font-semibold hover:bg-blue-700 focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:ring-offset-2 transition-colors shadow-sm flex items-center justify-center gap-2"
              aria-label="Create a new decision rule"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
              </svg>
              Create New Decision
            </button>
          </div>

          {/* Search */}
          <div role="search">
            <label htmlFor="decision-search" className="block text-sm font-medium text-gray-700 mb-2">
              Search Decisions
            </label>
            <div className="relative">
              <svg 
                className="absolute left-3 top-1/2 transform -translate-y-1/2 w-5 h-5 text-gray-400" 
                fill="none" 
                stroke="currentColor" 
                viewBox="0 0 24 24"
                aria-hidden="true"
              >
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
              </svg>
              <input
                id="decision-search"
                type="search"
                value={searchName}
                onChange={(e) => setSearchName(e.target.value)}
                onKeyPress={handleSearchKeyPress}
                placeholder="Type to filter decisions..."
                className="w-full pl-10 pr-4 py-2.5 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-colors"
                aria-describedby="search-hint"
              />
            </div>
            <p id="search-hint" className="text-xs text-gray-500 mt-1">
              Press Enter to open first match
            </p>
          </div>

          {/* Decisions List Section */}
          <section id="decision-list" className="border-t pt-6" aria-labelledby="decisions-heading">
            <h2 id="decisions-heading" className="text-lg font-semibold text-gray-900 mb-4">
              Available Decisions
              {!isLoadingDecisions && decisions.length > 0 && (
                <span className="ml-2 text-sm font-normal text-gray-500">
                  ({decisions.length} result{decisions.length !== 1 ? 's' : ''}{debouncedSearch ? ` for "${debouncedSearch}"` : ''})
                </span>
              )}
            </h2>
            
            {isLoadingDecisions ? (
              <div className="flex items-center justify-center py-8" role="status" aria-live="polite">
                <div className="text-center">
                  <div className="spinner w-6 h-6 border-blue-600 mx-auto" aria-hidden="true"></div>
                  <p className="text-gray-600 mt-3 text-sm">Loading decisions...</p>
                </div>
              </div>
            ) : error ? (
              <div className="bg-red-50 border border-red-200 rounded-lg p-4" role="alert">
                <div className="flex items-start gap-3">
                  <svg className="w-5 h-5 text-red-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                  </svg>
                  <div>
                    <p className="text-sm font-medium text-red-800">Failed to load decisions</p>
                    <p className="text-sm text-red-700 mt-1">{error}</p>
                  </div>
                </div>
              </div>
            ) : decisions.length === 0 ? (
              <div className="bg-gray-50 border-2 border-dashed border-gray-200 rounded-lg p-8 text-center">
                <svg className="w-12 h-12 text-gray-400 mx-auto mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                </svg>
                <p className="text-gray-600 font-medium">{debouncedSearch ? 'No matches found' : 'No decisions yet'}</p>
                <p className="text-gray-500 text-sm mt-1">
                  {debouncedSearch ? 'Try a different search term.' : 'Create your first decision to get started.'}
                </p>
              </div>
            ) : (
              <ul className="space-y-2 max-h-80 overflow-y-auto" role="list" aria-label="Decisions list">
                {decisions.map((decision) => {
                  const decisionId = decision.id || '';
                  const decisionName = decision.name || 'Unnamed';
                  const decisionDescription = decision.description || '';
                  const decisionStatus = decision.status || 'draft';
                  
                  return (
                    <li
                      key={decisionId}
                      className="px-4 py-3 border border-gray-200 rounded-lg hover:border-blue-300 hover:bg-blue-50/50 transition-colors group"
                    >
                      <div className="flex items-start justify-between gap-4">
                        <div className="flex-1 min-w-0">
                          <h3 className="font-medium text-gray-900 group-hover:text-blue-700 transition-colors">
                            {decisionName}
                          </h3>
                          {decisionDescription && (
                            <p className="text-sm text-gray-600 mt-1 line-clamp-2">
                              {decisionDescription}
                            </p>
                          )}
                        </div>
                        <div className="flex items-center gap-3 flex-shrink-0">
                          <span
                            className={`px-2.5 py-1 rounded-full text-xs font-semibold ${getStatusBadgeColor(decisionStatus)}`}
                            aria-label={`Status: ${decisionStatus}`}
                          >
                            {decisionStatus.charAt(0).toUpperCase() + decisionStatus.slice(1)}
                          </span>
                          <button
                            onClick={() => handleDecisionClick(String(decisionId))}
                            className="px-4 py-1.5 bg-blue-600 text-white text-sm rounded-md font-medium hover:bg-blue-700 focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:ring-offset-2 transition-colors"
                            aria-label={`Edit decision: ${decisionName}`}
                          >
                            Edit
                          </button>
                          <button
                            onClick={() => handleDeleteClick(decision)}
                            className="px-4 py-1.5 bg-red-600 text-white text-sm rounded-md font-medium hover:bg-red-700 focus-visible:ring-2 focus-visible:ring-red-500 focus-visible:ring-offset-2 transition-colors"
                            aria-label={`Delete decision: ${decisionName}`}
                          >
                            Delete
                          </button>
                        </div>
                      </div>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>

          {deleteSuccess && (
            <div className="bg-green-50 border border-green-200 rounded-lg p-4" role="status" aria-live="polite">
              <div className="flex items-start gap-3">
                <svg className="w-5 h-5 text-green-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                  <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                </svg>
                <p className="text-sm text-green-800">{deleteSuccess}</p>
              </div>
            </div>
          )}

          {/* Help tip */}
          <aside className="bg-blue-50 border border-blue-200 rounded-lg p-4 flex items-start gap-3" aria-label="Helpful tip">
            <svg className="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
              <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clipRule="evenodd" />
            </svg>
            <p className="text-sm text-blue-800">
              <strong>Tip:</strong> Use the search to quickly find decisions, or click Edit to modify an existing one.
            </p>
          </aside>
        </div>
      </main>

      <DeleteConfirmModal
        key={`${decisionToDelete?.id ?? 'none'}-${deleteModalOpen ? 'open' : 'closed'}`}
        isOpen={deleteModalOpen}
        decision={decisionToDelete}
        isLoading={isDeleting}
        onConfirm={handleDeleteConfirm}
        onCancel={handleDeleteCancel}
      />
    </div>
  );
}
