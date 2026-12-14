import React from "react";
import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function Card({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      data-slot="card"
      className={cn("panel-surface text-card-foreground", className)}
      {...props}
    />
  );
}

export function CardHeader({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div data-slot="card-header" className={cn("flex flex-col gap-1 border-b-[3px] border-border px-5 py-3.5", className)} {...props} />;
}

export function CardTitle({ className, ...props }: React.HTMLAttributes<HTMLHeadingElement>) {
  return <h3 data-slot="card-title" className={cn("font-display text-[22px] tracking-[0.01em] text-foreground", className)} {...props} />;
}

export function CardDescription({ className, ...props }: React.HTMLAttributes<HTMLParagraphElement>) {
  return <p data-slot="card-description" className={cn("text-sm text-muted-foreground", className)} {...props} />;
}

export function CardContent({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div data-slot="card-content" className={cn("p-5", className)} {...props} />;
}

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "outline" | "ghost" | "danger";
  size?: "sm" | "md";
}

export function Button({ className, variant = "primary", size = "md", ...props }: ButtonProps) {
  const variants = {
    primary:
      "bg-primary text-primary-foreground border-[3px] border-foreground shadow-[4px_4px_0_var(--border)] hover:translate-x-[2px] hover:translate-y-[2px] hover:shadow-[2px_2px_0_var(--border)] active:translate-x-[4px] active:translate-y-[4px] active:shadow-none",
    outline:
      "bg-card text-foreground border-[3px] border-foreground shadow-[4px_4px_0_var(--border)] hover:bg-secondary hover:text-secondary-foreground hover:translate-x-[2px] hover:translate-y-[2px] hover:shadow-[2px_2px_0_var(--border)] active:translate-x-[4px] active:translate-y-[4px] active:shadow-none",
    ghost:
      "bg-transparent text-foreground border-[3px] border-transparent underline decoration-[3px] underline-offset-4 hover:bg-secondary hover:text-secondary-foreground",
    danger:
      "bg-danger-soft text-danger border-[3px] border-danger shadow-[4px_4px_0_var(--border)]",
  };
  const sizes = {
    sm: "h-10 px-4 text-base",
    md: "h-12 px-6 text-lg",
  };
  return (
    <button
      data-slot="button"
      className={cn(
        "inline-flex items-center justify-center gap-2 rounded-none font-display tracking-[0.04em] uppercase transition-all duration-100 ease-out focus-visible:outline-[3px] focus-visible:outline-primary focus-visible:outline-offset-[3px] disabled:opacity-40 disabled:pointer-events-none cursor-pointer whitespace-nowrap",
        variants[variant],
        sizes[size],
        className
      )}
      {...props}
    />
  );
}

export function Badge({
  variant = "neutral",
  className,
  ...props
}: React.HTMLAttributes<HTMLSpanElement> & { variant?: "neutral" | "verified" | "danger" | "warning" | "primary" }) {
  const styles = {
    neutral: "bg-muted text-foreground border border-border",
    verified: "bg-verified text-white border border-verified",
    danger: "bg-danger text-white border border-danger",
    warning: "bg-secondary text-secondary-foreground border border-foreground",
    primary: "bg-primary text-primary-foreground border border-foreground",
  };
  return (
    <span
      data-slot="badge"
      className={cn("inline-flex items-center gap-1.5 rounded-none px-2.5 h-6 font-mono text-[11px] font-bold tracking-[0.06em] uppercase tabular-nums", styles[variant], className)}
      {...props}
    />
  );
}

export function Input({ className, ...props }: React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      data-slot="input"
      className={cn(
        "h-12 w-full rounded-none border-[3px] border-border bg-card px-3.5 text-base text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary focus:shadow-[4px_4px_0_var(--border)] transition-all duration-100",
        className
      )}
      {...props}
    />
  );
}

export function Select({ className, ...props }: React.SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select
      data-slot="select"
      className={cn(
        "h-12 rounded-none border-[3px] border-border bg-card px-3 text-sm font-bold text-foreground focus:outline-none focus:border-primary transition-colors duration-100",
        className
      )}
      {...props}
    />
  );
}
