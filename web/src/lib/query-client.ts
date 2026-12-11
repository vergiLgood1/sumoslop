import { QueryClient } from '@tanstack/react-query';

function makeQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        // One minute of staleness keeps navigation snappy without showing stale money for
        // long; mutations invalidate explicitly.
        staleTime: 60 * 1000,
        retry: 1,
        refetchOnWindowFocus: false
      }
    }
  });
}

let browserQueryClient: QueryClient | undefined;

/** One client for the tab, so a remount never throws the cache away. */
export function getQueryClient() {
  if (!browserQueryClient) browserQueryClient = makeQueryClient();
  return browserQueryClient;
}
