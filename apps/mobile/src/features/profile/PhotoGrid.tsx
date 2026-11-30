import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { photosApi } from "../../api/endpoints";
import type { MyProfile, Photo as PhotoModel } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import { MAX_PHOTOS } from "../../lib/validation";
import { useTheme } from "../../theme";
import { Photo, Text, useFeedback } from "../../ui";
import { pickPhoto } from "./media";

/**
 * Photo manager: add, replace, delete and choose the main photo (first slot).
 * Server state is the source of truth; the profile query is updated after
 * each operation.
 */
export function PhotoGrid({ photos }: { photos: PhotoModel[] }) {
  const { colors, radii } = useTheme();
  const client = useQueryClient();
  const { toast, confirm, choose } = useFeedback();
  const [busySlot, setBusySlot] = useState<number | null>(null);

  const setPhotos = (next: PhotoModel[]) => {
    // `me` (onboarding status) is deliberately not refreshed here so that
    // the first upload does not end onboarding before its last step.
    client.setQueryData<MyProfile>(queryKeys.profile, (p) => (p ? { ...p, photos: next } : p));
  };

  const run = useMutation({
    mutationFn: async (fn: () => Promise<PhotoModel[]>) => fn(),
    onSuccess: setPhotos,
    onError: (err) => toast(errorMessage(err), "danger"),
    onSettled: () => setBusySlot(null)
  });

  const add = async (slot: number) => {
    try {
      const uri = await pickPhoto();
      if (!uri) return;
      setBusySlot(slot);
      run.mutate(async () => [...photos, await photosApi.upload(uri)]);
    } catch (err) {
      toast(err instanceof Error ? err.message : "Impossible d'ajouter la photo.", "danger");
    }
  };

  const actions = async (photo: PhotoModel, index: number) => {
    const options = [
      ...(index > 0 ? [{ label: "Définir comme principale", value: "main" as const }] : []),
      { label: "Remplacer", value: "replace" as const },
      { label: "Supprimer", value: "delete" as const, destructive: true }
    ];
    const action = await choose(index === 0 ? "Photo principale" : `Photo ${index + 1}`, options);
    if (action === "main") {
      setBusySlot(index);
      const order = [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)];
      run.mutate(() => photosApi.reorder(order));
    } else if (action === "replace") {
      try {
        const uri = await pickPhoto();
        if (!uri) return;
        setBusySlot(index);
        run.mutate(async () => {
          const replaced = await photosApi.replace(photo.id, uri);
          return photos.map((p) => (p.id === photo.id ? replaced : p));
        });
      } catch (err) {
        toast(err instanceof Error ? err.message : "Impossible de remplacer la photo.", "danger");
      }
    } else if (action === "delete") {
      const ok = await confirm({
        title: "Supprimer cette photo ?",
        message: photos.length === 1 ? "Sans photo, votre profil ne sera plus proposé aux autres membres." : undefined,
        confirmLabel: "Supprimer",
        destructive: true
      });
      if (!ok) return;
      setBusySlot(index);
      run.mutate(async () => {
        await photosApi.remove(photo.id);
        return photos.filter((p) => p.id !== photo.id).map((p, i) => ({ ...p, position: i }));
      });
    }
  };

  return (
    <View style={styles.grid}>
      {Array.from({ length: MAX_PHOTOS }).map((_, slot) => {
        const photo = photos[slot];
        const busy = busySlot === slot;
        return (
          <Pressable
            accessibilityLabel={photo ? `Photo ${slot + 1}${slot === 0 ? ", principale" : ""}. Modifier` : "Ajouter une photo"}
            accessibilityRole="button"
            disabled={run.isPending || (!photo && slot !== photos.length)}
            key={photo?.id ?? `empty-${slot}`}
            onPress={() => (photo ? actions(photo, slot) : add(slot))}
            style={[
              styles.slot,
              { borderRadius: radii.md, borderColor: colors.border, backgroundColor: colors.surfaceMuted },
              !photo && slot !== photos.length ? { opacity: 0.5 } : null
            ]}
            testID={photo ? `photo-slot-${slot}` : slot === photos.length ? "photo-add" : undefined}
          >
            {photo ? <Photo photo={photo} style={StyleSheet.absoluteFill} variant="thumb" /> : null}
            {busy ? (
              <View style={[StyleSheet.absoluteFill, styles.center, { backgroundColor: colors.overlay }]}>
                <ActivityIndicator color="#fff" />
              </View>
            ) : !photo ? (
              <View style={styles.center}>
                <Ionicons color={colors.primary} name="add-circle" size={30} />
              </View>
            ) : null}
            {photo && slot === 0 ? (
              <View style={[styles.mainBadge, { backgroundColor: colors.primary }]}>
                <Text style={{ color: colors.onPrimary, fontSize: 11 }} variant="label">
                  Principale
                </Text>
              </View>
            ) : null}
          </Pressable>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  grid: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: 10
  },
  slot: {
    width: "31%",
    aspectRatio: 3 / 4,
    borderWidth: 1,
    overflow: "hidden",
    alignItems: "center",
    justifyContent: "center"
  },
  center: {
    alignItems: "center",
    justifyContent: "center",
    flex: 1
  },
  mainBadge: {
    position: "absolute",
    left: 6,
    bottom: 6,
    paddingHorizontal: 8,
    paddingVertical: 2,
    borderRadius: 999
  }
});
