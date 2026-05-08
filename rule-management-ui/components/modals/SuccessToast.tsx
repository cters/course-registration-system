/**
 * Success Toast
 * 
 * Transient success notification with smooth animation
 * Accessible with ARIA live region
 */

'use client';

import React, { useEffect } from 'react';

interface SuccessToastProps {
  message: string;
  isVisible: boolean;
  onDismiss: () => void;
  duration?: number; // milliseconds
}

export const SuccessToast: React.FC<SuccessToastProps> = ({
  message,
  isVisible,
  onDismiss,
  duration = 3000,
}) => {
  useEffect(() => {
    if (!isVisible) return;

    const timer = setTimeout(onDismiss, duration);
    return () => clearTimeout(timer);
  }, [isVisible, duration, onDismiss]);

  if (!isVisible) {
    return null;
  }

  return (
    <div 
      className="fixed bottom-6 right-6 z-50"
      role="status"
      aria-live="polite"
      aria-atomic="true"
    >
      <div className="bg-emerald-600 text-white px-5 py-3.5 rounded-lg shadow-lg flex items-center gap-3 max-w-md animate-in slide-in-from-bottom-4 fade-in duration-300">
        <div className="w-6 h-6 bg-white/20 rounded-full flex items-center justify-center flex-shrink-0">
          <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
            <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
          </svg>
        </div>
        <p className="text-sm font-medium flex-1">{message}</p>
        <button
          onClick={onDismiss}
          className="ml-2 text-white/80 hover:text-white transition-colors p-1 rounded hover:bg-white/10 focus-visible:ring-2 focus-visible:ring-white focus-visible:ring-offset-2 focus-visible:ring-offset-emerald-600"
          aria-label="Dismiss notification"
        >
          <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
            <path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd" />
          </svg>
        </button>
      </div>
    </div>
  );
};

export default SuccessToast;
