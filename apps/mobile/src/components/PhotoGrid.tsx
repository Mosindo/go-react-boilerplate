import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { photosApi, type UploadableImage } from "../api/endpoints";
import type { Photo } from "../api/types";
import { errorMessage } from "../lib/errors";
import { pickPhoto } from "../lib/image";
import { showToast } from "../state/toast";
import { useTheme } from "../theme/ThemeProvider";
import { Sheet, Text } from "../ui";

const SLOTS = 6;

/**
 * Six-slot photo editor: add, replace, delete and reorder. The first photo is
 * the main one shown in discovery.
 */
export function PhotoGrid({ photos, onChange }: { photos: Photo[]; onChange: (photos: Photo[]) => void }) {
  const { colors, radii } = useTheme();
  const [busySlot, setBusySlot] = useState<number | null>(null);
  const [menuFor, setMenuFor] = useState<Photo | null>(null);

  const run = async (slot: number, action: () => Promise<Photo[]>) => {
    setBusySlot(slot);
    try {
      onChange(await action());
    } catch (error) {
      showToast(errorMessage(error), { tone: "error" });
    } finally {
      setBusySlot(null);
    }
  };

  const withPicked = async (slot: number, upload: (img: UploadableImage) => Promise<Photo[]>) => {
    const picked = await pickPhoto();
    if ("denied" in picked) {
      showToast("Autorisez l'accès à vos photos dans les réglages.", { tone: "error" });
      return;
    }
    if ("cancelled" in picked) return;
    await run(slot, () => upload(picked.image));
  };

  const move = (photo: Photo, to: number) => {
    const ids = photos.map((p) => p.id).filter((id) => id !== photo.id);
    ids.splice(to, 0, photo.id);
    void run(photo.position, () => photosApi.reorder(ids));
  };

  const menuOptions = menuFor
    ? [
        ...(menuFor.position > 0
          ? [
              { label: "Définir comme photo principale", icon: "star-outline" as const, onPress: () => move(menuFor, 0) },
              { label: "Déplacer vers la gauche", icon: "arrow-back-outline" as const, onPress: () => move(menuFor, menuFor.position - 1) }
            ]
          : []),
        ...(menuFor.position < photos.length - 1
          ? [
              {
                label: "Déplacer vers la droite",
                icon: "arrow-forward-outline" as const,
                onPress: () => move(menuFor, menuFor.position + 1)
              }
            ]
          : []),
        {
          label: "Remplacer",
          icon: "swap-horizontal-outline" as const,
          onPress: () => void withPicked(menuFor.position, (img) => photosApi.replace(menuFor.id, img))
        },
        {
          label: "Supprimer",
          icon: "trash-outline" as const,
          danger: true,
          onPress: () => void run(menuFor.position, () => photosApi.remove(menuFor.id))
        }
      ]
    : [];

  return (
    <View style={styles.grid}>
      {Array.from({ length: SLOTS }, (_, slot) => {
        const photo = photos[slot];
        const busy = busySlot === slot;
        return (
          <Pressable
            key={photo?.id ?? `empty-${slot}`}
            testID={photo ? `photo-slot-${slot}` : `photo-add-${slot}`}
            accessibilityRole="button"
            accessibilityLabel={photo ? `Photo ${slot + 1}${slot === 0 ? ", principale" : ""}. Modifier` : "Ajouter une photo"}
            disabled={busySlot !== null || (!photo && slot !== photos.length)}
            onPress={() => (photo ? setMenuFor(photo) : void withPicked(slot, photosApi.upload))}
            style={[
              styles.slot,
              {
                borderRadius: radii.md,
                backgroundColor: colors.surfaceAlt,
                borderColor: photo ? "transparent" : colors.border,
                opacity: !photo && slot > photos.length ? 0.5 : 1
              }
            ]}
          >
            {photo ? <Image source={{ uri: photo.url }} style={StyleSheet.absoluteFill} contentFit="cover" transition={120} /> : null}
            {!photo && !busy ? <Ionicons name="add-circle" size={30} color={colors.primary} /> : null}
            {photo && slot === 0 ? (
              <View style={[styles.badge, { backgroundColor: colors.primary }]}>
                <Text variant="caption" weight="600" style={{ color: colors.onPrimary }}>
                  Principale
                </Text>
              </View>
            ) : null}
            {busy ? (
              <View style={[StyleSheet.absoluteFill, styles.busy, { backgroundColor: colors.overlay }]}>
                <ActivityIndicator color="#fff" />
              </View>
            ) : null}
          </Pressable>
        );
      })}
      <Sheet visible={!!menuFor} title="Photo" options={menuOptions} onClose={() => setMenuFor(null)} />
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 10 },
  slot: {
    width: "31%",
    aspectRatio: 4 / 5,
    borderWidth: 1.5,
    borderStyle: "dashed",
    overflow: "hidden",
    alignItems: "center",
    justifyContent: "center"
  },
  badge: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 8, paddingVertical: 2, borderRadius: 999 },
  busy: { alignItems: "center", justifyContent: "center" }
});
