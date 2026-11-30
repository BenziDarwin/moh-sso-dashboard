import { useDeferredValue, useMemo, useState } from "react";
import { ComboBox } from "@carbon/react";
import type { HealthContextNode } from "../types";

const resultLimit = 50;
const label = (item: HealthContextNode) => `${item.name} (${item.code})`;

// Bound the mounted options, while searching the entire registry. A selected
// value stays available even when it lies outside the current search results.
export function HealthContextPicker({
  id,
  titleText,
  contexts,
  value,
  onChange,
  enabledOnly = false,
  excludeId,
  disabled = false,
}: {
  id: string;
  titleText: string;
  contexts: HealthContextNode[];
  value: string;
  onChange: (id: string) => void;
  enabledOnly?: boolean;
  excludeId?: string;
  disabled?: boolean;
}) {
  const [search, setSearch] = useState("");
  const term = useDeferredValue(search).trim().toLowerCase();
  const selected = contexts.find((item) => item.id === value) ?? null;
  const items = useMemo(() => {
    const matches: HealthContextNode[] = [];
    for (const item of contexts) {
      if (item.id === excludeId || (enabledOnly && !item.enabled)) continue;
      if (`${label(item)} ${item.contextType}`.toLowerCase().includes(term)) {
        matches.push(item);
        if (matches.length === resultLimit) break;
      }
    }
    if (selected && !matches.some((item) => item.id === selected.id)) matches.unshift(selected);
    return matches;
  }, [contexts, enabledOnly, excludeId, selected, term]);

  return (
    <ComboBox
      id={id}
      titleText={titleText}
      placeholder="Search by name, code, or type"
      helperText="Showing up to 50 matches. Type to search all contexts."
      items={items}
      selectedItem={selected}
      itemToString={(item) => (item ? label(item) : "")}
      shouldFilterItem={() => true}
      onInputChange={setSearch}
      onChange={({ selectedItem }) => onChange(selectedItem?.id ?? "")}
      disabled={disabled}
    />
  );
}
