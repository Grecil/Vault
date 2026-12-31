import { Select } from '@base-ui/react/select'
import { ChevronDown } from 'lucide-react'

interface Props {
  label: string
  value: string
  options: { value: string; label: string }[]
  onChange: (value: string) => void
}

/** A select that opens the same menu as a file row. */
export function Picker({ label, value, options, onChange }: Props) {
  return (
    <Select.Root items={options} value={value} onValueChange={(next) => onChange(next ?? '')}>
      <Select.Trigger aria-label={label} className="button min-w-0 flex-1 justify-between sm:max-w-44 sm:min-w-32 sm:flex-none">
        <Select.Value className="truncate" />
        <ChevronDown size={18} aria-hidden className="-me-1 shrink-0" />
      </Select.Trigger>
      <Select.Portal>
        <Select.Positioner align="end" sideOffset={4} alignItemWithTrigger={false}>
          <Select.Popup className="raised relative min-w-(--anchor-width) p-1 outline-none">
            <Select.List className="menu-list">
              {options.map((option) => (
                <Select.Item key={option.value} value={option.value} className="menu-item py-2 data-selected:font-semibold">
                  <Select.ItemText className="wrap-anywhere">{option.label}</Select.ItemText>
                </Select.Item>
              ))}
            </Select.List>
          </Select.Popup>
        </Select.Positioner>
      </Select.Portal>
    </Select.Root>
  )
}
