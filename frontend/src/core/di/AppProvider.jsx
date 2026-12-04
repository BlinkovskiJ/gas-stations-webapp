import React, { createContext, useContext, useMemo } from 'react';
import { createAppContainer } from './container';

const DependencyContext = createContext(null);

export function AppProvider({ container, children }) {
  const resolved = useMemo(() => container || createAppContainer(), [container]);
  return <DependencyContext.Provider value={resolved}>{children}</DependencyContext.Provider>;
}

export function useDependencies() {
  const ctx = useContext(DependencyContext);
  if (!ctx) {
    throw new Error('useDependencies must be used inside AppProvider');
  }
  return ctx;
}
