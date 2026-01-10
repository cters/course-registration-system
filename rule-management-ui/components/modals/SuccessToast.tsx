/**
 * Success Toast
 * 
 * Transient success notification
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
    <div className="fixed bottom-4 right-4 z-50 animate-in fade-in slide-in-from-bottom-4 duration-300">
      <div className="bg-green-600 text-white px-6 py-3 rounded-lg shadow-lg flex items-center gap-3 max-w-md">
        <span className="text-lg">✓</span>
        <p className="text-sm font-medium flex-1">{message}</p>
        <button
          onClick={onDismiss}
          className="ml-4 text-white hover:text-green-100 transition"
          aria-label="Close"
        >
          ✕
        </button>
      </div>
    </div>
  );
};

export default SuccessToast;
