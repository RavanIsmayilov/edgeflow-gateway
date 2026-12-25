interface SwitchProps {
  label: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}

export function Switch({ label, checked, onChange }: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      onClick={() => onChange(!checked)}
      className="group flex items-center gap-2.5 rounded-md font-normal"
    >
      <span className="flex h-5 w-9 items-center rounded-full bg-field p-0.5 transition-colors group-aria-checked:bg-accent">
        <span className="size-4 rounded-full bg-white transition-transform group-aria-checked:translate-x-4" />
      </span>
      {label}
    </button>
  );
}
