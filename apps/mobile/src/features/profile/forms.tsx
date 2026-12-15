import React, { useMemo, useState } from "react";
import { ActivityIndicator, Image, Pressable, StyleSheet, View } from "react-native";
import * as Location from "expo-location";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage, mediaUrl } from "../../api/client";
import { photosApi, profileApi, type ProfileInput } from "../../api/endpoints";
import { useInterests } from "../../api/queries";
import type { OwnProfile, Photo, Preferences } from "../../api/types";
import { Button, Chip, ChipGroup, Dialog, InlineError, Stepper, Text, TextField, useToast } from "../../components";
import { GENDER_LABELS, GENDER_PLURAL_LABELS, type Gender } from "../../domain/format";
import { MAX_BIO, MAX_INTERESTS, MAX_PHOTOS, clampAgeRange, firstNameProblem, parseBirthdate } from "../../domain/validation";
import { useTheme } from "../../theme/ThemeProvider";
import { pickAndCompressPhoto } from "./photoPicker";

const GENDERS: Gender[] = ["woman", "man", "nonbinary"];

type Saved = (profile: OwnProfile) => void;

function splitBirthdate(iso?: string): [string, string, string] {
  if (!iso) return ["", "", ""];
  const [y, m, d] = iso.split("-");
  return [d ?? "", m ?? "", y ?? ""];
}

