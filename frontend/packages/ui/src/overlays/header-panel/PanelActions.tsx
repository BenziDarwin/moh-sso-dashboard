import { createContext, useContext } from "react";
import type { ReactNode } from "react";
import { createPortal } from "react-dom";

export const PanelFooterContext = createContext<HTMLElement | null>(null);

/** Primary actions live outside the panel's scrolling content. */
export function PanelActions({
  children,
  className = "",
  active = true,
}: {
  children: ReactNode;
  className?: string;
  active?: boolean;
}) {
  const host = useContext(PanelFooterContext);
  if (!active) return null;
  const actions = <div className={`moh-panel-actions ${className}`}>{children}</div>;
  return host ? createPortal(actions, host) : actions;
}
