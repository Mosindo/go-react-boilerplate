import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { errorMessage } from "../api/client";
import { photosApi } from "../api/endpoints";
import type { OwnProfile, Photo } from "../api/types";
import { keys } from "../hooks/queryClient";
import { useTheme } from "../theme";
import { RemoteImage, Text, openDialog, showToast } from "../ui";
import { pickPhoto } from "../utils/images";

const MAX_PHOTOS = 6;

/**
 * Editable 3×2 photo grid. The first photo is the main one. Each photo can
 * be promoted, replaced or deleted; empty slots open the picker.
 */
export function PhotoGrid({ photos }: { photos: Photo[] }) {
  const { colors, radii } = useTheme();
  const client = useQueryClient();
  const [busySlot, setBusySlot] = useState<number | null>(null);

  const apply = (next: Photo[]) => {
    client.setQueryData<OwnProfile>(keys.profile, (old) => (old ? { ...old, photos: next, complete: next.length > 0 } : old));
    void client.invalidateQueries({ queryKey: keys.me });
  };

  const run = async (slot: number, action: () => Promise<Photo[] | null>) => {
    setBusySlot(slot);
    try {
      const next = await action();
      if (next) {
        apply(next);
      }
    } catch (e) {
      showToast(errorMessage(e, "Envoi impossible, réessayez."), "error");
    } finally {
      setBusySlot(null);
    }
  };

  const pickForm = async (): Promise<FormData | null> => {
    const result = await pickPhoto();
    if (result.kind === "denied") {
      showToast("Autorisez l'accès à vos photos dans les réglages.", "error");
      return null;
    }
    return result.kind === "ok" ? result.form : null;
  };

  const add = (slot: number) =>
    run(slot, async () => {
      const form = await pickForm();
      return form ? photosApi.upload(form) : null;
    });

  const manage = async (photo: Photo, slot: number) => {
    const actions = [
      ...(photo.position > 0 ? [{ label: "Définir comme photo principale", value: "main" }] : []),
      { label: "Remplacer", value: "replace" },
      { label: "Supprimer", value: "delete", variant: "danger" as const },
      { label: "Annuler", value: "cancel", variant: "ghost" as const }
    ];
    const choice = await openDialog("Cette photo", undefined, actions);
    if (choice === "main") {
      await run(slot, () => photosApi.reorder([photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)]));
    } else if (choice === "replace") {
      await run(slot, async () => {
        const form = await pickForm();
        return form ? photosApi.replace(photo.id, form) : null;
      });
    } else if (choice === "delete") {
      if (photos.length === 1) {
        const ok = await openDialog("Dernière photo", "Sans photo, votre profil n'apparaîtra plus dans la découverte. Continuer ?", [
          { label: "Annuler", value: "cancel", variant: "ghost" },
          { label: "Supprimer", value: "ok", variant: "danger" }
        ]);
        if (ok !== "ok") return;
      }
      await run(slot, () => photosApi.remove(photo.id));
    }
  };

  return (
    <View style={styles.grid} testID="photo-grid">
      {Array.from({ length: MAX_PHOTOS }).map((_, slot) => {
        const photo = photos[slot];
        const busy = busySlot === slot;
        return (
          <View key={photo?.id ?? `empty-${slot}`} style={styles.cell}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={photo ? `Gérer la photo ${slot + 1}` : "Ajouter une photo"}
              onPress={() => (photo ? manage(photo, slot) : add(slot))}
              disabled={busySlot !== null || (!photo && slot > photos.length)}
              testID={photo ? `photo-slot-${slot}` : `photo-add-${slot}`}
              style={({ pressed }) => [
                styles.slot,
                {
                  borderRadius: radii.md,
                  backgroundColor: colors.surfaceAlt,
                  borderColor: photo ? "transparent" : colors.borderStrong,
                  opacity: !photo && slot > photos.length ? 0.45 : pressed ? 0.85 : 1
                }
              ]}
            >
              {photo ? <RemoteImage uri={photo.url} cacheKey={photo.id} style={StyleSheet.absoluteFill} /> : null}
              {busy ? (
                <View style={[styles.busy, { backgroundColor: colors.overlay }]}>
                  <ActivityIndicator color={colors.onPhoto} />
                </View>
              ) : !photo ? (
                <View style={[styles.plus, { backgroundColor: colors.primary }]}>
                  <Ionicons name="add" size={22} color={colors.onPrimary} />
                </View>
              ) : null}
              {photo && slot === 0 ? (
                <View style={[styles.mainBadge, { backgroundColor: colors.primary }]}>
                  <Text variant="caption" weight="bold" tone="onPrimary">
                    Principale
                  </Text>
                </View>
              ) : null}
            </Pressable>
          </View>
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", marginHorizontal: -5 },
  cell: { width: "33.333%", padding: 5 },
  slot: { aspectRatio: 4 / 5, overflow: "hidden", borderWidth: 1.5, borderStyle: "dashed", alignItems: "center", justifyContent: "center" },
  plus: { width: 34, height: 34, borderRadius: 17, alignItems: "center", justifyContent: "center" },
  busy: { ...StyleSheet.absoluteFillObject, alignItems: "center", justifyContent: "center" },
  mainBadge: { position: "absolute", left: 6, bottom: 6, borderRadius: 8, paddingHorizontal: 6, paddingVertical: 2 }
});
