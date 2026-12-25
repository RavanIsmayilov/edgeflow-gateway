import clsx from "clsx";
import type { ComponentProps } from "react";

type Variant = "primary" | "secondary";

const styles: Record<Variant, string> = {
  primary: "bg-accent text-white hover:bg-accent-deep",
  secondary: "border border-field bg-white text-accent-deep hover:border-accent",
};

interface ButtonProps extends ComponentProps<"button"> {
  variant?: Variant;
}

export function Button({ variant = "primary", className, ...props }: ButtonProps) {
  return (
    <button
      type="button"
      className={clsx(
        "rounded-full px-4 py-2 font-normal whitespace-nowrap transition-colors disabled:opacity-60",
        styles[variant],
        className,
      )}
      {...props}
    />
  );
}
