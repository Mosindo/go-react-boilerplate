import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { photosApi } from "../../api/endpoints";
import type { Photo as PhotoType } from "../../api/types";
import { keys, usePhotos } from "../../hooks/queries";
import { radii, spacing, useTheme } from "../../theme";
import { confirm, IconButton, Photo, Text, showToast } from "../../ui";
import { pickPhoto } from "./imagePicker";

export const MAX_PHOTOS = 6;

type Props = {
  onChanged?: (photos: PhotoType[]) => void;
  /** During onboarding the profile is refreshed only when the member finishes. */
  syncProfile?: boolean;
};

/** Photo manager: add, replace, delete and reorder (first = main photo). */
export function PhotoGrid({ onChanged, syncProfile = true }: Props) {
  const { colors } = useTheme();
  const { width } = useWindowDimensions();
  const client = useQueryClient();
  const { data: photos = [], isLoading } = usePhotos();
  const [busy, setBusy] = useState<string | null>(null);
  const [selected, setSelected] = useState<string | null>(null);

  const tile = Math.floor((Math.min(width, 560) - spacing.lg * 2 - spacing.xs * 2) / 3);

  const update = (next: PhotoType[]) => {
    client.setQueryData(keys.photos, next);
    if (syncProfile) {
      void client.invalidateQueries({ queryKey: keys.myProfile });
    }
    onChanged?.(next);
  };

  const run = async (id: string, task: () => Promise<void>) => {
    setBusy(id);
    try {
      await task();
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(null);
    }
  };

  const add = () =>
    run("new", async () => {
      const file = await pickPhoto();
      if (!file) {
        return;
      }
      const photo = await photosApi.upload(file);
      update([...photos, photo]);
    });

  const replace = (photo: PhotoType) =>
    run(photo.id, async () => {
      const file = await pickPhoto();
      if (!file) {
        return;
      }
      const updated = await photosApi.replace(photo.id, file);
      update(photos.map((p) => (p.id === photo.id ? updated : p)));
      setSelected(null);
    });

  const remove = async (photo: PhotoType) => {
    if (photos.length === 1) {
      showToast("Gardez au moins une photo sur votre profil.", "error");
      return;
    }
    const ok = await confirm({
      title: "Supprimer la photo ?",
      message: "Elle sera définitivement supprimée.",
      confirmLabel: "Supprimer",
      destructive: true
    });
    if (!ok) {
      return;
    }
    await run(photo.id, async () => {
      await photosApi.remove(photo.id);
      update((await photosApi.list()).photos);
      setSelected(null);
    });
  };

  const makeMain = (photo: PhotoType) =>
    run(photo.id, async () => {
      const order = [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)];
      update((await photosApi.reorder(order)).photos);
      setSelected(null);
    });

  const move = (photo: PhotoType, delta: -1 | 1) =>
    run(photo.id, async () => {
      const ids = photos.map((p) => p.id);
      const from = ids.indexOf(photo.id);
      const to = from + delta;
      if (to < 0 || to >= ids.length) {
        return;
      }
      [ids[from], ids[to]] = [ids[to], ids[from]];
      update((await photosApi.reorder(ids)).photos);
    });

  if (isLoading) {
    return <ActivityIndicator color={colors.primary} />;
  }

  const slots = Array.from({ length: MAX_PHOTOS }, (_, i) => photos[i] ?? null);
  const active = photos.find((p) => p.id === selected) ?? null;

  return (
    <View style={styles.wrap}>
      <View style={styles.grid}>
        {slots.map((photo, index) => {
          const size = { width: tile, height: Math.round(tile * 1.25) };
          if (!photo) {
            const isNext = index === photos.length;
            return (
              <Pressable
                key={`empty-${index}`}
                testID={isNext ? "photo-add" : undefined}
                accessibilityRole="button"
                accessibilityLabel="Ajouter une photo"
                disabled={!isNext || busy !== null}
                onPress={add}
                style={[
                  styles.slot,
                  size,
                  { borderColor: colors.border, backgroundColor: colors.surfaceAlt, opacity: isNext ? 1 : 0.5 }
                ]}
              >
                {busy === "new" && isNext ? (
                  <ActivityIndicator color={colors.primary} />
                ) : (
                  <Ionicons name="add" size={28} color={isNext ? colors.primary : colors.textSubtle} />
                )}
              </Pressable>
            );
          }
          return (
            <Pressable
              key={photo.id}
              accessibilityRole="button"
              accessibilityLabel={index === 0 ? "Photo principale, options" : `Photo ${index + 1}, options`}
              onPress={() => setSelected(selected === photo.id ? null : photo.id)}
              style={[styles.photoSlot, size, selected === photo.id ? { borderColor: colors.primary, borderWidth: 2 } : null]}
            >
              <Photo url={photo.url} style={StyleSheet.absoluteFill} />
              {index === 0 ? (
                <View style={[styles.badge, { backgroundColor: colors.primary }]}>
                  <Text variant="caption" tone="onPrimary" weight="700">
                    Principale
                  </Text>
                </View>
              ) : null}
              {busy === photo.id ? (
                <View style={[StyleSheet.absoluteFill, styles.busy]}>
                  <ActivityIndicator color="#fff" />
                </View>
              ) : null}
            </Pressable>
          );
        })}
      </View>
      {active ? (
        <View style={[styles.actions, { backgroundColor: colors.surfaceAlt, borderColor: colors.border }]}>
          <IconButton
            icon="arrow-back"
            label="Déplacer vers la gauche"
            onPress={() => move(active, -1)}
            disabled={photos[0]?.id === active.id}
          />
          <IconButton
            icon="arrow-forward"
            label="Déplacer vers la droite"
            onPress={() => move(active, 1)}
            disabled={photos[photos.length - 1]?.id === active.id}
          />
          <IconButton
            icon="star"
            label="Définir comme photo principale"
            onPress={() => makeMain(active)}
            disabled={photos[0]?.id === active.id}
          />
          <IconButton icon="swap-horizontal" label="Remplacer la photo" onPress={() => replace(active)} />
          <IconButton icon="trash" label="Supprimer la photo" color={colors.danger} onPress={() => remove(active)} />
        </View>
      ) : (
        <Text variant="caption" tone="subtle">
          Touchez une photo pour la déplacer, la remplacer ou la supprimer. JPEG, PNG ou WebP, 10 Mo maximum.
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.sm },
  grid: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  slot: { borderRadius: radii.md, borderWidth: 1.5, borderStyle: "dashed", alignItems: "center", justifyContent: "center" },
  photoSlot: { borderRadius: radii.md, overflow: "hidden" },
  badge: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 8, paddingVertical: 2, borderRadius: radii.pill },
  busy: { backgroundColor: "rgba(0,0,0,0.45)", alignItems: "center", justifyContent: "center" },
  actions: { flexDirection: "row", justifyContent: "space-around", padding: spacing.xs, borderRadius: radii.lg, borderWidth: 1 }
});
