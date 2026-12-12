import React from "react";
import type { AuthScreenProps } from "../../navigation/types";
import { AuthForm } from "./AuthFormScreen";

export default function LoginScreen({ navigation }: AuthScreenProps<"Login">) {
  return (
    <AuthForm
      mode="login"
      onSwitchMode={() => navigation.replace("Register")}
      onForgotPassword={(email) => navigation.navigate("ForgotPassword", { email })}
    />
  );
}
