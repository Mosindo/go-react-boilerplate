import { useSyncExternalStore } from "react";

export type Toast = {
  id: number;
  message: string;
  tone: "info" | "success" | "error";
  actionLabel?: string;
  onAction?: () => void;
};

let toasts: Toast[] = [];
let nextId = 1;
const listeners = new Set<() => void>();
const emit = () => listeners.forEach((l) => l());

export function showToast(message: string, options: Omit<Toast, "id" | "message" | "tone"> & { tone?: Toast["tone"] } = {}) {
  const toast: Toast = {
    id: nextId++,
    message,
    tone: options.tone ?? "info",
    actionLabel: options.actionLabel,
    onAction: options.onAction
  };
  toasts = [...toasts.slice(-2), toast];
  emit();
  setTimeout(() => dismissToast(toast.id), toast.actionLabel ? 6000 : 3500);
}

export function dismissToast(id: number) {
  const next = toasts.filter((t) => t.id !== id);
  if (next.length !== toasts.length) {
    toasts = next;
    emit();
  }
}

export function useToasts(): Toast[] {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => toasts,
    () => toasts
  );
}
