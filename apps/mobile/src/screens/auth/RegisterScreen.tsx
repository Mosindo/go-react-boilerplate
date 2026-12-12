import React from "react";
import type { AuthScreenProps } from "../../navigation/types";
import { AuthForm } from "./AuthFormScreen";

export default function RegisterScreen({ navigation }: AuthScreenProps<"Register">) {
  return <AuthForm mode="register" onSwitchMode={() => navigation.replace("Login")} />;
}
