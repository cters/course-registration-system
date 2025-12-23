/**
 * Debug Helper for Decision Service DMN File Loading
 * Shows detailed logs about fetching DMN file from API
 * 
 * How to use:
 * 1. Open browser DevTools (F12)
 * 2. Go to Console tab
 * 3. Look for logs with emoji prefixes (🔄, ✅, ❌, 💥, 📝)
 * 4. Follow the logs to see the complete flow
 */

import { useState, useEffect } from 'react';
import { Card, Button, Collapse, Space, Tag, Empty, Spin } from 'antd';
import { CopyOutlined, CheckOutlined } from '@ant-design/icons';

interface DebugLog {
  timestamp: string;
  type: 'loading' | 'success' | 'error' | 'info' | 'network';
  icon: string;
  message: string;
  details?: any;
}

/**
 * DebugPanel Component - Shows all API calls and responses
 * Add this component to decision-service/page.tsx for debugging
 * 
 * Usage in page:
 * {process.env.NODE_ENV === 'development' && <DebugPanel />}
 */
export const DebugPanel = () => {
  const [logs, setLogs] = useState<DebugLog[]>([]);
  const [copied, setCopied] = useState(false);

  // Intercept console logs
  useEffect(() => {
    const originalLog = console.log;
    const originalError = console.error;
    const originalWarn = console.warn;

    const addLog = (type: DebugLog['type'], message: string, details?: any) => {
      const timestamp = new Date().toLocaleTimeString();
      let icon = '📝';
      
      if (message.startsWith('🔄')) icon = '🔄';
      else if (message.startsWith('✅')) icon = '✅';
      else if (message.startsWith('❌')) icon = '❌';
      else if (message.startsWith('💥')) icon = '💥';
      else if (message.startsWith('⚠️')) icon = '⚠️';

      setLogs(prev => [...prev, {
        timestamp,
        type,
        icon,
        message: message.replace(/^[🔄✅❌💥⚠️]\s*/, ''),
        details
      }]);
    };

    console.log = function(...args) {
      const message = args[0];
      const details = args.slice(1);
      
      // Only capture Decision Service related logs
      if (typeof message === 'string' && (
        message.includes('🔄') ||
        message.includes('✅') ||
        message.includes('❌') ||
        message.includes('💥') ||
        message.includes('Loading model') ||
        message.includes('model source') ||
        message.includes('Response status') ||
        message.includes('Fetching')
      )) {
        addLog('info', message, details.length > 0 ? details : undefined);
      }
      
      originalLog.apply(console, args);
    };

    console.error = function(...args) {
      const message = args[0];
      const details = args.slice(1);
      addLog('error', message, details.length > 0 ? details : undefined);
      originalError.apply(console, args);
    };

    console.warn = function(...args) {
      const message = args[0];
      const details = args.slice(1);
      addLog('info', message, details.length > 0 ? details : undefined);
      originalWarn.apply(console, args);
    };

    return () => {
      console.log = originalLog;
      console.error = originalError;
      console.warn = originalWarn;
    };
  }, []);

  const copyLogs = () => {
    const logsText = logs.map(log => 
      `[${log.timestamp}] ${log.icon} ${log.message}${log.details ? '\\n' + JSON.stringify(log.details, null, 2) : ''}`
    ).join('\\n');
    
    navigator.clipboard.writeText(logsText);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const getStatusColor = (type: DebugLog['type']) => {
    switch(type) {
      case 'success': return 'success';
      case 'error': return 'error';
      case 'loading': return 'processing';
      default: return 'default';
    }
  };

  const lastLog = logs[logs.length - 1];
  const hasErrors = logs.some(l => l.type === 'error');

  return (
    <Card 
      title="🔍 Debug Panel - DMN File Loading"
      style={{ margin: '16px', background: '#fafafa' }}
      size="small"
    >
      <Space direction="vertical" style={{ width: '100%' }} size="small">
        {/* Status Summary */}
        <div style={{ display: 'flex', gap: '8px', alignItems: 'center' }}>
          <span><strong>Status:</strong></span>
          {hasErrors ? (
            <Tag color="error">❌ Errors Found</Tag>
          ) : logs.length === 0 ? (
            <Tag color="default">⏳ Waiting...</Tag>
          ) : logs.some(l => l.message.includes('Model source loaded')) ? (
            <Tag color="success">✅ DMN File Loaded</Tag>
          ) : (
            <Tag color="processing">🔄 Loading...</Tag>
          )}
          <span style={{ marginLeft: '12px', color: '#666' }}>
            Total logs: <strong>{logs.length}</strong>\n          </span>
        </div>

        {/* Copy Logs Button */}
        <Button 
          size="small" 
          icon={copied ? <CheckOutlined /> : <CopyOutlined />}
          onClick={copyLogs}
        >
          {copied ? 'Copied!' : 'Copy All Logs'}
        </Button>

        {/* Logs List */}
        {logs.length === 0 ? (
          <Empty 
            description="No logs yet" 
            style={{ margin: '16px 0' }}
          />
        ) : (
          <Collapse
            items={logs.map((log, idx) => ({
              key: idx,
              label: (
                <div style={{ display: 'flex', gap: '8px', alignItems: 'center', flex: 1 }}>
                  <span style={{ fontSize: '18px' }}>{log.icon}</span>
                  <span style={{ flex: 1, fontSize: '12px' }}>{log.message}</span>
                  <span style={{ color: '#999', fontSize: '11px' }}>[{log.timestamp}]</span>
                </div>
              ),
              children: (
                <div style={{ 
                  background: '#fff', 
                  padding: '8px', 
                  borderRadius: '4px',
                  border: '1px solid #eee',
                  fontFamily: 'monospace',
                  fontSize: '12px',
                  whiteSpace: 'pre-wrap',
                  wordBreak: 'break-word',
                  maxHeight: '200px',
                  overflow: 'auto'
                }}>
                  {log.details 
                    ? JSON.stringify(log.details, null, 2)
                    : log.message
                  }
                </div>
              ),
            }))}
          />
        )}

        {/* Summary */}
        {lastLog && (
          <div style={{ 
            padding: '8px', 
            background: '#f0f2f5', 
            borderRadius: '4px',
            fontSize: '12px'
          }}>
            <strong>Last Update:</strong> {lastLog.timestamp} - {lastLog.icon} {lastLog.message}
          </div>
        )}
      </Space>
    </Card>
  );
};

/**
 * Quick Debug Checklist - Print this in console
 * Use this to verify the DMN fetch flow
 */
export const printDebugChecklist = () => {
  console.clear();
  console.log('%c🔍 DECISION SERVICE DMN DEBUG CHECKLIST', 'font-size: 18px; color: #0066cc; font-weight: bold;');
  console.log('%c═══════════════════════════════════════════════════', 'color: #0066cc;');
  
  console.log('\\n%c📋 What to look for:', 'font-size: 14px; font-weight: bold;');
  
  console.log('%c✅ STEP 1: Component Mount', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  console.log('Look for: "🔄 Loading model data for ID: [modelId]"');
  
  console.log('%c✅ STEP 2: Fetch Request', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  console.log('Look for: "🔄 Fetching model source from: http://localhost:8080/repository/models/[id]/source"');
  
  console.log('%c✅ STEP 3: Response Received', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  console.log('Look for: "✅ Response status: 200" (or other status code)');
  console.log('           "✅ Response ok: true"');
  
  console.log('%c✅ STEP 4: Data Loaded', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  console.log('Look for: "✅ Model source loaded, length: [number]"');
  console.log('           "✅ Model source preview: <?xml version..."');
  
  console.log('%c✅ STEP 5: State Updated', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  console.log('Look for: "✅ Setting XML from loaded source, length: [number]"');
  
  console.log('\\n%c❌ Errors to watch for:', 'font-size: 12px; color: #cc0000; font-weight: bold;');
  console.log('- "⚠️ Failed to load model data"');
  console.log('- "❌ Error response: {status: 404}"');
  console.log('- "💥 Network error"');
  console.log('- "Response status: 401/403"');
  
  console.log('\\n%c🔧 Common Issues & Solutions:', 'font-size: 12px; font-weight: bold;');
  console.log('\\n📌 Issue: Status 404 (Model not found)');
  console.log('   Solution: Check if modelId is correct in URL params');
  
  console.log('\\n📌 Issue: Status 401/403 (Authentication failed)');
  console.log('   Solution: Check API credentials (NEXT_PUBLIC_API_USERNAME/PASSWORD)');
  
  console.log('\\n📌 Issue: No response (network error)');
  console.log('   Solution: Check if API server is running on http://localhost:8080');
  
  console.log('\\n📌 Issue: Response ok but data is empty');
  console.log('   Solution: Check if model source is saved in the database');
  
  console.log('\\n%c═══════════════════════════════════════════════════', 'color: #0066cc;');
  console.log('%c💡 TIP: Open Network tab in DevTools to see actual HTTP requests', 'color: #666; font-style: italic;');
};

/**
 * Run this in browser console to see the checklist:
 * import { printDebugChecklist } from '@/components/DebugPanel'
 * printDebugChecklist()
 */
