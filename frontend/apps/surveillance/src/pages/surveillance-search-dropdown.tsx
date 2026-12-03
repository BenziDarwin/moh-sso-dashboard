import { ComboBox } from "@carbon/react";

interface SearchDropdownProps<T> {
  id: string;
  label: string;
  placeholder: string;
  items: T[];
  selectedItem: T | undefined;
  itemToString: (item: T | null | undefined) => string;
  /** Receives null when the user clears the box. */
  onChange: (item: T | null) => void;
  size?: "sm" | "md" | "lg";
  disabled?: boolean;
}

/**
 * A Carbon ComboBox: a dropdown the user can type into to narrow its options.
 * Typing keeps the options whose text contains what was typed (any case); while
 * the box still shows the current selection, every option is listed.
 */
export function SearchDropdown<T>({
  id,
  label,
  placeholder,
  items,
  selectedItem,
  itemToString,
  onChange,
  size,
  disabled,
}: SearchDropdownProps<T>) {
  const selectedText = itemToString(selectedItem);
  return (
    <ComboBox<T>
      id={id}
      titleText={label}
      placeholder={placeholder}
      items={items}
      selectedItem={selectedItem ?? null}
      itemToString={itemToString}
      size={size}
      disabled={disabled}
      shouldFilterItem={({ item, inputValue }) => {
        const query = (inputValue ?? "").trim().toLowerCase();
        if (!query || inputValue === selectedText) return true;
        return itemToString(item).toLowerCase().includes(query);
      }}
      onChange={({ selectedItem: next }) => {
        // ComboBox also calls onChange to echo a new selectedItem prop (for one,
        // while the page's options are rebuilt). Only report real changes.
        const same =
          (next == null) === (selectedItem == null) && itemToString(next) === selectedText;
        if (!same) onChange(next ?? null);
      }}
    />
  );
}
