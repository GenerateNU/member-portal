import { QueryClient } from '@tanstack/react-query'
import { client } from './gen/client.gen'
import type { ErrorModel } from './gen/types.gen'

export * from './gen'
export * from './gen/@tanstack/react-query.gen'

type TokenProvider = () => Promise<string | null>

let getToken: TokenProvider = async () => null
let onUnauthorized: () => void = () => {}

export function setTokenProvider(provider: TokenProvider) {
  getToken = provider
}

export function setUnauthorizedHandler(handler: () => void) {
  onUnauthorized = handler
}

client.setConfig({
  baseUrl: window.location.origin,
  auth: async () => (await getToken()) ?? undefined,
})

client.interceptors.response.use((response, request) => {
  if (response.status === 401 && request.headers.has('Authorization')) onUnauthorized()
  return response
})

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (failureCount, error) => !isClientError(error) && failureCount < 2,
    },
  },
})

function isClientError(error: unknown) {
  const status = (error as ErrorModel | null)?.status
  return typeof status === 'number' && status >= 400 && status < 500
}

/** `details` holds the API's separate points, such as each capability that would do or each invalid field. */
export function describeError(error: unknown, fallback = 'Something went wrong') {
  if (typeof error === 'string') return { summary: error || fallback, details: [] }
  if (error instanceof Error) return { summary: error.message || fallback, details: [] }
  const { detail, title, errors } = (error ?? {}) as Partial<ErrorModel>
  return { summary: detail ?? title ?? fallback, details: errors?.flatMap((e) => e.message || []) ?? [] }
}

export function errorMessage(error: unknown, fallback?: string): string {
  const { summary, details } = describeError(error, fallback)
  return details.length ? `${summary}: ${details.join(', ')}` : summary
}
