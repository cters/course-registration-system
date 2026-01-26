/**
 * Fact Dictionary Sidebar
 * 
 * A user-friendly sidebar displaying available facts (input variables)
 * that can be used in decision rules. Features:
 * - Accordion/tree view organization by category
 * - Click-to-copy variable paths
 * - Data type badges
 * - Search/filter functionality
 */

'use client';

import React, { useState, useCallback } from 'react';
import type {
  FactCategory,
  FactVariable,
  FactDictionary,
  FactDataType,
} from '@/lib/types/fact-dictionary.types';

// =============================================================================
// TYPES
// =============================================================================

interface FactSidebarProps {
  /** Fact dictionary data to display */
  dictionary: FactDictionary;
  /** Optional callback when a variable is copied */
  onVariableCopied?: (path: string) => void;
  /** Optional custom className */
  className?: string;
}

interface CopyToastState {
  visible: boolean;
  path: string;
  position: { x: number; y: number };
}

// =============================================================================
// DATA TYPE BADGE COMPONENT
// =============================================================================

const DATA_TYPE_COLORS: Record<FactDataType, { bg: string; text: string; border: string }> = {
  string: { bg: 'bg-emerald-50', text: 'text-emerald-700', border: 'border-emerald-200' },
  number: { bg: 'bg-blue-50', text: 'text-blue-700', border: 'border-blue-200' },
  boolean: { bg: 'bg-purple-50', text: 'text-purple-700', border: 'border-purple-200' },
  date: { bg: 'bg-amber-50', text: 'text-amber-700', border: 'border-amber-200' },
  'array<string>': { bg: 'bg-rose-50', text: 'text-rose-700', border: 'border-rose-200' },
};

const DataTypeBadge: React.FC<{ type: FactDataType }> = ({ type }) => {
  const colors = DATA_TYPE_COLORS[type] || DATA_TYPE_COLORS.string;
  const displayType = type === 'array<string>' ? 'array' : type;
  
  return (
    <span
      className={`
        inline-flex items-center px-2 py-0.5 rounded text-xs font-medium
        border ${colors.bg} ${colors.text} ${colors.border}
      `}
    >
      {displayType}
    </span>
  );
};

// =============================================================================
// CATEGORY ICON COMPONENT
// =============================================================================

const CategoryIcon: React.FC<{ icon?: string; className?: string }> = ({ icon, className = '' }) => {
  const iconClass = `w-5 h-5 ${className}`;
  
  switch (icon) {
    case 'user':
      return (
        <svg className={iconClass} fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
            d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
        </svg>
      );
    case 'book':
      return (
        <svg className={iconClass} fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
            d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />
        </svg>
      );
    case 'calendar':
      return (
        <svg className={iconClass} fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
            d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
        </svg>
      );
    default:
      return (
        <svg className={iconClass} fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
            d="M4 6h16M4 12h16M4 18h16" />
        </svg>
      );
  }
};

// =============================================================================
// CHEVRON ICON COMPONENT
// =============================================================================

const ChevronIcon: React.FC<{ expanded: boolean; className?: string }> = ({ expanded, className = '' }) => (
  <svg 
    className={`w-4 h-4 transition-transform duration-200 ${expanded ? 'rotate-90' : ''} ${className}`}
    fill="none" 
    viewBox="0 0 24 24" 
    stroke="currentColor"
  >
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
  </svg>
);

// =============================================================================
// COPY TOAST COMPONENT
// =============================================================================

const CopyToast: React.FC<{ path: string; onClose: () => void }> = ({ path, onClose }) => {
  React.useEffect(() => {
    const timer = setTimeout(onClose, 2000);
    return () => clearTimeout(timer);
  }, [onClose]);

  return (
    <div 
      className="
        fixed bottom-4 right-4 z-50
        bg-gray-900 text-white px-4 py-2 rounded-lg shadow-lg
        flex items-center gap-2
        animate-slide-up
      "
      role="status"
      aria-live="polite"
    >
      <svg className="w-4 h-4 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
      </svg>
      <span className="text-sm">
        Copied <code className="bg-gray-700 px-1 rounded text-xs">{path}</code>
      </span>
    </div>
  );
};

// =============================================================================
// VARIABLE ITEM COMPONENT
// =============================================================================

interface VariableItemProps {
  variable: FactVariable;
  prefix: string;
  onCopy: (path: string) => void;
}

