import React, { useEffect, useState } from "react";
import { View } from "react-native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { useMyProfile } from "../../api/hooks";
import { profileApi } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { Gender, Preferences } from "../../api/types";
import { OptionGroup } from "../../components/OptionGroup";
import { genderPluralLabels } from "../../lib/format";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, LoadingState, Screen, Section, Stepper, Text, toast } from "../../ui";

type Props = NativeStackScreenProps<AppStackParamList, "Preferences">;

export function PreferencesScreen({ navigation }: Props) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const profile = useMyProfile();
  const [prefs, setPrefs] = useState<Preferences | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (profile.data && !prefs) {
      setPrefs(profile.data.preferences);
    }
  }, [prefs, profile.data]);

  if (!prefs) {
    return <LoadingState />;
  }

  const save = async () => {
    if (prefs.interestedIn.length === 0) {
      toast("Choose at least one option.", "error");
      return;
    }
    setBusy(true);
    try {
      await profileApi.updatePreferences(prefs);
      await queryClient.invalidateQueries({ queryKey: queryKeys.profile });
      await queryClient.resetQueries({ queryKey: queryKeys.candidates });
      toast("Preferences saved.", "success");
      navigation.goBack();
    } catch (e) {
      toast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen scroll edges={["bottom"]} footer={<Button label="Save" onPress={save} loading={busy} />}>
      <View style={{ gap: t.spacing.md, paddingTop: t.spacing.md }}>
        <OptionGroup
          label="Show me"
          options={(["woman", "man", "nonbinary"] as Gender[]).map((g) => ({ value: g, label: genderPluralLabels[g] }))}
          selected={prefs.interestedIn}
          onToggle={(g) =>
            setPrefs((p) =>
              p ? { ...p, interestedIn: p.interestedIn.includes(g) ? p.interestedIn.filter((x) => x !== g) : [...p.interestedIn, g] } : p
            )
          }
        />
      </View>
      <Section title="Age range">
        <Stepper label="Minimum age" value={prefs.ageMin} min={18} max={prefs.ageMax} onChange={(v) => setPrefs({ ...prefs, ageMin: v })} />
        <Stepper label="Maximum age" value={prefs.ageMax} min={prefs.ageMin} max={99} onChange={(v) => setPrefs({ ...prefs, ageMax: v })} />
      </Section>
      <Section title="Distance">
        <Stepper
          label="Maximum distance"
          value={prefs.maxDistanceKm}
          min={5}
          max={500}
          step={prefs.maxDistanceKm >= 100 ? 25 : 5}
          suffix=" km"
          onChange={(v) => setPrefs({ ...prefs, maxDistanceKm: v })}
        />
      </Section>
      <Text variant="caption" tone="subtle" style={{ marginTop: t.spacing.sm }}>
        Matching is mutual: you are shown to people whose preferences also include you. Distance only applies when both of you shared a
        location.
      </Text>
    </Screen>
  );
}
