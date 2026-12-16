import { useMutation, useQuery } from "@tanstack/react-query";
import { photosApi, profileApi } from "../../api/endpoints";
import type { OwnProfile, Photo, Preferences, Privacy, ProfileInput } from "../../api/types";
import { queryClient, queryKeys } from "../../state/queryClient";

export function useOwnProfile(enabled = true) {
  return useQuery({ queryKey: queryKeys.ownProfile, queryFn: profileApi.getOwn, enabled });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interests, staleTime: Infinity });
}

function storeProfile(profile: OwnProfile) {
  queryClient.setQueryData(queryKeys.ownProfile, profile);
  void queryClient.invalidateQueries({ queryKey: queryKeys.me });
  void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
}

export function useSaveProfile() {
  return useMutation({ mutationFn: (input: ProfileInput) => profileApi.save(input), onSuccess: storeProfile });
}

export function useSavePreferences() {
  return useMutation({ mutationFn: (prefs: Preferences) => profileApi.savePreferences(prefs), onSuccess: storeProfile });
}

export function useSavePrivacy() {
  return useMutation({ mutationFn: (privacy: Partial<Privacy>) => profileApi.savePrivacy(privacy), onSuccess: storeProfile });
}

export function useSaveLocation() {
  return useMutation({
    mutationFn: (location: { latitude: number | null; longitude: number | null; city: string }) => profileApi.saveLocation(location),
    onSuccess: storeProfile
  });
}

function storePhotos(photos: Photo[]) {
  queryClient.setQueryData<OwnProfile>(queryKeys.ownProfile, (profile) =>
    profile ? { ...profile, photos, complete: photos.length > 0 } : profile
  );
  void queryClient.invalidateQueries({ queryKey: queryKeys.me });
}

type PhotoMutation =
  | { kind: "upload"; form: FormData }
  | { kind: "replace"; photoId: string; form: FormData }
  | { kind: "remove"; photoId: string }
  | { kind: "reorder"; photoIds: string[] };

export function usePhotoMutation() {
  return useMutation({
    mutationFn: (m: PhotoMutation) => {
      switch (m.kind) {
        case "upload":
          return photosApi.upload(m.form);
        case "replace":
          return photosApi.replace(m.photoId, m.form);
        case "remove":
          return photosApi.remove(m.photoId);
        case "reorder":
          return photosApi.reorder(m.photoIds);
      }
    },
    onSuccess: storePhotos
  });
}
