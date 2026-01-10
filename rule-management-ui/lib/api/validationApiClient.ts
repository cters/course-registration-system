/**
 * Validation API Client
 * 
 * Handles all validation-related API calls to the backend
 */

import type {
  DecisionGraphType,
  ValidationResult,
} from '@/lib/types/jdm-editor.interface';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || '';

// Helper function to build API URLs
const buildUrl = (path: string) => {
  if (!API_BASE_URL) {
    // Fallback to relative path if no API_BASE_URL is configured
    return path;
  }
  return `${API_BASE_URL}${path}`;
};

export const validationApiClient = {
  /**
   * Validate a decision definition
   * Called during editing (auto-validation)
   * 
   * POST /api/decisions/validate
   */
  async validateDecision(payload: {
    definition: DecisionGraphType;
    metadata?: { name: string; description: string };
    context?: 'draft' | 'publish';
  }): Promise<ValidationResult> {
    const response = await fetch(buildUrl('/decisions/validate'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({}));
      throw new Error(error.message || 'Validation failed');
    }

    const data = await response.json();
    return {
      valid: data.valid ?? (data.errors?.length === 0),
      errors: data.errors ?? [],
      warnings: data.warnings,
      validatedAt: data.validatedAt ? new Date(data.validatedAt) : new Date(),
    };
  },

  /**
   * Validate before publish
   * Same as validateDecision but with context: 'publish'
   * More strict validation decisions may apply
   */
  async validateBeforePublish(
    definition: DecisionGraphType
  ): Promise<ValidationResult> {
    return this.validateDecision({
      definition,
      context: 'publish',
    });
  },

  /**
   * Validate a decision's test cases
   * POST /api/decisions/{id}/validate-tests
   */
  async validateTestCases(
    decisionId: string,
    testCases: any[]
  ): Promise<ValidationResult> {
    const response = await fetch(
      buildUrl(`/decisions/${decisionId}/validate-tests`),
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ testCases }),
      }
    );

    if (!response.ok) {
      throw new Error('Test validation failed');
    }

    return response.json();
  },
};
