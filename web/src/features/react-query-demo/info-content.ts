import type { InfobarContent } from '@/components/ui/infobar';

export const reactQueryInfoContent: InfobarContent = {
  title: 'React Query Pattern',
  sections: [
    {
      title: 'Client Fetching',
      description:
        'The page fetches on the client with useQuery(). The query client is mounted once at the app root, so every route shares the same cache.',
      links: [
        {
          title: 'TanStack Query Docs',
          url: 'https://tanstack.com/query/latest/docs/framework/react/overview'
        }
      ]
    },
    {
      title: 'Query Options',
      description:
        'Query keys and fetch functions are defined in a shared queryOptions() object. This keeps keys consistent wherever the query is used.',
      links: [
        {
          title: 'queryOptions API',
          url: 'https://tanstack.com/query/latest/docs/framework/react/reference/queryOptions'
        }
      ]
    },
    {
      title: 'Loading And Error States',
      description:
        'isPending renders a skeleton, and isError renders a friendly retry card. The PokéAPI request never blocks the rest of the page.',
      links: []
    }
  ]
};