import { useState, useCallback } from 'react';
import { parseDmnXml, generateDmnXml, DmnDefinitions, DmnDecisionTable } from '@/shared/utils/dmnParser';

interface UseDmnParserReturn {
  parseDmn: (xmlContent: string) => DmnDefinitions | null;
  generateDmn: (decisionTable: DmnDecisionTable, decisionName?: string) => string;
  loading: boolean;
  error: string | null;
}

export const useDmnParser = (): UseDmnParserReturn => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const parseDmn = useCallback((xmlContent: string): DmnDefinitions | null => {
    setLoading(true);
    setError(null);

    try {
      if (!xmlContent || xmlContent.trim() === '') {
        setError('No XML content provided');
        setLoading(false);
        return null;
      }

      const result = parseDmnXml(xmlContent);
      
      if (!result) {
        setError('Failed to parse DMN XML');
        setLoading(false);
        return null;
      }

      setLoading(false);
      return result;
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Unknown error occurred';
      setError(errorMessage);
      setLoading(false);
      return null;
    }
  }, []);

  const generateDmn = useCallback((decisionTable: DmnDecisionTable, decisionName: string = 'Decision'): string => {
    setLoading(true);
    setError(null);

    try {
      const xml = generateDmnXml(decisionTable, decisionName);
      setLoading(false);
      return xml;
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Unknown error occurred';
      setError(errorMessage);
      setLoading(false);
      return '';
    }
  }, []);

  return {
    parseDmn,
    generateDmn,
    loading,
    error
  };
};

export default useDmnParser;
