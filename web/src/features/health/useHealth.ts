import { useQuery } from '@tanstack/react-query';
import { ApiError, api } from '../../shared/api/client.ts';

export function useHealth() {
  return useQuery({
    queryKey: ['health'],
    queryFn: async ({ signal }) => {
      const { data, error } = await api.GET('/api/health', { signal });
      if (error) throw new ApiError(error);
      return data;
    },
    retry: false,
  });
}
