import {
  useMutation,
  useQuery,
  type UseMutationOptions,
  type UseQueryOptions,
} from '@tanstack/react-query';
import {
  type regionservicev1_Region,
  type regionservicev1_ListRegionResponse,
  type regionservicev1_ListRegionChildrenRequest,
  type regionservicev1_ListRegionChildrenResponse,
  type regionservicev1_TreeRegionRequest,
  type regionservicev1_TreeRegionResponse,
  type regionservicev1_CreateRegionRequest,
  type regionservicev1_DeleteRegionRequest,
  type regionservicev1_GetRegionRequest,
} from '@/api/generated/admin/service/v1';
import { makeUpdateMask, type PaginationQuery, queryClient } from '@go-wind/admin-react';
import { apiClient } from '@/api/client';

// ==============================
// 区域（省/市/区县）管理
// ==============================

/** 完整区域树（省 → 市 → 区县）。区域是平台全局参考数据，变动极少，缓存即可。 */
export function useRegionTree(
  req: regionservicev1_TreeRegionRequest = {},
  options?: UseQueryOptions<regionservicev1_TreeRegionResponse, Error>,
) {
  return useQuery({
    queryKey: ['regionTree', req],
    queryFn: () => apiClient.regionService.Tree(req),
    ...options,
  });
}

export async function fetchRegionTree(req: regionservicev1_TreeRegionRequest = {}) {
  return queryClient.fetchQuery({
    queryKey: ['regionTree', req],
    queryFn: () => apiClient.regionService.Tree(req),
    retry: 0,
  });
}

/** 子区域（懒加载 / 级联选择）。 */
export function useListRegionChildren(
  req: regionservicev1_ListRegionChildrenRequest,
  options?: UseQueryOptions<regionservicev1_ListRegionChildrenResponse, Error>,
) {
  return useQuery({
    queryKey: ['listRegionChildren', req],
    queryFn: () => apiClient.regionService.ListChildren(req),
    ...options,
  });
}

export function useListRegions(
  query: PaginationQuery,
  options?: UseQueryOptions<regionservicev1_ListRegionResponse, Error>,
) {
  return useQuery({
    queryKey: ['listRegions', query],
    queryFn: () => apiClient.regionService.List(query.toRawParams()),
    ...options,
  });
}

export function useGetRegion(
  req: regionservicev1_GetRegionRequest,
  options?: UseQueryOptions<regionservicev1_Region, Error>,
) {
  return useQuery({
    queryKey: ['getRegion', req],
    queryFn: () => apiClient.regionService.Get(req),
    ...options,
  });
}

export function useCreateRegion(
  options?: UseMutationOptions<{}, Error, regionservicev1_CreateRegionRequest>,
) {
  return useMutation({
    mutationFn: (data) => apiClient.regionService.Create(data),
    ...options,
  });
}

export function useUpdateRegion(
  options?: UseMutationOptions<{}, Error, { id: string; values: Record<string, any> }>,
) {
  return useMutation({
    mutationFn: ({ id, values }: { id: string; values: Record<string, any> }) =>
      apiClient.regionService.Update({
        id,
        data: { ...values } as any,
        updateMask: makeUpdateMask(Object.keys(values ?? {})),
      }),
    ...options,
  });
}

export function useDeleteRegion(
  options?: UseMutationOptions<{}, Error, regionservicev1_DeleteRegionRequest>,
) {
  return useMutation({
    mutationFn: (data) => apiClient.regionService.Delete(data),
    ...options,
  });
}
