import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { mediaUrl } from "../../api/config";
import { errorMessage } from "../../api/client";
import { photosApi, type UploadableImage } from "../../api/dating";
import type { MyProfile, Photo } from "../../api/types";
import { queryKeys } from "../../lib/queryClient";
import { Notice, Sheet, Text, colors, radii, spacing, type SheetAction } from "../../shared/ui";
import { pickPhoto } from "./pickPhoto";

const MAX_PHOTOS = 6;

type PhotoManagerProps = {
  photos: Photo[];
  /** Overrides the picker (used by tests or alternative sources). */
  pick?: () => Promise<UploadableImage | null>;
};

/** Grid to add, replace, delete and reorder up to 6 photos. The first photo is the main one. */
export function PhotoManager({ photos, pick = pickPhoto }: PhotoManagerProps) {
  const queryClient = useQueryClient();
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Photo | null>(null);

  const applyPhotos = (next: Photo[]) => {
    queryClient.setQueryData<MyProfile>(queryKeys.myProfile, (data) =>
      data ? { ...data, photos: next, onboarding: { ...data.onboarding, photos: next.length > 0, complete: data.onboarding.profile && data.onboarding.location && next.length > 0 } } : data
    );
    void queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
  };

  const run = async (key: string, task: () => Promise<Photo[] | null>) => {
    setBusy(key);
    setError(null);
    try {
      const next = await task();
      if (next) {
        applyPhotos(next);
      }
    } catch (err) {
      setError(errorMessage(err, "L'opération sur la photo a échoué."));
    } finally {
      setBusy(null);
    }
  };

  const add = () =>
    run("add", async () => {
      const image = await pick();
      return image ? (await photosApi.upload(image)).photos : null;
    });

  const replace = (photo: Photo) =>
    run(photo.id, async () => {
      const image = await pick();
      return image ? (await photosApi.replace(photo.id, image)).photos : null;
    });

  const remove = (photo: Photo) => run(photo.id, async () => (await photosApi.remove(photo.id)).photos);

  const makeMain = (photo: Photo) =>
    run(photo.id, async () => {
      const order = [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)];
      return (await photosApi.reorder(order)).photos;
    });

  const actions: SheetAction[] = selected
    ? [
        ...(selected.position > 0 ? [{ label: "Définir comme photo principale", onPress: () => void makeMain(selected) }] : []),
        { label: "Remplacer", onPress: () => void replace(selected) },
        { label: "Supprimer", destructive: true, onPress: () => void remove(selected), testID: "photo-delete" }
      ]
    : [];

  const slots = Array.from({ length: MAX_PHOTOS }, (_, index) => photos[index] ?? null);

  return (
    <View style={styles.wrap}>
      <View style={styles.grid}>
        {slots.map((photo, index) => {
          if (photo) {
            const uri = mediaUrl(photo.url);
            return (
              <Pressable
                accessibilityLabel={index === 0 ? "Photo principale, options" : `Photo ${index + 1}, options`}
                accessibilityRole="button"
                key={photo.id}
                onPress={() => setSelected(photo)}
                style={styles.slot}
                testID={`photo-slot-${index}`}
              >
                {uri ? <Image cachePolicy="memory-disk" contentFit="cover" source={{ uri }} style={StyleSheet.absoluteFill} transition={150} /> : null}
                {index === 0 ? (
                  <View style={styles.mainBadge}>
                    <Text tone="inverse" variant="caption" weight="bold">
                      Principale
                    </Text>
                  </View>
                ) : null}
                {busy === photo.id ? (
                  <View style={styles.busy}>
                    <ActivityIndicator color={colors.text} />
                  </View>
                ) : null}
              </Pressable>
            );
          }
          const isNext = index === photos.length;
          return (
            <Pressable
              accessibilityLabel="Ajouter une photo"
              accessibilityRole="button"
              disabled={!isNext || busy !== null}
              key={`empty-${index}`}
              onPress={add}
              style={[styles.slot, styles.empty, !isNext ? styles.emptyInactive : null]}
              testID={isNext ? "photo-add" : undefined}
            >
              {isNext && busy === "add" ? (
                <ActivityIndicator color={colors.primary} />
              ) : (
                <Ionicons color={isNext ? colors.primary : colors.textSubtle} name="add" size={28} />
              )}
            </Pressable>
          );
        })}
      </View>
      <Text tone="muted" variant="caption">
        Touchez une photo pour la remplacer, la supprimer ou en faire votre photo principale. JPEG, PNG ou WebP, 10 Mo max.
      </Text>
      {error ? <Notice title={error} tone="danger" /> : null}
      <Sheet actions={actions} onClose={() => setSelected(null)} title="Photo" visible={selected !== null} />
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    gap: spacing.md
  },
  grid: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: spacing.sm
  },
  slot: {
    width: "31.5%",
    aspectRatio: 3 / 4,
    borderRadius: radii.md,
    overflow: "hidden",
    backgroundColor: colors.surface
  },
  empty: {
    borderWidth: 1.5,
    borderStyle: "dashed",
    borderColor: colors.primaryBorder,
    alignItems: "center",
    justifyContent: "center"
  },
  emptyInactive: {
    borderColor: colors.border
  },
  mainBadge: {
    position: "absolute",
    left: spacing.xs,
    bottom: spacing.xs,
    backgroundColor: colors.primary,
    borderRadius: radii.pill,
    paddingHorizontal: spacing.sm,
    paddingVertical: 2
  },
  busy: {
    ...StyleSheet.absoluteFillObject,
    backgroundColor: colors.scrim,
    alignItems: "center",
    justifyContent: "center"
  }
});
