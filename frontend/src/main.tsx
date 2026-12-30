import { QueryClientProvider } from '@tanstack/react-query'
import { ReactQueryDevtools } from '@tanstack/react-query-devtools'
import { LucideProvider } from 'lucide-react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { queryClient } from './api/client'
import App from './App'
import { AuthProvider } from './auth'
import { DevTools } from './devtools/DevTools'
import '@fontsource-variable/outfit'
import '@fontsource/space-mono/400.css'
import '@fontsource/space-mono/700.css'
import './index.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <LucideProvider size={20}>
        <AuthProvider>
          {import.meta.env.DEV ? (
            <DevTools>
              <App />
            </DevTools>
          ) : (
            <App />
          )}
        </AuthProvider>
      </LucideProvider>
      <ReactQueryDevtools />
    </QueryClientProvider>
  </StrictMode>,
)
