import React, { useState } from "react";
import { ActivityIndicator, Image, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage, resolveMediaUrl } from "../api/client";
import { profileApi } from "../api/profile";
import type { Photo } from "../api/types";
import { useSetMyPhotos } from "../state/queries";
import { Text, colors, radii, showToast, spacing } from "../ui";
import { pickPhoto } from "../utils/media";
import { ActionSheet } from "./ActionSheet";

const SLOTS = 6;

type PhotoManagerProps = {
  photos: Photo[];
};

/** Six-slot grid: add, replace, delete and choose the main photo. */
export function PhotoManager({ photos }: PhotoManagerProps) {
  const setPhotos = useSetMyPhotos();
  const [busySlot, setBusySlot] = useState<number | null>(null);
  const [menuFor, setMenuFor] = useState<Photo | null>(null);

  const run = async (slot: number, task: () => Promise<{ photos: Photo[] }>, success?: string) => {
    setBusySlot(slot);
    try {
      const result = await task();
      setPhotos(result.photos);
      if (success) showToast(success, "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusySlot(null);
    }
  };

  const add = async (slot: number) => {
    const picked = await pickPhoto();
    if ("error" in picked) {
      showToast(picked.error, "error");
      return;
    }
    if ("cancelled" in picked) return;
    await run(slot, () => profileApi.uploadPhoto(picked.image));
  };

  const replace = async (photo: Photo) => {
    const picked = await pickPhoto();
    if ("error" in picked) {
      showToast(picked.error, "error");
      return;
    }
    if ("cancelled" in picked) return;
    await run(photo.position, () => profileApi.replacePhoto(photo.id, picked.image), "Photo remplacée");
  };

  const makePrimary = (photo: Photo) => {
    const order = [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)];
    void run(photo.position, () => profileApi.reorderPhotos(order), "Photo principale mise à jour");
  };

  const remove = (photo: Photo) => {
    void run(photo.position, () => profileApi.deletePhoto(photo.id), "Photo supprimée");
  };

  return (
    <View>
      <View style={styles.grid}>
        {Array.from({ length: SLOTS }).map((_, slot) => {
          const photo = photos[slot];
          const busy = busySlot === slot;
          return (
            <Pressable
              key={photo?.id ?? `empty-${slot}`}
              accessibilityRole="button"
              accessibilityLabel={photo ? `Photo ${slot + 1}, options` : "Ajouter une photo"}
              disabled={busySlot !== null || (!photo && slot > photos.length)}
              onPress={() => (photo ? setMenuFor(photo) : add(slot))}
              testID={photo ? `photo-slot-${slot}` : `photo-add-${slot}`}
              style={({ pressed }) => [styles.slot, !photo ? styles.empty : null, pressed ? styles.pressed : null]}
            >
              {photo ? <Image source={{ uri: resolveMediaUrl(photo.url) }} style={styles.image} /> : null}
              {!photo && !busy ? <Ionicons name="add" size={30} color={slot === photos.length ? colors.primary : colors.textSubtle} /> : null}
              {busy ? (
                <View style={styles.busy}>
                  <ActivityIndicator color={colors.primary} />
                </View>
              ) : null}
              {photo && slot === 0 ? (
                <View style={styles.badge}>
                  <Text variant="overline" tone="onPrimary">
                    Principale
                  </Text>
                </View>
              ) : null}
            </Pressable>
          );
        })}
      </View>
      <Text variant="caption" tone="subtle" style={styles.hint}>
        Jusqu’à 6 photos, JPEG ou PNG. Les métadonnées (dont la position GPS) sont supprimées automatiquement.
      </Text>
      <ActionSheet
        visible={menuFor !== null}
        title="Photo"
        onClose={() => setMenuFor(null)}
        actions={
          menuFor
            ? [
                ...(menuFor.position !== 0 ? [{ label: "Définir comme principale", onPress: () => makePrimary(menuFor) }] : []),
                { label: "Remplacer", onPress: () => void replace(menuFor) },
                ...(photos.length > 1 ? [{ label: "Supprimer", destructive: true, onPress: () => remove(menuFor), testID: "photo-delete" }] : [])
              ]
            : []
        }
      />
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm },
  slot: {
    width: "31%",
    aspectRatio: 4 / 5,
    borderRadius: radii.md,
    overflow: "hidden",
    backgroundColor: colors.surface,
    alignItems: "center",
    justifyContent: "center"
  },
  empty: { borderWidth: 1.5, borderStyle: "dashed", borderColor: colors.borderStrong },
  pressed: { opacity: 0.8 },
  image: { width: "100%", height: "100%" },
  busy: { ...StyleSheet.absoluteFillObject, backgroundColor: colors.scrim, alignItems: "center", justifyContent: "center" },
  badge: {
    position: "absolute",
    left: spacing.xs,
    bottom: spacing.xs,
    backgroundColor: colors.primary,
    borderRadius: radii.pill,
    paddingHorizontal: spacing.xs,
    paddingVertical: 2
  },
  hint: { marginTop: spacing.sm }
});
