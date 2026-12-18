import { useSyncExternalStore } from "react";

export type ToastTone = "info" | "success" | "danger";

export type Toast = {
  id: number;
  message: string;
  tone: ToastTone;
};

type Listener = () => void;

let toasts: Toast[] = [];
let nextId = 1;
const listeners = new Set<Listener>();

function emit() {
  listeners.forEach((listener) => listener());
}

function subscribe(listener: Listener) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): Toast[] {
  return toasts;
}

export function showToast(message: string, tone: ToastTone = "info", durationMs = 3500): void {
  if (!message || toasts.some((t) => t.message === message)) {
    return;
  }
  const toast: Toast = { id: nextId++, message, tone };
  toasts = [...toasts.slice(-2), toast];
  emit();
  setTimeout(() => dismissToast(toast.id), durationMs);
}

export function showGlobalError(message: string): void {
  showToast(message, "danger", 5000);
}

export function dismissToast(id: number): void {
  const next = toasts.filter((t) => t.id !== id);
  if (next.length !== toasts.length) {
    toasts = next;
    emit();
  }
}

export function useToasts(): Toast[] {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
}
