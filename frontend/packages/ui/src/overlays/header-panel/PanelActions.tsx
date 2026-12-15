import { createContext, useContext, useLayoutEffect, useState } from "react";
import type { ReactNode } from "react";

export type PanelActionRegistration = {
  id: symbol;
  content: ReactNode;
  className: string;
};

type PanelActionRegistry = {
  register: (actions: PanelActionRegistration) => void;
  unregister: (id: symbol) => void;
};

export const PanelActionsContext = createContext<PanelActionRegistry | null>(null);

/** Register stateful actions; the shared panel owns and renders the footer. */
export function usePanelActions(
  content: ReactNode,
  { active = true, className = "" }: { active?: boolean; className?: string } = {},
) {
  const registry = useContext(PanelActionsContext);
  const [id] = useState(() => Symbol("panel-actions"));

  useLayoutEffect(() => {
    if (active) registry?.register({ id, content, className });
    else registry?.unregister(id);
  }, [registry, id, content, className, active]);

  useLayoutEffect(() => () => registry?.unregister(id), [registry, id]);
}

/** Compatibility registration for existing consumers. Renders no footer itself. */
export function PanelActions({
  children,
  className = "",
  active = true,
}: {
  children: ReactNode;
  className?: string;
  active?: boolean;
}) {
  usePanelActions(children, { className, active });
  return null;
}
