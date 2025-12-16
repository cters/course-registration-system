/**
 * DMNDI Float Parser Utility
 * 
 * Fixes malformed DMNDI numeric values like:
 * - "135.64.0" → 135.64
 * - "100.0" → 100
 * - "NaN" → 0
 * - "" → 0
 * - "abc" → 0
 * 
 * This ensures coordinates render correctly and arrow heads don't disappear
 */

/**
 * Parse and sanitize a DMNDI coordinate value
 * Removes invalid characters and returns valid float or 0
 */
export function parseDMNFloat(value: string | number | undefined | null): number {
  // Handle null/undefined
  if (value === null || value === undefined) {
    return 0;
  }

  // If already a number, return if valid
  if (typeof value === 'number') {
    return Number.isFinite(value) ? value : 0;
  }

  // Convert to string
  const str = String(value).trim();

  // Empty string
  if (!str) {
    return 0;
  }

  // Sanitize: keep only digits, decimal point, minus sign
  // Remove consecutive dots: "135.64.0" → "135.640"
  let sanitized = str.replace(/[^0-9.-]/g, '');

  // Fix multiple decimal points: take only first occurrence and everything after second dot as trailing zeros
  const parts = sanitized.split('.');
  if (parts.length > 2) {
    // Multiple dots detected: "135.64.0" → parts = ["135", "64", "0"]
    // Take first part and first decimal: "135.64"
    sanitized = parts[0] + '.' + parts[1];
  }

  // Parse float
  const parsed = parseFloat(sanitized);

  // Return parsed if valid, otherwise 0
  return Number.isFinite(parsed) ? parsed : 0;
}

/**
 * Parse dimension (width/height) - ensures non-negative
 */
export function parseDMNDimension(value: string | number | undefined | null): number {
  const parsed = parseDMNFloat(value);
  return Math.max(0, parsed); // Ensure non-negative
}

/**
 * Parse percentage value (0-100)
 */
export function parseDMNPercentage(value: string | number | undefined | null): number {
  const parsed = parseDMNFloat(value);
  return Math.max(0, Math.min(100, parsed)); // Clamp to 0-100
}
