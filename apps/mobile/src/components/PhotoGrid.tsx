import React, { useState } from "react";
import { ActivityIndicator, Alert, Platform, Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { useMutation } from "@tanstack/react-query";
import { mediaUrl } from "../api/client";
import { deletePhoto, reorderPhotos, replacePhoto, uploadPhoto } from "../api/profile";
import type { Photo } from "../api/types";
import { queryClient, queryKeys } from "../hooks/queryClient";
import { showToast } from "../shared/feedback";
import { Text, colors, radii, spacing } from "../shared/ui";
import { pickAndCompressPhoto } from "../utils/image";

const MAX_PHOTOS = 6;

function confirm(title: string, message: string, onConfirm: () => void, confirmLabel = "Supprimer") {
  if (Platform.OS === "web") {
    if (globalThis.confirm?.(`${title}\n\n${message}`)) onConfirm();
    return;
  }
  Alert.alert(title, message, [
    { text: "Annuler", style: "cancel" },
    { text: confirmLabel, style: "destructive", onPress: onConfirm }
  ]);
}

export function PhotoGrid({ photos }: { photos: Photo[] }) {
  const [busySlot, setBusySlot] = useState<string | null>(null);
  const refresh = () => queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
  const onError = (err: Error) => showToast(err.message, "danger");

  const upload = useMutation({ mutationFn: uploadPhoto, onSuccess: refresh, onError, onSettled: () => setBusySlot(null) });
  const replace = useMutation({
    mutationFn: ({ id, uri }: { id: string; uri: string }) => replacePhoto(id, uri),
    onSuccess: refresh,
    onError,
    onSettled: () => setBusySlot(null)
  });
  const remove = useMutation({ mutationFn: deletePhoto, onSuccess: refresh, onError, onSettled: () => setBusySlot(null) });
  const reorder = useMutation({ mutationFn: reorderPhotos, onSuccess: refresh, onError, onSettled: () => setBusySlot(null) });

  async function pick(onPicked: (uri: string) => void, slot: string) {
    try {
      const uri = await pickAndCompressPhoto();
      if (uri) {
        setBusySlot(slot);
        onPicked(uri);
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Impossible d'ouvrir vos photos.", "danger");
    }
  }

  function openActions(photo: Photo) {
    const makePrimary = () => {
      setBusySlot(photo.id);
      reorder.mutate([photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)]);
    };
    const doReplace = () => void pick((uri) => replace.mutate({ id: photo.id, uri }), photo.id);
    const doDelete = () =>
      confirm("Supprimer cette photo ?", photos.length === 1 ? "Sans photo, votre profil ne sera plus visible." : "", () => {
        setBusySlot(photo.id);
        remove.mutate(photo.id);
      });
    if (Platform.OS === "web") {
      // Simple inline choice on web where action sheets are unavailable.
      if (photo.position !== 0 && globalThis.confirm?.("Définir comme photo principale ?")) {
        makePrimary();
      } else if (globalThis.confirm?.("Supprimer cette photo ?")) {
        setBusySlot(photo.id);
        remove.mutate(photo.id);
      }
      return;
    }
    Alert.alert("Photo", undefined, [
      ...(photo.position !== 0 ? [{ text: "Définir comme principale", onPress: makePrimary }] : []),
      { text: "Remplacer", onPress: doReplace },
      { text: "Supprimer", style: "destructive" as const, onPress: doDelete },
      { text: "Annuler", style: "cancel" as const }
    ]);
  }

  const slots = Array.from({ length: MAX_PHOTOS }, (_, i) => photos[i] ?? null);
  return (
    <View style={styles.grid}>
      {slots.map((photo, index) => {
        const slotId = photo?.id ?? `empty-${index}`;
        const busy = busySlot === slotId || (busySlot === "new" && !photo && index === photos.length);
        return (
          <Pressable
            accessibilityLabel={photo ? `Photo ${index + 1}${index === 0 ? ", principale" : ""}. Options` : "Ajouter une photo"}
            accessibilityRole="button"
            disabled={busy || (!photo && index !== photos.length)}
            key={slotId}
            onPress={() => (photo ? openActions(photo) : void pick((uri) => upload.mutate(uri), "new"))}
            style={[styles.slot, !photo ? styles.empty : null]}
            testID={photo ? `photo-slot-${index}` : index === photos.length ? "photo-add" : undefined}
          >
            {photo ? (
              <Image
                cachePolicy="memory-disk"
                contentFit="cover"
                source={{ uri: mediaUrl(photo.url) }}
                style={StyleSheet.absoluteFill}
                transition={150}
              />
            ) : index === photos.length ? (
              <Ionicons color={colors.primary} name="add" size={30} />
            ) : null}
            {index === 0 && photo ? (
              <View style={styles.badge}>
                <Text style={styles.badgeText} variant="caption">
                  Principale
                </Text>
              </View>
            ) : null}
            {busy ? (
              <View style={styles.busy}>
                <ActivityIndicator color={colors.text} />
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
    gap: spacing.sm
  },
  slot: {
    width: "31.5%",
    aspectRatio: 4 / 5,
    borderRadius: radii.md,
    overflow: "hidden",
    backgroundColor: colors.surfaceMuted,
    alignItems: "center",
    justifyContent: "center"
  },
  empty: {
    borderWidth: 1.5,
    borderStyle: "dashed",
    borderColor: colors.borderStrong
  },
  badge: {
    position: "absolute",
    left: spacing.xs,
    bottom: spacing.xs,
    backgroundColor: colors.primary,
    borderRadius: radii.pill,
    paddingHorizontal: spacing.sm,
    paddingVertical: 2
  },
  badgeText: {
    color: colors.onPrimary,
    fontWeight: "700"
  },
  busy: {
    ...StyleSheet.absoluteFillObject,
    backgroundColor: colors.scrim,
    alignItems: "center",
    justifyContent: "center"
  }
});
