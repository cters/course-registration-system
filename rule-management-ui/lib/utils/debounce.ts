/**
 * Debounce utility
 * 
 * Delays function execution and allows cancellation
 */

export interface DebouncedFunction<T extends (...args: any[]) => any> {
  (...args: Parameters<T>): void;
  cancel: () => void;
  flush: () => void;
}

/**
 * Debounce function execution
 * 
 * @param func - Function to debounce
 * @param wait - Delay in milliseconds
 * @returns Debounced function with cancel() and flush() methods
 * 
 * @example
 * const handleSearch = debounce((query: string) => {
 *   fetch(`/api/search?q=${query}`);
 * }, 500);
 * 
 * input.addEventListener('input', (e) => {
 *   handleSearch(e.target.value);
 * });
 * 
 * // Cancel pending execution
 * handleSearch.cancel();
 * 
 * // Force immediate execution
 * handleSearch.flush();
 */
export function debounce<T extends (...args: any[]) => any>(
  func: T,
  wait: number
): DebouncedFunction<T> {
  let timeoutId: NodeJS.Timeout | null = null;
  let lastArgs: Parameters<T> | null = null;

  function debounced(...args: Parameters<T>) {
    lastArgs = args;

    if (timeoutId) {
      clearTimeout(timeoutId);
    }

    timeoutId = setTimeout(() => {
      if (lastArgs) {
        func(...lastArgs);
      }
      timeoutId = null;
      lastArgs = null;
    }, wait);
  }

  debounced.cancel = () => {
    if (timeoutId) {
      clearTimeout(timeoutId);
      timeoutId = null;
      lastArgs = null;
    }
  };

  debounced.flush = () => {
    if (timeoutId && lastArgs) {
      clearTimeout(timeoutId);
      func(...lastArgs);
      timeoutId = null;
      lastArgs = null;
    }
  };

  return debounced;
}

/**
 * Throttle function execution
 * 
 * @param func - Function to throttle
 * @param limit - Delay in milliseconds
 * @returns Throttled function
 */
export function throttle<T extends (...args: any[]) => any>(
  func: T,
  limit: number
): DebouncedFunction<T> {
  let inThrottle = false;
  let lastArgs: Parameters<T> | null = null;

  function throttled(...args: Parameters<T>) {
    lastArgs = args;

    if (!inThrottle) {
      func(...args);
      inThrottle = true;
      setTimeout(() => {
        inThrottle = false;
      }, limit);
    }
  }

  throttled.cancel = () => {
    lastArgs = null;
  };

  throttled.flush = () => {
    if (lastArgs) {
      func(...lastArgs);
    }
  };

  return throttled;
}
