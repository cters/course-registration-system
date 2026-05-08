/**
 * Auto-Save Hook
 * 
 * Automatically saves draft changes at regular intervals
 * - Saves only when dirty and no validation errors
 * - Debounced to avoid excessive API calls
 * - Shows last saved time indicator
 */

'use client';

import { useEffect, useRef, useCallback, useState } from 'react';
import { useDecisionStore } from '@/lib/store/decisionStore';

// Auto-save configuration
const AUTO_SAVE_INTERVAL_MS = 30000; // 30 seconds
const AUTO_SAVE_MIN_INTERVAL_MS = 5000; // Minimum 5 seconds between saves

interface UseAutoSaveOptions {
  onSave: () => Promise<void>;
  enabled?: boolean;
}

interface UseAutoSaveReturn {
  isAutoSaveEnabled: boolean;
  lastSavedAt: Date | null;
  timeSinceLastSave: string | null;
  toggleAutoSave: () => void;
}

/**
 * Format time since last save for display
 */
function formatTimeSince(date: Date | null): string | null {
  if (!date) return null;
  
  const seconds = Math.floor((Date.now() - date.getTime()) / 1000);
  
  if (seconds < 5) return 'just now';
  if (seconds < 60) return `${seconds}s ago`;
  
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  
  const hours = Math.floor(minutes / 60);
  return `${hours}h ago`;
}

/**
 * Hook to manage auto-save functionality
 */
export function useAutoSave({ onSave, enabled = true }: UseAutoSaveOptions): UseAutoSaveReturn {
  const isDirty = useDecisionStore((state) => state.isDirty);
  const hasErrors = useDecisionStore((state) => state.hasErrors);
  const saveState = useDecisionStore((state) => state.saveState);
  const autoSaveState = useDecisionStore((state) => state.autoSaveState);
  const setAutoSaveEnabled = useDecisionStore((state) => state.setAutoSaveEnabled);
  const setLastSavedAt = useDecisionStore((state) => state.setLastSavedAt);

  // Refs for timer management
  const saveTimerRef = useRef<NodeJS.Timeout | null>(null);
  const lastSaveAttemptRef = useRef<number>(0);
  const updateIntervalRef = useRef<NodeJS.Timeout | null>(null);
  
  // State to force re-render for time display updates
  const [, setTick] = useState(0);

  // Clear any existing timer
  const clearSaveTimer = useCallback(() => {
    if (saveTimerRef.current) {
      clearTimeout(saveTimerRef.current);
      saveTimerRef.current = null;
    }
  }, []);

  // Perform auto-save
  const performAutoSave = useCallback(async () => {
    // Check minimum interval
    const now = Date.now();
    if (now - lastSaveAttemptRef.current < AUTO_SAVE_MIN_INTERVAL_MS) {
      return;
    }

    lastSaveAttemptRef.current = now;

    try {
      await onSave();
      setLastSavedAt(new Date());
    } catch (error) {
      // Auto-save errors are silent - user can manually save
      console.warn('Auto-save failed:', error);
    }
  }, [onSave, setLastSavedAt]);

  // Schedule next auto-save
  const scheduleAutoSave = useCallback(() => {
    clearSaveTimer();

    // Only schedule if enabled, dirty, and no errors
    if (!autoSaveState.enabled || !isDirty || hasErrors || saveState.isSaving) {
      return;
    }

    saveTimerRef.current = setTimeout(() => {
      performAutoSave();
    }, AUTO_SAVE_INTERVAL_MS);
  }, [autoSaveState.enabled, isDirty, hasErrors, saveState.isSaving, clearSaveTimer, performAutoSave]);

  // Toggle auto-save
  const toggleAutoSave = useCallback(() => {
    const newEnabled = !autoSaveState.enabled;
    setAutoSaveEnabled(newEnabled);
    
    // Persist preference in localStorage
    if (typeof window !== 'undefined') {
      localStorage.setItem('autoSaveEnabled', JSON.stringify(newEnabled));
    }
  }, [autoSaveState.enabled, setAutoSaveEnabled]);

  // Load preference from localStorage on mount
  useEffect(() => {
    if (typeof window !== 'undefined') {
      const stored = localStorage.getItem('autoSaveEnabled');
      if (stored !== null) {
        setAutoSaveEnabled(JSON.parse(stored));
      }
    }
  }, [setAutoSaveEnabled]);

  // Schedule auto-save when conditions change
  useEffect(() => {
    if (enabled) {
      scheduleAutoSave();
    }

    return () => {
      clearSaveTimer();
    };
  }, [enabled, scheduleAutoSave, clearSaveTimer]);

  // Reset timer when save completes successfully
  useEffect(() => {
    if (!saveState.isSaving && isDirty && autoSaveState.enabled) {
      scheduleAutoSave();
    }
  }, [saveState.isSaving, isDirty, autoSaveState.enabled, scheduleAutoSave]);

  // Update time display periodically
  useEffect(() => {
    updateIntervalRef.current = setInterval(() => {
      // Force component to re-render for time update
      setTick(t => t + 1);
    }, 10000); // Update every 10 seconds

    return () => {
      if (updateIntervalRef.current) {
        clearInterval(updateIntervalRef.current);
      }
    };
  }, []);

  return {
    isAutoSaveEnabled: autoSaveState.enabled,
    lastSavedAt: autoSaveState.lastSavedAt,
    timeSinceLastSave: formatTimeSince(autoSaveState.lastSavedAt),
    toggleAutoSave,
  };
}
