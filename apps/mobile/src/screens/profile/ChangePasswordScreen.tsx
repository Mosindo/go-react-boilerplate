import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { changePassword } from "../../api/auth";
import { errorMessage } from "../../api/client";
import { ScreenHeader } from "../../components/ScreenHeader";
import type { MainScreenProps } from "../../navigation/types";
import { Button, Screen, Text, TextField, showToast } from "../../ui";
import { validatePassword } from "../../utils/validation";

export default function ChangePasswordScreen({ navigation }: MainScreenProps<"ChangePassword">) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [errors, setErrors] = useState<{ current?: string; next?: string; form?: string }>({});
  const mutation = useMutation({
    mutationFn: () => changePassword(current, next),
    onSuccess: () => {
      showToast("Mot de passe modifié. Vos autres appareils ont été déconnectés.", "success");
      navigation.goBack();
    },
    onError: (error) => setErrors({ form: errorMessage(error) })
  });
  const submit = () => {
    const validation = {
      current: current ? undefined : "Indiquez votre mot de passe actuel.",
      next: validatePassword(next) ?? undefined
    };
    setErrors(validation);
    if (!validation.current && !validation.next) mutation.mutate();
  };
  return (
    <Screen scroll>
      <ScreenHeader title="Mot de passe" />
      <TextField autoComplete="password" error={errors.current} label="Mot de passe actuel" onChangeText={setCurrent} secureTextEntry value={current} />
      <TextField
        autoComplete="new-password"
        error={errors.next}
        hint="8 caractères minimum, avec au moins une lettre et un chiffre."
        label="Nouveau mot de passe"
        onChangeText={setNext}
        secureTextEntry
        value={next}
      />
      {errors.form ? <Text color="danger">{errors.form}</Text> : null}
      <Button label="Modifier" loading={mutation.isPending} onPress={submit} />
    </Screen>
  );
}
