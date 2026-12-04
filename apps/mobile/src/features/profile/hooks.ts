import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { fetchInterests, fetchMyProfile } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { MyProfile, Photo } from "../../api/types";

export function useMyProfile() {
  return useQuery({ queryKey: queryKeys.myProfile, queryFn: fetchMyProfile });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: fetchInterests, staleTime: 24 * 3600_000 });
}

/** Wraps a profile mutation and stores the returned profile in the cache. */
export function useProfileMutation<TVars>(fn: (vars: TVars) => Promise<MyProfile>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSuccess: (data) => {
      queryClient.setQueryData(queryKeys.myProfile, data);
      void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
    }
  });
}

export function setCachedPhotos(queryClient: ReturnType<typeof useQueryClient>, photos: Photo[]) {
  queryClient.setQueryData<MyProfile>(queryKeys.myProfile, (data) =>
    data?.profile
      ? { ...data, profile: { ...data.profile, photos }, complete: data.profile.hasLocation && photos.length > 0 }
      : data
  );
}
