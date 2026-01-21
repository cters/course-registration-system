/**
 * useInlineEdit Hook
 * 
 * Custom hook for managing inline editable text behavior
 * Supports: click-to-edit, keyboard navigation, validation, save/cancel
 */

import { useState, useCallback, useRef, useEffect } from 'react';

interface UseInlineEditOptions {
  /** Initial value */
  initialValue: string;
  /** Called when user saves (Enter or blur) */
  onSave: (value: string) => Promise<void>;
  /** Validation function - returns error message or null if valid */
  validate?: (value: string) => string | null;
  /** Minimum length for validation */
  minLength?: number;
  /** Maximum length for validation */
  maxLength?: number;
  /** Auto-select text when entering edit mode */
  selectOnEdit?: boolean;
  /** Placeholder text when value is empty */
  placeholder?: string;
}

interface UseInlineEditReturn {
  /** Current display value */
  value: string;
  /** Value being edited (only during edit mode) */
  editValue: string;
  /** Whether currently in edit mode */
  isEditing: boolean;
  /** Whether save is in progress */
  isSaving: boolean;
  /** Current validation error */
  error: string | null;
  /** Ref to attach to input element */
  inputRef: React.RefObject<HTMLInputElement>;
  /** Enter edit mode */
  startEditing: () => void;
  /** Cancel editing and revert */
  cancelEditing: () => void;
  /** Save changes */
  saveChanges: () => Promise<void>;
  /** Handle input change */
  handleChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  /** Handle key down events */
  handleKeyDown: (e: React.KeyboardEvent<HTMLInputElement>) => void;
  /** Handle blur event */
  handleBlur: () => void;
  /** Update value externally (e.g., from API response) */
  setValue: (newValue: string) => void;
}

export function useInlineEdit({
  initialValue,
  onSave,
  validate,
  minLength = 3,
  maxLength = 100,
  selectOnEdit = true,
  placeholder = 'Enter name...',
}: UseInlineEditOptions): UseInlineEditReturn {
  // State
  const [value, setValueState] = useState(initialValue);
  const [editValue, setEditValue] = useState(initialValue);
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  
  // Refs
  const inputRef = useRef<HTMLInputElement>(null);
  const originalValue = useRef(initialValue);

  // Sync with external value changes
  useEffect(() => {
    setValueState(initialValue);
    if (!isEditing) {
      setEditValue(initialValue);
      originalValue.current = initialValue;
    }
  }, [initialValue, isEditing]);

  // Built-in validation
  const validateValue = useCallback((val: string): string | null => {
    const trimmed = val.trim();
    
    if (!trimmed) {
      return 'Name cannot be empty';
    }
    
    if (trimmed.length < minLength) {
      return `Name must be at least ${minLength} characters`;
    }
    
    if (trimmed.length > maxLength) {
      return `Name must be under ${maxLength} characters`;
    }
    
    // Custom validation
    if (validate) {
      return validate(trimmed);
    }
    
    return null;
  }, [minLength, maxLength, validate]);

  // Enter edit mode
  const startEditing = useCallback(() => {
    setIsEditing(true);
    setEditValue(value);
    originalValue.current = value;
    setError(null);
    
    // Focus and select after render
    requestAnimationFrame(() => {
      if (inputRef.current) {
        inputRef.current.focus();
        if (selectOnEdit) {
          inputRef.current.select();
        }
      }
    });
  }, [value, selectOnEdit]);

  // Cancel editing and revert
  const cancelEditing = useCallback(() => {
    setIsEditing(false);
    setEditValue(originalValue.current);
    setError(null);
  }, []);

  // Save changes
  const saveChanges = useCallback(async () => {
    const trimmedValue = editValue.trim();
    
    // Validate
    const validationError = validateValue(trimmedValue);
    if (validationError) {
      setError(validationError);
      return;
    }
    
    // Check if value actually changed
    if (trimmedValue === originalValue.current) {
      setIsEditing(false);
      setError(null);
      return;
    }
    
    try {
      setIsSaving(true);
      setError(null);
      
      await onSave(trimmedValue);
      
      // Success: update value and exit edit mode
      setValueState(trimmedValue);
      originalValue.current = trimmedValue;
      setIsEditing(false);
    } catch (err) {
      // Error: show error, keep in edit mode
      setError(err instanceof Error ? err.message : 'Failed to save');
      // Re-focus input on error
      inputRef.current?.focus();
    } finally {
      setIsSaving(false);
    }
  }, [editValue, validateValue, onSave]);

  // Handle input change
  const handleChange = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const newValue = e.target.value;
    setEditValue(newValue);
    
    // Clear error on typing
    if (error) {
      setError(null);
    }
  }, [error]);

  // Handle keyboard events
  const handleKeyDown = useCallback((e: React.KeyboardEvent<HTMLInputElement>) => {
    switch (e.key) {
      case 'Enter':
        e.preventDefault();
        saveChanges();
        break;
      case 'Escape':
        e.preventDefault();
        cancelEditing();
        break;
      case 'Tab':
        // Let Tab work normally but save first
        saveChanges();
        break;
    }
  }, [saveChanges, cancelEditing]);

  // Handle blur event
  const handleBlur = useCallback(() => {
    // Small delay to handle click on save button
    setTimeout(() => {
      if (isEditing && !isSaving) {
        saveChanges();
      }
    }, 150);
  }, [isEditing, isSaving, saveChanges]);

  // External value setter
  const setValue = useCallback((newValue: string) => {
    setValueState(newValue);
    if (!isEditing) {
      setEditValue(newValue);
      originalValue.current = newValue;
    }
  }, [isEditing]);

  return {
    value,
    editValue,
    isEditing,
    isSaving,
    error,
    inputRef: inputRef as React.RefObject<HTMLInputElement>,
    startEditing,
    cancelEditing,
    saveChanges,
    handleChange,
    handleKeyDown,
    handleBlur,
    setValue,
  };
}

export default useInlineEdit;
