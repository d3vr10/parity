import * as React from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/utils";

const buttonVariants = cva("btn focus-ring disabled:opacity-45", {
  variants: {
    variant: {
      default: "",
      destructive: "danger",
      outline: "ghost",
      ghost: "ghost",
      link: "linkbtn !h-auto !p-0 !bg-transparent !shadow-none",
    },
    size: {
      default: "",
      sm: "sm",
      block: "block",
      icon: "sm !min-w-11 !w-11 justify-center",
    },
  },
  defaultVariants: { variant: "default", size: "default" },
});

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {
  asChild?: boolean;
}

export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  ({ className, variant, size, asChild = false, ...props }, ref) => {
    const Comp = asChild ? Slot : "button";
    return (
      <Comp className={cn(buttonVariants({ variant, size, className }))} ref={ref} {...props} />
    );
  },
);
Button.displayName = "Button";