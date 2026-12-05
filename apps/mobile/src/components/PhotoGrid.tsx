import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { resolveMediaUrl } from "../api/config";
import type { Photo } from "../api/types";
import { usePhotoMutations } from "../hooks/queries";
import { colors, radii, spacing } from "../theme/tokens";
import { IconButton, Text, confirmAction, showToast } from "../ui";
import { pickPhoto } from "../utils/media";

const SLOTS = 6;

/**
 * Six photo slots: add, replace, delete, and move left (the first photo is
 * the main one). Arrow buttons instead of drag & drop keep it accessible.
 */
export function PhotoGrid({ photos }: { photos: Photo[] }) {
  const { upload, replace, remove, reorder } = usePhotoMutations();
  const [busySlot, setBusySlot] = useState<number | null>(null);

  const run = async (slot: number, action: () => Promise<unknown>) => {
    setBusySlot(slot);
    try {
      await action();
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setBusySlot(null);
    }
  };

  const add = (slot: number) =>
    run(slot, async () => {
      const image = await pickPhoto();
      if (image) {
        await upload.mutateAsync(image);
      }
    });

  const replaceAt = (slot: number, photo: Photo) =>
    run(slot, async () => {
      const image = await pickPhoto();
      if (image) {
        await replace.mutateAsync({ photoId: photo.id, image });
      }
    });

  const removeAt = async (slot: number, photo: Photo) => {
    const ok = await confirmAction({ title: "Supprimer cette photo ?", confirmLabel: "Supprimer", destructive: true });
    if (ok) {
      await run(slot, () => remove.mutateAsync(photo.id));
    }
  };

  const moveLeft = (slot: number) =>
    run(slot, () => {
      const ids = photos.map((p) => p.id);
      [ids[slot - 1], ids[slot]] = [ids[slot], ids[slot - 1]];
      return reorder.mutateAsync(ids);
    });

  return (
    <View style={styles.grid}>
      {Array.from({ length: SLOTS }).map((_, slot) => {
        const photo = photos[slot];
        const busy = busySlot === slot;
        if (!photo) {
          const next = slot === photos.length;
          return (
            <Pressable
              key={`empty-${slot}`}
              accessibilityRole="button"
              accessibilityLabel="Ajouter une photo"
              disabled={!next || busySlot !== null}
              onPress={() => add(slot)}
              style={[styles.slot, styles.empty, !next ? styles.inactive : null]}
              testID={next ? "photo-add" : undefined}
            >
              {busy ? (
                <ActivityIndicator color={colors.accent} />
              ) : (
                <Ionicons name="add" size={28} color={next ? colors.accent : colors.textSubtle} />
              )}
            </Pressable>
          );
        }
        return (
          <View key={photo.id} style={styles.slot} testID={`photo-slot-${slot}`}>
            <Image
              source={{ uri: resolveMediaUrl(photo.url) }}
              style={StyleSheet.absoluteFill}
              contentFit="cover"
              transition={150}
            />
            {slot === 0 ? (
              <View style={styles.mainBadge}>
                <Text variant="micro" tone="inverse">
                  PRINCIPALE
                </Text>
              </View>
            ) : null}
            {busy ? (
              <View style={styles.busy}>
                <ActivityIndicator color={colors.white} />
              </View>
            ) : (
              <View style={styles.actions}>
                {slot > 0 ? (
                  <IconButton
                    icon="arrow-back"
                    label="Avancer la photo"
                    onPress={() => moveLeft(slot)}
                    diameter={30}
                    size={16}
                    background={colors.scrim}
                  />
                ) : null}
                <IconButton
                  icon="swap-horizontal"
                  label="Remplacer la photo"
                  onPress={() => replaceAt(slot, photo)}
                  diameter={30}
                  size={16}
                  background={colors.scrim}
                />
                <IconButton
                  icon="trash-outline"
                  label="Supprimer la photo"
                  onPress={() => removeAt(slot, photo)}
                  diameter={30}
                  size={16}
                  background={colors.scrim}
                />
              </View>
            )}
          </View>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  slot: {
    width: "31.5%",
    aspectRatio: 3 / 4,
    borderRadius: radii.md,
    overflow: "hidden",
    backgroundColor: colors.surfaceRaised
  },
  empty: {
    borderWidth: 1.5,
    borderStyle: "dashed",
    borderColor: colors.borderStrong,
    alignItems: "center",
    justifyContent: "center"
  },
  inactive: { opacity: 0.45 },
  mainBadge: {
    position: "absolute",
    top: spacing.xs,
    left: spacing.xs,
    backgroundColor: colors.gold,
    borderRadius: radii.pill,
    paddingHorizontal: 6,
    paddingVertical: 2
  },
  actions: { position: "absolute", bottom: 4, right: 4, flexDirection: "row", gap: 4 },
  busy: {
    ...StyleSheet.absoluteFillObject,
    backgroundColor: colors.scrim,
    alignItems: "center",
    justifyContent: "center"
  }
});
