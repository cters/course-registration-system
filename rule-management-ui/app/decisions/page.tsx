/**
 * Decisions List Page
 * 
 * Displays all decisions with pagination, search, and sorting
 */

'use client';

import React, { useEffect, useState, useCallback } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { 
  listDecisions, 
  deleteDecision,
  type ListDecisionsParams, 
  type DecisionListItem,
  type PaginationMeta 
} from '@/lib/api/decisionApiClient';
import { Pagination } from '@/components/common/Pagination';
import { DeleteConfirmModal } from '@/components/modals/DeleteConfirmModal';

type SortField = 'name' | 'created_at' | 'updated_at';
type SortOrder = 'asc' | 'desc';

export default function DecisionsListPage() {
  const router = useRouter();
  const searchParams = useSearchParams();

  // State
  const [decisions, setDecisions] = useState<DecisionListItem[]>([]);
  const [pagination, setPagination] = useState<PaginationMeta>({
    total: 0,
    limit: 20,
    offset: 0,
    hasMore: false,
  });
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Delete modal state
  const [deleteModalOpen, setDeleteModalOpen] = useState(false);
  const [decisionToDelete, setDecisionToDelete] = useState<DecisionListItem | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);
  const [deleteSuccess, setDeleteSuccess] = useState<string | null>(null);

  // Get params from URL
  const page = parseInt(searchParams.get('page') || '1', 10);
  const pageSize = parseInt(searchParams.get('pageSize') || '20', 10);
  const search = searchParams.get('search') || '';
  const sortBy = (searchParams.get('sortBy') as SortField) || 'created_at';
  const sortOrder = (searchParams.get('sortOrder') as SortOrder) || 'desc';
  const status = searchParams.get('status') as 'active' | 'inactive' | null;

  // Update URL with new params
  const updateParams = useCallback((newParams: Record<string, string | number | null>) => {
    const params = new URLSearchParams(searchParams.toString());
    
    Object.entries(newParams).forEach(([key, value]) => {
      if (value === null || value === '' || value === undefined) {
        params.delete(key);
      } else {
        params.set(key, String(value));
      }
    });

    router.push(`/decisions?${params.toString()}`);
  }, [router, searchParams]);

  // Fetch decisions
  const fetchDecisions = useCallback(async () => {
    setIsLoading(true);
    setError(null);

    try {
      const params: ListDecisionsParams = {
        limit: pageSize,
        offset: (page - 1) * pageSize,
        sortBy,
        sortOrder,
      };

      if (search) params.search = search;
      if (status) params.status = status;

      const result = await listDecisions(params);
      setDecisions(result.decisions);
      setPagination(result.pagination);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch decisions');
    } finally {
      setIsLoading(false);
    }
  }, [page, pageSize, search, sortBy, sortOrder, status]);

  // Fetch on mount and when params change
  useEffect(() => {
    fetchDecisions();
  }, [fetchDecisions]);

  // Handlers
  const handlePageChange = (newPage: number) => {
    updateParams({ page: newPage });
  };

  const handlePageSizeChange = (newSize: number) => {
    updateParams({ pageSize: newSize, page: 1 });
  };

  const handleSearch = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const searchValue = formData.get('search') as string;
    updateParams({ search: searchValue || null, page: 1 });
  };

  const handleSortChange = (field: SortField) => {
    if (field === sortBy) {
      // Toggle order
      updateParams({ sortOrder: sortOrder === 'asc' ? 'desc' : 'asc' });
    } else {
      // New field, default to desc
      updateParams({ sortBy: field, sortOrder: 'desc' });
    }
  };

  const handleStatusFilter = (newStatus: 'active' | 'inactive' | null) => {
    updateParams({ status: newStatus, page: 1 });
  };

  // Delete handlers
  const handleDeleteClick = (decision: DecisionListItem) => {
    setDecisionToDelete(decision);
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
      // Refresh the list
      fetchDecisions();
      // Clear success message after 3 seconds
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

  // Format date
  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  // Sort indicator
  const SortIcon: React.FC<{ field: SortField }> = ({ field }) => {
    if (field !== sortBy) {
      return (
        <svg className="w-4 h-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4" />
        </svg>
      );
    }
    return sortOrder === 'asc' ? (
      <svg className="w-4 h-4 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 15l7-7 7 7" />
      </svg>
    ) : (
      <svg className="w-4 h-4 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
      </svg>
    );
  };

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white shadow">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-2xl font-bold text-gray-900">Decisions</h1>
              <p className="mt-1 text-sm text-gray-500">
                Manage your business rules and decision tables
              </p>
            </div>
            <Link
              href="/decisions/create"
              className="inline-flex items-center gap-2 px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
              </svg>
              New Decision
            </Link>
          </div>
        </div>
      </div>

      {/* Filters */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
        <div className="bg-white rounded-lg shadow p-4">
          <div className="flex flex-col sm:flex-row gap-4">
            {/* Search */}
            <form onSubmit={handleSearch} className="flex-1">
              <div className="relative">
                <input
                  type="text"
                  name="search"
                  defaultValue={search}
                  placeholder="Search decisions..."
                  className="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                />
                <svg
                  className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
                </svg>
              </div>
            </form>

            {/* Status filter */}
            <div className="flex items-center gap-2">
              <span className="text-sm text-gray-600">Status:</span>
              <div className="flex rounded-lg border border-gray-300 overflow-hidden">
                <button
                  onClick={() => handleStatusFilter(null)}
                  className={`px-3 py-1.5 text-sm font-medium transition-colors ${
                    !status ? 'bg-blue-600 text-white' : 'bg-white text-gray-700 hover:bg-gray-50'
                  }`}
                >
                  All
                </button>
                <button
                  onClick={() => handleStatusFilter('active')}
                  className={`px-3 py-1.5 text-sm font-medium border-l transition-colors ${
                    status === 'active' ? 'bg-green-600 text-white' : 'bg-white text-gray-700 hover:bg-gray-50'
                  }`}
                >
                  Active
                </button>
                <button
                  onClick={() => handleStatusFilter('inactive')}
                  className={`px-3 py-1.5 text-sm font-medium border-l transition-colors ${
                    status === 'inactive' ? 'bg-gray-600 text-white' : 'bg-white text-gray-700 hover:bg-gray-50'
                  }`}
                >
                  Inactive
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Content */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-8">
        <div className="bg-white rounded-lg shadow overflow-hidden">
          {/* Error state */}
          {error && (
            <div className="p-4 bg-red-50 border-b border-red-200">
              <div className="flex items-center gap-2 text-red-700">
                <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                  <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
                </svg>
                <span>{error}</span>
                <button
                  onClick={fetchDecisions}
                  className="ml-auto text-sm font-medium hover:underline"
                >
                  Retry
                </button>
              </div>
            </div>
          )}

          {/* Table */}
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th
                  scope="col"
                  className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
                  onClick={() => handleSortChange('name')}
                >
                  <div className="flex items-center gap-2">
                    Name
                    <SortIcon field="name" />
                  </div>
                </th>
                <th scope="col" className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Status
                </th>
                <th
                  scope="col"
                  className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
                  onClick={() => handleSortChange('created_at')}
                >
                  <div className="flex items-center gap-2">
                    Created
                    <SortIcon field="created_at" />
                  </div>
                </th>
                <th
                  scope="col"
                  className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:bg-gray-100"
                  onClick={() => handleSortChange('updated_at')}
                >
                  <div className="flex items-center gap-2">
                    Updated
                    <SortIcon field="updated_at" />
                  </div>
                </th>
                <th scope="col" className="relative px-6 py-3">
                  <span className="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {isLoading ? (
                // Loading skeleton
                Array.from({ length: 5 }).map((_, i) => (
                  <tr key={i} className="animate-pulse">
                    <td className="px-6 py-4">
                      <div className="h-4 bg-gray-200 rounded w-48" />
                      <div className="h-3 bg-gray-100 rounded w-64 mt-2" />
                    </td>
                    <td className="px-6 py-4">
                      <div className="h-5 bg-gray-200 rounded w-16" />
                    </td>
                    <td className="px-6 py-4">
                      <div className="h-4 bg-gray-200 rounded w-32" />
                    </td>
                    <td className="px-6 py-4">
                      <div className="h-4 bg-gray-200 rounded w-32" />
                    </td>
                    <td className="px-6 py-4">
                      <div className="h-4 bg-gray-200 rounded w-12" />
                    </td>
                  </tr>
                ))
              ) : decisions.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center">
                    <svg className="mx-auto h-12 w-12 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                    </svg>
                    <h3 className="mt-2 text-sm font-medium text-gray-900">No decisions found</h3>
                    <p className="mt-1 text-sm text-gray-500">
                      {search ? 'Try adjusting your search or filter.' : 'Get started by creating a new decision.'}
                    </p>
                    {!search && (
                      <div className="mt-4">
                        <Link
                          href="/decisions/create"
                          className="inline-flex items-center gap-2 px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-lg hover:bg-blue-700"
                        >
                          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
                          </svg>
                          New Decision
                        </Link>
                      </div>
                    )}
                  </td>
                </tr>
              ) : (
                decisions.map((decision) => (
                  <tr key={decision.id} className="hover:bg-gray-50">
                    <td className="px-6 py-4">
                      <Link
                        href={`/decisions/${decision.id}/edit`}
                        className="text-sm font-medium text-blue-600 hover:text-blue-800"
                      >
                        {decision.name}
                      </Link>
                      {decision.description && (
                        <p className="text-sm text-gray-500 truncate max-w-md">
                          {decision.description}
                        </p>
                      )}
                    </td>
                    <td className="px-6 py-4">
                      <span
                        className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                          decision.status === 'active'
                            ? 'bg-green-100 text-green-800'
                            : decision.status === 'inactive'
                            ? 'bg-gray-100 text-gray-800'
                            : 'bg-yellow-100 text-yellow-800'
                        }`}
                      >
                        {decision.status || 'draft'}
                      </span>
                    </td>
                    {/* <td className="px-6 py-4 text-sm text-gray-500">
                      <div>{formatDate(decision.created_at)}</div>
                      <div className="text-xs text-gray-400">by {decision.created_by}</div>
                    </td>
                    <td className="px-6 py-4 text-sm text-gray-500">
                      <div>{formatDate(decision.last_updated_at)}</div>
                      <div className="text-xs text-gray-400">by {decision.last_updated_by}</div>
                    </td> */}
                    <td className="px-6 py-4 text-right text-sm font-medium">
                      <div className="flex items-center justify-end gap-3">
                        <Link
                          href={`/decisions/${decision.id}/edit`}
                          className="text-blue-600 hover:text-blue-800"
                        >
                          Edit
                        </Link>
                        <button
                          onClick={() => handleDeleteClick(decision)}
                          className="text-red-600 hover:text-red-800"
                          title="Delete decision"
                        >
                          Delete
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>

          {/* Success message */}
          {deleteSuccess && (
            <div className="p-4 bg-green-50 border-t border-green-200">
              <div className="flex items-center gap-2 text-green-700">
                <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                  <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                </svg>
                <span>{deleteSuccess}</span>
              </div>
            </div>
          )}

          {/* Pagination */}
          {!isLoading && decisions.length > 0 && (
            <Pagination
              currentPage={page}
              totalItems={pagination.total}
              pageSize={pageSize}
              hasMore={pagination.hasMore}
              isLoading={isLoading}
              onPageChange={handlePageChange}
              onPageSizeChange={handlePageSizeChange}
            />
          )}
        </div>
      </div>

      {/* Delete Confirmation Modal */}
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
