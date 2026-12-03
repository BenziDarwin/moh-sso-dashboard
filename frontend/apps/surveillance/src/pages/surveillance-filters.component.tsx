import { SearchDropdown } from "./surveillance-search-dropdown";
import "./surveillance.scss";

type FilterOption = {
  value: string;
  label: string;
};

interface SurveillanceFiltersProps {
  epiWeek?: string;
  region?: string;
  district?: string;
  subCounty?: string;
  epiWeekOptions?: FilterOption[];
  regionOptions?: FilterOption[];
  districtOptions?: FilterOption[];
  subCountyOptions?: FilterOption[];
  onEpiWeekChange?: (value: string) => void;
  onRegionChange?: (value: string) => void;
  onDistrictChange?: (value: string) => void;
  onSubCountyChange?: (value: string) => void;
}

interface FilterDropdownProps {
  id: string;
  label: string;
  placeholder: string;
  value: string;
  options: FilterOption[];
  onChange?: (value: string) => void;
}

/**
 * A searchable dropdown over value/label options; the page controls the value.
 * Clearing it chooses the blank ("All …") option, if the list has one.
 */
function FilterDropdown({ id, label, placeholder, value, options, onChange }: FilterDropdownProps) {
  return (
    <SearchDropdown<FilterOption>
      id={id}
      label={label}
      placeholder={placeholder}
      items={options}
      selectedItem={options.find((option) => option.value === value)}
      itemToString={(option) => option?.label ?? ""}
      disabled={!options.length}
      onChange={(option) => {
        if (option) onChange?.(option.value);
        else if (options.some((item) => item.value === "")) onChange?.("");
      }}
    />
  );
}

export default function SurveillanceFilters({
  epiWeek = "",
  region = "",
  district = "",
  subCounty = "",
  epiWeekOptions = [],
  regionOptions = [],
  districtOptions = [],
  subCountyOptions = [],
  onEpiWeekChange,
  onRegionChange,
  onDistrictChange,
  onSubCountyChange,
}: SurveillanceFiltersProps) {
  return (
    <div className="surveillance-filters">
      <div className="surveillance-filters__grid">
        <div className="surveillance-filters__item">
          <FilterDropdown
            id="epi-week"
            label="EPI Week"
            placeholder="Select a week"
            value={epiWeek}
            options={epiWeekOptions}
            onChange={onEpiWeekChange}
          />
        </div>
        <div className="surveillance-filters__item">
          <FilterDropdown
            id="region"
            label="Region"
            placeholder="All regions"
            value={region}
            options={regionOptions}
            onChange={onRegionChange}
          />
        </div>
        <div className="surveillance-filters__item">
          <FilterDropdown
            id="district"
            label="District"
            placeholder="All districts"
            value={district}
            options={districtOptions}
            onChange={onDistrictChange}
          />
        </div>
        <div className="surveillance-filters__item">
          <FilterDropdown
            id="sub-county"
            label="Sub County"
            placeholder="All sub-counties"
            value={subCounty}
            options={subCountyOptions}
            onChange={onSubCountyChange}
          />
        </div>
      </div>
    </div>
  );
}
