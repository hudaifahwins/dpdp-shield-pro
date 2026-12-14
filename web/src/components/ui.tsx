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
      className={cn("panel-surface rounded-md text-card-foreground", className)}
      {...props}
    />
  );
}

export function CardHeader({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div data-slot="card-header" className={cn("flex flex-col gap-0.5 border-b border-border px-4 py-3", className)} {...props} />;
}

export function CardTitle({ className, ...props }: React.HTMLAttributes<HTMLHeadingElement>) {
  return <h3 data-slot="card-title" className={cn("text-[13px] font-semibold tracking-tight text-foreground", className)} {...props} />;
}

export function CardDescription({ className, ...props }: React.HTMLAttributes<HTMLParagraphElement>) {
  return <p data-slot="card-description" className={cn("text-xs text-muted-foreground", className)} {...props} />;
}

export function CardContent({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div data-slot="card-content" className={cn("p-4", className)} {...props} />;
}

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "outline" | "ghost" | "danger";
  size?: "sm" | "md";
}

export function Button({ className, variant = "primary", size = "md", ...props }: ButtonProps) {
  const variants = {
    primary: "bg-primary text-primary-foreground hover:brightness-105 border border-transparent font-semibold",
    outline: "bg-surface-recessed text-foreground border border-border hover:bg-muted",
    ghost: "bg-transparent text-muted-foreground hover:text-foreground hover:bg-muted border border-transparent",
    danger: "bg-danger-soft text-danger border border-danger/30 hover:brightness-110",
  };
  const sizes = {
    sm: "h-8 px-3 text-xs",
    md: "h-9 px-3.5 text-sm",
  };
  return (
    <button
      data-slot="button"
      className={cn(
        "inline-flex items-center justify-center gap-1.5 rounded font-medium transition-[background-color,border-color,color,transform,filter] duration-150 ease-[var(--ease-out)] active:scale-[0.98] disabled:opacity-45 disabled:pointer-events-none cursor-pointer whitespace-nowrap",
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
    neutral: "bg-muted text-muted-foreground border-border",
    verified: "bg-verified-soft text-verified border-verified/30",
    danger: "bg-danger-soft text-danger border-danger/30",
    warning: "bg-warning-soft text-warning border-warning/30",
    primary: "bg-primary/15 text-primary border-primary/30",
  };
  return (
    <span
      data-slot="badge"
      className={cn("inline-flex items-center gap-1.5 rounded px-2 py-0.5 text-[11px] font-medium border tabular-nums", styles[variant], className)}
      {...props}
    />
  );
}

export function Input({ className, ...props }: React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      data-slot="input"
      className={cn(
        "h-9 w-full rounded border border-border bg-surface-recessed px-3 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary/60 focus:ring-2 focus:ring-primary/20 transition-colors duration-150",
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
        "h-9 rounded border border-border bg-surface-recessed px-3 text-xs font-medium text-foreground focus:outline-none focus:border-primary/60 focus:ring-2 focus:ring-primary/20 transition-colors duration-150",
        className
      )}
      {...props}
    />
  );
}
