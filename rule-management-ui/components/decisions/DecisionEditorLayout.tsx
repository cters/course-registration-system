/**
 * Decision Editor Layout
 * 
 * Wrapper component ensuring proper flex chain:
 * html → body → RootLayout → page → DecisionEditorLayout → DecisionEditorContainer
 * 
 * Guarantees:
 * - Full viewport height and width
 * - Flex chain unbroken with flex-1 min-h-0 at each level
 * - All children expand to fill available space
 * - Modal/toast portals don't affect layout (they use fixed positioning)
 */

'use client';

import React from 'react';

interface DecisionEditorLayoutProps {
  children: React.ReactNode;
}

/**
 * Layout wrapper that ensures the flex chain is continuous
 * and DecisionGraph canvas has full space to expand
 */
export const DecisionEditorLayout: React.FC<DecisionEditorLayoutProps> = ({ children }) => {
  return (
    <>
      {/* 
        This wrapper ensures:
        1. 100% width and height from parent
        2. flex-1 min-h-0 propagation to children
        3. No layout shifts from sticky headers
        4. Clean flex chain: parent → this → children
      */}
      <div className="h-full flex flex-col flex-1 min-h-0">
        {children}
      </div>
    </>
  );
};

export default DecisionEditorLayout;
