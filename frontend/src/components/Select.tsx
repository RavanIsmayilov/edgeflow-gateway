import * as Radix from "@radix-ui/react-select";
import { Check, ChevronDown } from "lucide-react";

const ALL = "__all__";

interface SelectProps {
  label: string;
  value: string | undefined;
  options: { value: string; label: string }[];
  placeholder: string;
  onChange: (value: string | undefined) => void;
}

export function Select({ label, value, options, placeholder, onChange }: SelectProps) {
  return (
    <Radix.Root
      value={value ?? ALL}
      onValueChange={(next) => onChange(next === ALL ? undefined : next)}
    >
      <Radix.Trigger
        aria-label={label}
        className="flex cursor-pointer items-center gap-2 rounded-md border border-field bg-white py-2 pr-2.5 pl-3 font-normal hover:border-accent"
      >
        <Radix.Value />
        <Radix.Icon>
          <ChevronDown size={16} className="text-mute" />
        </Radix.Icon>
      </Radix.Trigger>
      <Radix.Portal>
        <Radix.Content
          position="popper"
          sideOffset={6}
          className="z-20 min-w-(--radix-select-trigger-width) rounded-lg bg-white p-1 shadow-sheet"
        >
          <Radix.Viewport>
            {[{ value: ALL, label: placeholder }, ...options].map((option) => (
              <Radix.Item
                key={option.value}
                value={option.value}
                className="flex items-center justify-between gap-6 rounded-md px-3 py-2 font-normal outline-none data-highlighted:bg-accent-wash"
              >
                <Radix.ItemText>{option.label}</Radix.ItemText>
                <Radix.ItemIndicator>
                  <Check size={16} className="text-accent" />
                </Radix.ItemIndicator>
              </Radix.Item>
            ))}
          </Radix.Viewport>
        </Radix.Content>
      </Radix.Portal>
    </Radix.Root>
  );
}