const VariableItem: React.FC<VariableItemProps> = ({ variable, prefix, onCopy }) => {
  const [isHovered, setIsHovered] = useState(false);
  const path = `${prefix}.${variable.name}`;

  const handleClick = useCallback(() => {
    onCopy(path);
  }, [path, onCopy]);

  const handleKeyDown = useCallback((e: React.KeyboardEvent) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      onCopy(path);
    }
  }, [path, onCopy]);

  return (
    <div
      className={`
        group cursor-pointer
        px-3 py-2 ml-6 mr-2 mb-1 rounded-md
        border border-transparent
        transition-all duration-150
        ${isHovered 
          ? 'bg-blue-50 border-blue-200 shadow-sm' 
          : 'hover:bg-gray-50 hover:border-gray-200'
        }
      `}
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
      onClick={handleClick}
      onKeyDown={handleKeyDown}
      tabIndex={0}
      role="button"
      aria-label={`Copy ${path} to clipboard`}
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <code className="text-sm font-mono text-gray-800 truncate">
            {variable.name}
          </code>
          <DataTypeBadge type={variable.type} />
        </div>
        
        {/* Copy indicator */}
        <div 
          className={`
            flex items-center gap-1 text-xs text-blue-600
            transition-opacity duration-150
            ${isHovered ? 'opacity-100' : 'opacity-0'}
          `}
        >
          <svg className="w-3 h-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
              d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
          </svg>
          <span>Click to copy</span>
        </div>
      </div>
      
      {/* Description */}
      <p className="text-xs text-gray-500 mt-1 leading-relaxed">
        {variable.description}
      </p>
      
      {/* Enum values if present */}
      {variable.enumValues && variable.enumValues.length > 0 && (
        <div className="mt-1 flex flex-wrap gap-1">
          {variable.enumValues.map((val) => (
            <span 
              key={val}
              className="inline-flex px-1.5 py-0.5 bg-gray-100 text-gray-600 rounded text-xs"
            >
              {val}
            </span>
          ))}
        </div>
      )}
      
      {/* Example if present (and not enum) */}
      {variable.example !== undefined && !variable.enumValues && (
        <div className="mt-1 text-xs text-gray-400">
          <span>Example: </span>
          <code className="bg-gray-100 px-1 rounded">
            {JSON.stringify(variable.example)}
          </code>
        </div>
      )}
    </div>
  );
};

// =============================================================================
// CATEGORY ACCORDION COMPONENT
// =============================================================================

interface CategoryAccordionProps {
  category: FactCategory;
  isExpanded: boolean;
  onToggle: () => void;
  onCopyVariable: (path: string) => void;
  searchQuery: string;
}

const CategoryAccordion: React.FC<CategoryAccordionProps> = ({
  category,
  isExpanded,
  onToggle,
  onCopyVariable,
  searchQuery,
}) => {
  // Filter variables based on search query
  const filteredVariables = searchQuery
    ? category.variables.filter(
        (v) =>
          v.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
          v.description.toLowerCase().includes(searchQuery.toLowerCase())
      )
    : category.variables;

  // Don't render if no matching variables
  if (searchQuery && filteredVariables.length === 0) {
    return null;
  }

  return (
    <div className="border-b border-gray-100 last:border-b-0">
      {/* Category Header */}
      <button
        className={`
          w-full flex items-center gap-3 px-4 py-3
          text-left transition-colors duration-150
          hover:bg-gray-50
          ${isExpanded ? 'bg-gray-50' : ''}
        `}
        onClick={onToggle}
        aria-expanded={isExpanded}
        aria-controls={`category-${category.prefix}`}
      >
        <ChevronIcon expanded={isExpanded} className="text-gray-400 flex-shrink-0" />
        <CategoryIcon icon={category.icon} className="text-gray-500 flex-shrink-0" />
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2">
            <span className="font-medium text-gray-900">{category.name}</span>
            <span className="text-xs text-gray-400 bg-gray-100 px-1.5 py-0.5 rounded">
              {filteredVariables.length} {filteredVariables.length === 1 ? 'field' : 'fields'}
            </span>
          </div>
          <p className="text-xs text-gray-500 truncate">{category.description}</p>
        </div>
      </button>

      {/* Variables List */}
      <div
        id={`category-${category.prefix}`}
        className={`
          overflow-hidden transition-all duration-200
          ${isExpanded ? 'max-h-[1000px] opacity-100 pb-2' : 'max-h-0 opacity-0'}
        `}
      >
        {filteredVariables.map((variable) => (
          <VariableItem
            key={variable.name}
            variable={variable}
            prefix={category.prefix}
            onCopy={onCopyVariable}
          />
        ))}
      </div>
    </div>
  );
};

// =============================================================================
// SEARCH INPUT COMPONENT
// =============================================================================

