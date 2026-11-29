import { useMutation, useQuery } from "@tanstack/react-query";
import { photosApi, profileApi } from "../api/endpoints";
import { queryClient, queryKeys } from "../api/queryClient";
import type { MyProfileState, Photo, Preferences, ProfileInput } from "../api/types";
import { photoFormData, type PickedPhoto } from "../lib/images";

export function useMyProfile(enabled = true) {
  return useQuery({ queryKey: queryKeys.myProfile, queryFn: profileApi.mine, enabled });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interests, staleTime: Infinity });
}

function storeProfile(state: MyProfileState) {
  queryClient.setQueryData(queryKeys.myProfile, state);
  // Preferences/location/visibility changes affect discovery results.
  void queryClient.invalidateQueries({ queryKey: queryKeys.discover });
}

function storePhotos(photos: Photo[]) {
  queryClient.setQueryData<MyProfileState>(queryKeys.myProfile, (prev) =>
    prev
      ? {
          ...prev,
          photos,
          completion: {
            ...prev.completion,
            hasPhoto: photos.length > 0,
            isComplete: prev.completion.hasProfile && prev.completion.hasPreferences && photos.length > 0
          }
        }
      : prev
  );
}

export function useSaveProfile() {
  return useMutation({ mutationFn: (input: ProfileInput) => profileApi.save(input), onSuccess: storeProfile });
}

export function useSavePreferences() {
  return useMutation({ mutationFn: (prefs: Preferences) => profileApi.savePreferences(prefs), onSuccess: storeProfile });
}

export function useSetLocation() {
  return useMutation({
    mutationFn: (coords: { latitude: number; longitude: number }) => profileApi.setLocation(coords.latitude, coords.longitude),
    onSuccess: storeProfile
  });
}

export function useClearLocation() {
  return useMutation({ mutationFn: profileApi.clearLocation, onSuccess: storeProfile });
}

export function useSetPrivacy() {
  return useMutation({
    mutationFn: (privacy: { discoverable?: boolean; showDistance?: boolean }) => profileApi.setPrivacy(privacy),
    onSuccess: storeProfile
  });
}

export function useUploadPhoto() {
  return useMutation({
    mutationFn: async (photo: PickedPhoto) => photosApi.upload(await photoFormData(photo)),
    onSuccess: storePhotos
  });
}

export function useReplacePhoto() {
  return useMutation({
    mutationFn: async ({ photoId, photo }: { photoId: string; photo: PickedPhoto }) =>
      photosApi.replace(photoId, await photoFormData(photo)),
    onSuccess: storePhotos
  });
}

export function useDeletePhoto() {
  return useMutation({ mutationFn: (photoId: string) => photosApi.remove(photoId), onSuccess: storePhotos });
}

export function useReorderPhotos() {
  return useMutation({ mutationFn: (ids: string[]) => photosApi.reorder(ids), onSuccess: storePhotos });
}