/** First name, birthdate, gender, bio, job, city and interests. */
export function ProfileDetailsForm({
  profile,
  onSaved,
  submitLabel,
  section = "all"
}: {
  profile: OwnProfile | null;
  onSaved: Saved;
  submitLabel: string;
  section?: "basics" | "about" | "all";
}) {
  const { spacing } = useTheme();
  const interestsQuery = useInterests();
  const [initialDay, initialMonth, initialYear] = splitBirthdate(profile?.birthdate);
  const [firstName, setFirstName] = useState(profile?.firstName ?? "");
  const [day, setDay] = useState(initialDay);
  const [month, setMonth] = useState(initialMonth);
  const [year, setYear] = useState(initialYear);
  const [gender, setGender] = useState<Gender | null>(profile?.gender ?? null);
  const [bio, setBio] = useState(profile?.bio ?? "");
  const [jobTitle, setJobTitle] = useState(profile?.jobTitle ?? "");
  const [city, setCity] = useState(profile?.city ?? "");
  const [interestIds, setInterestIds] = useState<number[]>(profile?.interests.map((i) => i.id) ?? []);
  const [touched, setTouched] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const birthdateLocked = Boolean(profile);

  const showBasics = section !== "about";
  const showAbout = section !== "basics";
  const nameError = touched ? firstNameProblem(firstName) : null;
  const birth = parseBirthdate(day, month, year);
  const birthError = touched && !birth.ok ? birth.error : null;

  const toggleInterest = (id: number) => {
    setInterestIds((ids) => (ids.includes(id) ? ids.filter((x) => x !== id) : ids.length >= MAX_INTERESTS ? ids : [...ids, id]));
  };

  const submit = async () => {
    setTouched(true);
    if (firstNameProblem(firstName) || !birth.ok || !gender) {
      if (!gender) setError("Choisissez comment vous vous définissez.");
      return;
    }
    setSaving(true);
    setError(null);
    const input: ProfileInput = {
      firstName: firstName.trim(),
      birthdate: birth.iso,
      gender,
      bio: bio.trim(),
      jobTitle: jobTitle.trim(),
      city: city.trim(),
      interestIds
    };
    try {
      onSaved(await profileApi.save(input));
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <View>
      <InlineError message={error} />
      {showBasics ? (
        <>
          <TextField
            label="Prénom"
            value={firstName}
            onChangeText={setFirstName}
            autoComplete="given-name"
            textContentType="givenName"
            error={nameError}
            hint="C'est le seul nom affiché sur votre profil."
            testID="profile-first-name"
          />
          <Text variant="label" color="textMuted" style={{ marginBottom: 6 }}>
            Date de naissance
          </Text>
          <View style={styles.dateRow}>
            <TextField
              label="Jour"
              value={day}
              onChangeText={(v) => setDay(v.replace(/\D/g, "").slice(0, 2))}
              keyboardType="number-pad"
              placeholder="JJ"
              editable={!birthdateLocked}
              style={styles.dateInput}
              containerStyle={styles.flex}
              testID="profile-birth-day"
            />
            <View style={{ width: spacing.sm }} />
            <TextField
              label="Mois"
              value={month}
              onChangeText={(v) => setMonth(v.replace(/\D/g, "").slice(0, 2))}
              keyboardType="number-pad"
              placeholder="MM"
              editable={!birthdateLocked}
              style={styles.dateInput}
              containerStyle={styles.flex}
              testID="profile-birth-month"
            />
            <View style={{ width: spacing.sm }} />
            <TextField
              label="Année"
              value={year}
              onChangeText={(v) => setYear(v.replace(/\D/g, "").slice(0, 4))}
              keyboardType="number-pad"
              placeholder="AAAA"
              editable={!birthdateLocked}
              style={styles.dateInput}
              containerStyle={styles.flex}
              testID="profile-birth-year"
            />
          </View>
          <Text
            variant="caption"
            color={birthError ? "danger" : "textSubtle"}
            style={{ marginTop: -6, marginBottom: spacing.md }}
          >
            {birthError ??
              (birthdateLocked
                ? "La date de naissance ne peut pas être modifiée. Seul votre âge est affiché."
                : "Seul votre âge sera affiché. Elle ne pourra plus être modifiée.")}
          </Text>
          <Text variant="label" color="textMuted" style={{ marginBottom: 8 }}>
            Je suis
          </Text>
          <ChipGroup>
            {GENDERS.map((g) => (
              <Chip
                key={g}
                label={GENDER_LABELS[g]}
                selected={gender === g}
                onPress={() => setGender(g)}
                testID={`profile-gender-${g}`}
              />
            ))}
          </ChipGroup>
        </>
      ) : null}
      {showAbout ? (
        <View style={{ marginTop: showBasics ? spacing.md : 0 }}>
          <TextField
            label="Bio"
            value={bio}
            onChangeText={setBio}
            multiline
            maxLengthCounter={MAX_BIO}
            placeholder="Ce qui vous fait vibrer, ce que vous cherchez…"
            testID="profile-bio"
          />
          <TextField label="Métier (facultatif)" value={jobTitle} onChangeText={setJobTitle} maxLength={60} />
          <TextField
            label="Ville (facultatif)"
            value={city}
            onChangeText={setCity}
            maxLength={60}
            hint="Affichée telle quelle. Votre position exacte n'est jamais partagée."
          />
          <Text variant="label" color="textMuted" style={{ marginBottom: 8 }}>
            Centres d’intérêt ({interestIds.length}/{MAX_INTERESTS})
          </Text>
          {interestsQuery.isLoading ? (
            <ActivityIndicator />
          ) : (
            <ChipGroup>
              {(interestsQuery.data ?? []).map((interest) => (
                <Chip
                  key={interest.id}
                  label={interest.label}
                  selected={interestIds.includes(interest.id)}
                  onPress={() => toggleInterest(interest.id)}
                  testID={`interest-${interest.slug}`}
                />
              ))}
            </ChipGroup>
          )}
        </View>
      ) : null}
      <Button label={submitLabel} onPress={submit} loading={saving} style={{ marginTop: spacing.lg }} testID="profile-submit" />
    </View>
  );
}

const DEFAULT_PREFS: Preferences = { interestedIn: [], ageMin: 18, ageMax: 45, maxDistanceKm: 50 };

export function PreferencesForm({
  initial,
  onSaved,
  submitLabel
}: {
  initial?: Preferences | null;
  onSaved: Saved;
  submitLabel: string;
}) {
  const { spacing } = useTheme();
  const start = initial && initial.interestedIn?.length ? initial : DEFAULT_PREFS;
  const [interestedIn, setInterestedIn] = useState<Gender[]>(start.interestedIn ?? []);
  const [ageMin, setAgeMin] = useState(start.ageMin);
  const [ageMax, setAgeMax] = useState(start.ageMax);
  const [distance, setDistance] = useState(start.maxDistanceKm);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const toggle = (g: Gender) => setInterestedIn((list) => (list.includes(g) ? list.filter((x) => x !== g) : [...list, g]));

  const submit = async () => {
    if (interestedIn.length === 0) {
      setError("Choisissez au moins une option.");
      return;
    }
    const [lo, hi] = clampAgeRange(ageMin, ageMax);
    setSaving(true);
    setError(null);
    try {
      onSaved(await profileApi.savePreferences({ interestedIn, ageMin: lo, ageMax: hi, maxDistanceKm: distance }));
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <View>
      <InlineError message={error} />
      <Text variant="label" color="textMuted" style={{ marginBottom: 8 }}>
        J’aimerais rencontrer
      </Text>
      <ChipGroup>
        {GENDERS.map((g) => (
          <Chip
            key={g}
            label={GENDER_PLURAL_LABELS[g]}
            selected={interestedIn.includes(g)}
            onPress={() => toggle(g)}
            testID={`pref-${g}`}
          />
        ))}
      </ChipGroup>
      <View style={{ marginTop: spacing.md }}>
        <Stepper
          label="Âge minimum"
          value={ageMin}
          min={18}
          max={ageMax}
          onChange={setAgeMin}
          unit=" ans"
          testID="pref-age-min"
        />
        <Stepper
          label="Âge maximum"
          value={ageMax}
          min={ageMin}
          max={99}
          onChange={setAgeMax}
          unit=" ans"
          testID="pref-age-max"
        />
        <Stepper
          label="Distance max."
          value={distance}
          min={5}
          max={500}
          step={5}
          onChange={setDistance}
          unit=" km"
          testID="pref-distance"
        />
      </View>
      <Button
        label={submitLabel}
        onPress={submit}
        loading={saving}
        style={{ marginTop: spacing.lg }}
        testID="preferences-submit"
      />
    </View>
  );
}

/** Opt-in geolocation: only an approximate position (~1 km) is stored. */
export function LocationPanel({ hasLocation, onSaved }: { hasLocation: boolean; onSaved: Saved }) {
  const { spacing } = useTheme();
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const share = async () => {
    setBusy(true);
    setError(null);
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (!permission.granted) {
        setError("Autorisation refusée. Vous pouvez la modifier dans les réglages de votre téléphone.");
        return;
      }
      const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
      onSaved(await profileApi.saveLocation(position.coords.latitude, position.coords.longitude));
      toast("Position approximative enregistrée", "success");
    } catch (e) {
      setError(errorMessage(e, "Impossible d'obtenir votre position."));
    } finally {
      setBusy(false);
    }
  };

  const clear = async () => {
    setBusy(true);
    try {
      onSaved(await profileApi.clearLocation());
      toast("Position supprimée");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <View>
      <InlineError message={error} />
      <Text color="textMuted" style={{ marginBottom: spacing.md }}>
        Votre position sert uniquement à afficher une distance approximative (« à environ 5 km »). Elle est arrondie à environ 1
        km et n’est jamais montrée aux autres membres.
      </Text>
      <Button
        label={hasLocation ? "Mettre à jour ma position" : "Partager ma position approximative"}
        icon="location-outline"
        onPress={share}
        loading={busy}
        testID="location-share"
      />
      {hasLocation ? (
        <Button label="Supprimer ma position" variant="ghost" onPress={clear} style={{ marginTop: spacing.xs }} />
      ) : null}
    </View>
  );
}

/** Photo grid: add, replace, delete, set main (first position). */
export function PhotoManager({ photos, onChange }: { photos: Photo[]; onChange: (photos: Photo[]) => void }) {
  const { colors, radii, spacing } = useTheme();
  const toast = useToast();
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Photo | null>(null);
  const slots = useMemo(() => Array.from({ length: MAX_PHOTOS }, (_, i) => photos[i] ?? null), [photos]);

  const run = async (key: string, action: () => Promise<Photo[]>, success: string) => {
    setBusy(key);
    setError(null);
    try {
      onChange(await action());
      toast(success, "success");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(null);
    }
  };

  const add = async () => {
    const picked = await pickAndCompressPhoto();
    if (!picked) return;
    if ("error" in picked) {
      setError(picked.error);
      return;
    }
    await run("add", () => photosApi.upload(picked.uri), "Photo ajoutée");
  };

  const replace = async (photo: Photo) => {
    setSelected(null);
    const picked = await pickAndCompressPhoto();
    if (!picked) return;
    if ("error" in picked) {
      setError(picked.error);
      return;
    }
    await run(photo.id, () => photosApi.replace(photo.id, picked.uri), "Photo remplacée");
  };

  const makeMain = async (photo: Photo) => {
    setSelected(null);
    const order = [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)];
    await run(photo.id, () => photosApi.reorder(order), "Photo principale mise à jour");
  };

  const remove = async (photo: Photo) => {
    setSelected(null);
    await run(photo.id, () => photosApi.remove(photo.id), "Photo supprimée");
  };

  return (
    <View>
      <InlineError message={error} />
      <View style={styles.grid}>
        {slots.map((photo, index) => (
          <View key={photo?.id ?? `empty-${index}`} style={styles.slotWrap}>
            <Pressable
              onPress={() => (photo ? setSelected(photo) : add())}
              disabled={busy !== null || (!photo && index !== photos.length)}
              accessibilityRole="button"
              accessibilityLabel={photo ? `Photo ${index + 1}, options` : "Ajouter une photo"}
              testID={photo ? `photo-slot-${index}` : index === photos.length ? "photo-add" : undefined}
              style={[
                styles.slot,
                {
                  borderRadius: radii.md,
                  backgroundColor: colors.surfaceMuted,
                  borderColor: index === photos.length ? colors.primary : colors.border
                }
              ]}
            >
              {photo ? (
                <Image source={{ uri: mediaUrl(photo.url) }} style={[StyleSheet.absoluteFill, { borderRadius: radii.md }]} />
              ) : index === photos.length ? (
                <Ionicons name="add" size={28} color={colors.primary} />
              ) : null}
              {busy && (busy === photo?.id || (busy === "add" && index === photos.length)) ? (
                <View
                  style={[StyleSheet.absoluteFill, styles.center, { backgroundColor: colors.overlay, borderRadius: radii.md }]}
                >
                  <ActivityIndicator color="#fff" />
                </View>
              ) : null}
              {index === 0 && photo ? (
                <View style={[styles.mainBadge, { backgroundColor: colors.primary }]}>
                  <Text variant="micro" style={{ color: colors.onPrimary }}>
                    Principale
                  </Text>
                </View>
              ) : null}
            </Pressable>
          </View>
        ))}
      </View>
      <Text variant="caption" color="textSubtle" style={{ marginTop: spacing.xs }}>
        JPEG ou PNG, 10 Mo max. Les métadonnées (dont la localisation) sont supprimées automatiquement.
      </Text>
      <Dialog
        visible={selected !== null}
        title="Cette photo"
        confirmLabel="Remplacer"
        onConfirm={() => selected && replace(selected)}
        onCancel={() => setSelected(null)}
      >
        {selected && selected.position !== 0 ? (
          <Button
            label="Définir comme principale"
            variant="secondary"
            onPress={() => makeMain(selected)}
            style={{ marginBottom: spacing.xs }}
          />
        ) : null}
        {selected ? <Button label="Supprimer" variant="danger" onPress={() => remove(selected)} testID="photo-delete" /> : null}
      </Dialog>
    </View>
  );
}

const styles = StyleSheet.create({
  dateRow: { flexDirection: "row" },
  flex: { flex: 1 },
  dateInput: { textAlign: "center" },
  grid: { flexDirection: "row", flexWrap: "wrap", marginHorizontal: -4 },
  slotWrap: { width: "33.333%", padding: 4 },
  slot: {
    aspectRatio: 3 / 4,
    borderWidth: 1,
    borderStyle: "dashed",
    alignItems: "center",
    justifyContent: "center",
    overflow: "hidden"
  },
  center: { alignItems: "center", justifyContent: "center" },
  mainBadge: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 6, paddingVertical: 2, borderRadius: 6 }
});
