import React from "react";

export function Card({
  className = "",
  children,
}: {
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <div
      className={`rounded-[10px] border border-border bg-card p-5 shadow-[var(--shadow-md)] ${className}`}
    >
      {children}
    </div>
  );
}

export function CardHeader({
  className = "",
  children,
}: {
  className?: string;
  children: React.ReactNode;
}) {
  return <div className={`mb-4 flex flex-col gap-1 ${className}`}>{children}</div>;
}

export function CardTitle({
  className = "",
  children,
}: {
  className?: string;
  children: React.ReactNode;
}) {
  return <h3 className={`font-display text-lg font-bold tracking-[-0.02em] text-foreground ${className}`}>{children}</h3>;
}

export function CardDescription({
  className = "",
  children,
}: {
  className?: string;
  children: React.ReactNode;
}) {
  return <p className={`text-xs text-muted-foreground ${className}`}>{children}</p>;
}

export function CardContent({
  className = "",
  children,
}: {
  className?: string;
  children: React.ReactNode;
}) {
  return <div className={className}>{children}</div>;
}

export function Badge({
  variant = "neutral",
  children,
}: {
  variant?: "neutral" | "verified" | "danger" | "warning" | "primary";
  children: React.ReactNode;
}) {
  const styles: Record<string, string> = {
    neutral: "bg-muted text-muted-foreground border-border",
    verified: "bg-verified-soft text-verified border-verified/30",
    danger: "bg-danger-soft text-danger border-danger/30",
    warning: "bg-warning-soft text-warning border-warning/30",
    primary: "bg-verified-soft text-primary border-primary/35",
  };
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-[5px] border px-2 py-0.5 font-mono text-[11px] font-semibold uppercase tracking-[0.06em] tabular-nums ${styles[variant]}`}
    >
      {children}
    </span>
  );
}

export function Button({
  variant = "primary",
  size = "md",
  className = "",
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "outline" | "ghost" | "danger";
  size?: "sm" | "md";
}) {
  const v: Record<string, string> = {
    primary:
      "bg-primary text-primary-foreground border border-primary/80 hover:brightness-110 shadow-[0_0_20px_rgba(0,255,148,0.18)]",
    outline:
      "bg-muted/70 text-foreground border border-border hover:border-primary/50 hover:text-primary",
    ghost:
      "bg-transparent text-muted-foreground border border-transparent hover:bg-muted hover:text-foreground",
    danger:
      "bg-danger-soft text-danger border border-danger/40 hover:bg-danger hover:text-white",
  };
  const s =
    size === "sm"
      ? "h-8 px-3 text-[11px] tracking-[0.05em]"
      : "h-10 px-4 text-xs tracking-[0.06em]";
  return (
    <button
      {...props}
      className={`inline-flex items-center justify-center gap-2 rounded-[7px] font-mono font-semibold uppercase transition-all duration-150 active:scale-[0.98] disabled:opacity-45 disabled:pointer-events-none cursor-pointer ${v[variant]} ${s} ${className}`}
    />
  );
}

export function Input({
  className = "",
  ...props
}: React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      {...props}
      className={`h-10 w-full rounded-[7px] border border-border bg-surface-recessed px-3 font-mono text-xs text-foreground placeholder:text-muted-foreground/70 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/40 ${className}`}
    />
  );
}

export function Select({
  className = "",
  ...props
}: React.SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select
      {...props}
      className={`h-10 w-full rounded-[7px] border border-border bg-surface-recessed px-3 font-mono text-xs text-foreground focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/40 ${className}`}
    />
  );
}
