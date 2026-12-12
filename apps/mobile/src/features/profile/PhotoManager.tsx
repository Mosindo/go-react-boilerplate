import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { LocalImage } from "../../api/photos";
import type { Photo } from "../../api/types";
import { usePhotoMutations } from "../../hooks/useProfile";
import { useTheme } from "../../theme";
import { Button, InlineError, PhotoImage, Sheet, Text } from "../../shared/ui";
import { MAX_PHOTOS } from "../../utils/validation";
import { pickImage } from "./pickImage";

type PhotoManagerProps = {
  photos: Photo[];
  addButtonTestID?: string;
};

/** Grid editor: add, replace, delete and reorder photos. The first photo is the main one. */
export function PhotoManager({ photos, addButtonTestID }: PhotoManagerProps) {
  const { colors, radii, spacing } = useTheme();
  const { upload, replace, remove, reorder } = usePhotoMutations();
  const [selected, setSelected] = useState<Photo | null>(null);
  const [pickError, setPickError] = useState<string | null>(null);
  const busy = upload.isPending || replace.isPending || remove.isPending || reorder.isPending;
  const mutationError = upload.error ?? replace.error ?? remove.error ?? reorder.error;

  async function choose(onImage: (image: LocalImage) => void) {
    setPickError(null);
    try {
      const image = await pickImage();
      if (image) {
        onImage(image);
      }
    } catch (error) {
      setPickError(errorMessage(error));
    }
  }

  function move(photo: Photo, direction: -1 | 1) {
    const ids = photos.map((item) => item.id);
    const index = ids.indexOf(photo.id);
    const target = index + direction;
    if (index < 0 || target < 0 || target >= ids.length) {
      return;
    }
    [ids[index], ids[target]] = [ids[target], ids[index]];
    reorder.mutate(ids);
    setSelected(null);
  }

  const slots = Array.from({ length: MAX_PHOTOS }, (_, index) => photos[index] ?? null);
  const selectedIndex = selected ? photos.findIndex((photo) => photo.id === selected.id) : -1;

  return (
    <View>
      <View style={styles.grid}>
        {slots.map((photo, index) =>
          photo ? (
            <Pressable
              key={photo.id}
              accessibilityRole="button"
              accessibilityLabel={index === 0 ? "Main photo, edit" : `Photo ${index + 1}, edit`}
              onPress={() => setSelected(photo)}
              style={[styles.slot, { borderRadius: radii.md }]}
              testID={`photo-slot-${index}`}
            >
              <PhotoImage photo={photo} style={[styles.image, { borderRadius: radii.md }]} />
              {index === 0 ? (
                <View style={[styles.mainTag, { backgroundColor: colors.accent, borderRadius: radii.pill }]}>
                  <Text variant="caption" tone="onAccent">
                    Main
                  </Text>
                </View>
              ) : null}
            </Pressable>
          ) : (
            <Pressable
              key={`empty-${index}`}
              accessibilityRole="button"
              accessibilityLabel="Add a photo"
              disabled={busy || index !== photos.length}
              onPress={() => choose((image) => upload.mutate(image))}
              style={[
                styles.slot,
                styles.empty,
                { borderRadius: radii.md, borderColor: colors.border, backgroundColor: colors.surfaceMuted },
                index !== photos.length ? styles.dim : null
              ]}
              testID={index === photos.length ? addButtonTestID : undefined}
            >
              <Text variant="title" tone="accent">
                +
              </Text>
            </Pressable>
          )
        )}
      </View>
      {busy ? (
        <Text variant="caption" tone="muted" style={{ marginTop: spacing.xs }}>
          Saving your photos…
        </Text>
      ) : null}
      <InlineError message={pickError ?? (mutationError ? errorMessage(mutationError) : null)} />

      <Sheet visible={selected !== null} title="Photo" onClose={() => setSelected(null)}>
        <View style={{ gap: spacing.sm }}>
          {selectedIndex > 0 ? (
            <Button label="Make main photo" variant="secondary" onPress={() => selected && reorder.mutate([selected.id, ...photos.filter((p) => p.id !== selected.id).map((p) => p.id)])} />
          ) : null}
          <View style={styles.row}>
            <Button
              label="◀ Move earlier"
              variant="secondary"
              compact
              disabled={selectedIndex <= 0}
              onPress={() => selected && move(selected, -1)}
              style={styles.flex}
            />
            <Button
              label="Move later ▶"
              variant="secondary"
              compact
              disabled={selectedIndex < 0 || selectedIndex >= photos.length - 1}
              onPress={() => selected && move(selected, 1)}
              style={styles.flex}
            />
          </View>
          <Button
            label="Replace photo"
            variant="secondary"
            onPress={() => {
              const target = selected;
              setSelected(null);
              if (target) {
                void choose((image) => replace.mutate({ photoId: target.id, image }));
              }
            }}
          />
          <Button
            label="Delete photo"
            variant="danger"
            disabled={photos.length <= 1}
            onPress={() => {
              if (selected) {
                remove.mutate(selected.id);
              }
              setSelected(null);
            }}
          />
          {photos.length <= 1 ? (
            <Text variant="caption" tone="muted" align="center">
              Keep at least one photo so people can see you. Replace it instead.
            </Text>
          ) : null}
        </View>
      </Sheet>
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 10 },
  slot: { width: "31%", aspectRatio: 4 / 5, overflow: "hidden" },
  image: { width: "100%", height: "100%" },
  empty: { alignItems: "center", justifyContent: "center", borderWidth: 1.5, borderStyle: "dashed" },
  dim: { opacity: 0.5 },
  mainTag: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 8, paddingVertical: 2 },
  row: { flexDirection: "row", gap: 8 },
  flex: { flex: 1 }
});
