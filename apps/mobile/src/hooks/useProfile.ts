import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { isApiError } from "../api/client";
import { clearLocation, fetchMyProfile, listInterests, saveLocation, savePreferences, savePrivacy, saveProfile } from "../api/profile";
import { deletePhoto, replacePhoto, reorderPhotos, uploadPhoto, type LocalImage } from "../api/photos";
import { queryKeys } from "../api/queryKeys";
import type { MyProfile, Photo, Preferences, Privacy, ProfileInput } from "../api/types";

/** Own profile; resolves to null before onboarding (API answers 404 profile_not_found). */
export function useMyProfile() {
  return useQuery<MyProfile | null>({
    queryKey: queryKeys.myProfile,
    queryFn: async () => {
      try {
        return await fetchMyProfile();
      } catch (error) {
        if (isApiError(error) && error.status === 404) {
          return null;
        }
        throw error;
      }
    }
  });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: listInterests, staleTime: 60 * 60_000 });
}

function useProfileMutation<TInput>(mutationFn: (input: TInput) => Promise<MyProfile>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSuccess: (profile) => {
      queryClient.setQueryData(queryKeys.myProfile, profile);
      void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
    }
  });
}

export function useSaveProfile() {
  return useProfileMutation((input: ProfileInput) => saveProfile(input));
}

export function useSavePreferences() {
  return useProfileMutation((input: Preferences) => savePreferences(input));
}

export function useSavePrivacy() {
  return useProfileMutation((input: Privacy) => savePrivacy(input));
}

export function useSaveLocation() {
  return useProfileMutation((coords: { latitude: number; longitude: number }) =>
    saveLocation(coords.latitude, coords.longitude)
  );
}

export function useClearLocation() {
  return useProfileMutation((_input: void) => clearLocation());
}

function updatePhotos(profile: MyProfile | null | undefined, photos: Photo[]): MyProfile | null | undefined {
  if (!profile) {
    return profile;
  }
  const sorted = [...photos].sort((a, b) => a.position - b.position);
  return { ...profile, photos: sorted, completed: sorted.length > 0 };
}

/** Photo mutations refresh the profile afterwards so signed URLs and positions stay authoritative. */
export function usePhotoMutations() {
  const queryClient = useQueryClient();
  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });

  const upload = useMutation({
    mutationFn: (image: LocalImage) => uploadPhoto(image),
    onSuccess: (photo) => {
      queryClient.setQueryData<MyProfile | null>(queryKeys.myProfile, (profile) =>
        updatePhotos(profile, [...(profile?.photos ?? []), photo])
      );
      void refresh();
    }
  });

  const replace = useMutation({
    mutationFn: ({ photoId, image }: { photoId: string; image: LocalImage }) => replacePhoto(photoId, image),
    onSuccess: () => refresh()
  });

  const remove = useMutation({
    mutationFn: (photoId: string) => deletePhoto(photoId),
    onSuccess: (_result, photoId) => {
      queryClient.setQueryData<MyProfile | null>(queryKeys.myProfile, (profile) =>
        updatePhotos(profile, (profile?.photos ?? []).filter((photo) => photo.id !== photoId))
      );
      void refresh();
    }
  });

  const reorder = useMutation({
    mutationFn: (photoIds: string[]) => reorderPhotos(photoIds),
    onSuccess: (photos) => {
      queryClient.setQueryData<MyProfile | null>(queryKeys.myProfile, (profile) => updatePhotos(profile, photos));
    }
  });

  return { upload, replace, remove, reorder };
}
