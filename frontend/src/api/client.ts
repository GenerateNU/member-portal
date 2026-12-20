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

export function errorMessage(error: unknown, fallback = 'Something went wrong'): string {
  if (!error) return fallback
  if (typeof error === 'string') return error || fallback
  if (error instanceof Error) return error.message || fallback
  const { detail, title, errors } = error as ErrorModel
  const details = errors?.map((e) => e.message).filter(Boolean)
  return details?.length ? `${detail ?? title}: ${details.join(', ')}` : (detail ?? title ?? fallback)
}