const SearchInput: React.FC<{
  value: string;
  onChange: (value: string) => void;
}> = ({ value, onChange }) => (
  <div className="relative">
    <svg 
      className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400"
      fill="none" 
      viewBox="0 0 24 24" 
      stroke="currentColor"
    >
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
        d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
    </svg>
    <input
      type="text"
      placeholder="Search facts..."
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="
        w-full pl-9 pr-4 py-2
        bg-gray-50 border border-gray-200 rounded-lg
        text-sm text-gray-900 placeholder-gray-400
        focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent
        transition-shadow duration-150
      "
    />
    {value && (
      <button
        onClick={() => onChange('')}
        className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
        aria-label="Clear search"
      >
        <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
        </svg>
      </button>
    )}
  </div>
);

// =============================================================================
// MAIN FACT SIDEBAR COMPONENT
// =============================================================================

export const FactSidebar: React.FC<FactSidebarProps> = ({
  dictionary,
  onVariableCopied,
  className = '',
}) => {
  // State
  const [expandedCategories, setExpandedCategories] = useState<Set<string>>(
    new Set(dictionary.categories.map((c) => c.prefix)) // Expand all by default
  );
  const [searchQuery, setSearchQuery] = useState('');
  const [copyToast, setCopyToast] = useState<{ visible: boolean; path: string }>({
    visible: false,
    path: '',
  });

  // Handlers
  const toggleCategory = useCallback((prefix: string) => {
    setExpandedCategories((prev) => {
      const next = new Set(prev);
      if (next.has(prefix)) {
        next.delete(prefix);
      } else {
        next.add(prefix);
      }
      return next;
    });
  }, []);

  const handleCopyVariable = useCallback(async (path: string) => {
    try {
      await navigator.clipboard.writeText(path);
      setCopyToast({ visible: true, path });
      onVariableCopied?.(path);
    } catch (err) {
      console.error('Failed to copy to clipboard:', err);
      // Fallback for older browsers
      const textArea = document.createElement('textarea');
      textArea.value = path;
      document.body.appendChild(textArea);
      textArea.select();
      document.execCommand('copy');
      document.body.removeChild(textArea);
      setCopyToast({ visible: true, path });
      onVariableCopied?.(path);
    }
  }, [onVariableCopied]);

  const handleCloseCopyToast = useCallback(() => {
    setCopyToast({ visible: false, path: '' });
  }, []);

  // Expand all when searching
  React.useEffect(() => {
    if (searchQuery) {
      setExpandedCategories(new Set(dictionary.categories.map((c) => c.prefix)));
    }
  }, [searchQuery, dictionary.categories]);

  return (
    <div 
      className={`
        flex flex-col h-full bg-white border-r border-gray-200
        ${className}
      `}
    >
      {/* Header */}
      <div className="flex-shrink-0 px-4 py-4 border-b border-gray-200">
        <div className="flex items-center gap-2 mb-3">
          <svg className="w-5 h-5 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
              d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />
          </svg>
          <h2 className="text-lg font-semibold text-gray-900">Fact Dictionary</h2>
        </div>
        <p className="text-xs text-gray-500 mb-3">
          Click on any variable to copy its path for use in your rules.
        </p>
        <SearchInput value={searchQuery} onChange={setSearchQuery} />
      </div>

      {/* Categories */}
      <div className="flex-1 overflow-y-auto">
        {dictionary.categories.map((category) => (
          <CategoryAccordion
            key={category.prefix}
            category={category}
            isExpanded={expandedCategories.has(category.prefix)}
            onToggle={() => toggleCategory(category.prefix)}
            onCopyVariable={handleCopyVariable}
            searchQuery={searchQuery}
          />
        ))}
        
        {/* No results message */}
        {searchQuery && dictionary.categories.every(
          (c) => !c.variables.some(
            (v) => 
              v.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
              v.description.toLowerCase().includes(searchQuery.toLowerCase())
          )
        ) && (
          <div className="px-4 py-8 text-center">
            <svg className="w-12 h-12 mx-auto text-gray-300 mb-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} 
                d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <p className="text-sm text-gray-500">No facts found matching "{searchQuery}"</p>
          </div>
        )}
      </div>

      {/* Footer */}
      <div className="flex-shrink-0 px-4 py-3 border-t border-gray-200 bg-gray-50">
        <p className="text-xs text-gray-400 text-center">
          {dictionary.domain} • v{dictionary.version}
        </p>
      </div>

      {/* Copy Toast */}
      {copyToast.visible && (
        <CopyToast path={copyToast.path} onClose={handleCloseCopyToast} />
      )}
    </div>
  );
};

export default FactSidebar;
