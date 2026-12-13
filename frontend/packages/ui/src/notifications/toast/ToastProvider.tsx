import { ActionableNotification, ToastNotification } from "@carbon/react";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import type { ToastAction } from "./useToast";

import "./ToastProvider.scss";

export type ToastKind = "success" | "error" | "info" | "warning";

export type Toast = {
  id: string;
  kind: ToastKind;
  title: string;
  subtitle?: string;
  /** Milliseconds before the toast closes itself; 0 or less keeps it until dismissed. */
  timeout: number;
  dismissible: boolean;
  actions?: ToastAction[];
};

type ToastContextType = {
  push: (toast: Omit<Toast, "id">) => void;
};

const ToastContext = createContext<ToastContextType | null>(null);

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const idPrefix = useId();
  const nextId = useRef(0);
  const timers = useRef(new Map<string, ReturnType<typeof setTimeout>>());

  const remove = useCallback((id: string) => {
    const timer = timers.current.get(id);
    if (timer) clearTimeout(timer);
    timers.current.delete(id);
    setToasts((t) => t.filter((x) => x.id !== id));
  }, []);

  const push = useCallback(
    (toast: Omit<Toast, "id">) => {
      // IDs only identify entries within this provider; they need no crypto API.
      const id = `${idPrefix}-toast-${nextId.current++}`;
      setToasts((t) => [...t, { ...toast, id }]);
      if (toast.timeout > 0) {
        timers.current.set(
          id,
          setTimeout(() => remove(id), toast.timeout),
        );
      }
    },
    [idPrefix, remove],
  );

  useEffect(() => {
    const pending = timers.current;
    return () => pending.forEach((timer) => clearTimeout(timer));
  }, []);

  // A stable value, so showing a toast does not re-render every consumer.
  const value = useMemo(() => ({ push }), [push]);

  return (
    <ToastContext.Provider value={value}>
      {children}

      <div className="moh-toast-stack">
        {toasts.map((t) => {
          const action = t.actions?.[0];
          // ToastNotification may not hold buttons, so a toast with an action
          // is Carbon's actionable notification.
          return action ? (
            <ActionableNotification
              key={t.id}
              kind={t.kind}
              title={t.title}
              subtitle={t.subtitle}
              actionButtonLabel={action.label}
              onActionButtonClick={() => {
                remove(t.id);
                action.onClick();
              }}
              onCloseButtonClick={() => remove(t.id)}
              hideCloseButton={!t.dismissible}
              inline={false}
              lowContrast
            />
          ) : (
            <ToastNotification
              key={t.id}
              kind={t.kind}
              title={t.title}
              subtitle={t.subtitle}
              onCloseButtonClick={() => remove(t.id)}
              hideCloseButton={!t.dismissible}
              lowContrast
            />
          );
        })}
      </div>
    </ToastContext.Provider>
  );
}

export function useToastContext() {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error("useToastContext must be used inside ToastProvider");
  }
  return ctx;
}
