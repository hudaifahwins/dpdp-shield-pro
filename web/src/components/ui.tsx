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
      className={`border border-border bg-card p-6 shadow-[var(--shadow-sm)] ${className}`}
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
  return <h3 className={`font-display text-2xl text-foreground ${className}`}>{children}</h3>;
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
    primary: "bg-primary text-primary-foreground border-primary",
  };
  return (
    <span
      className={`inline-flex items-center gap-1 border px-2 py-0.5 font-mono text-[10.5px] font-medium uppercase tracking-[0.08em] tabular-nums ${styles[variant]}`}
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
      "bg-primary text-primary-foreground border border-primary hover:opacity-88",
    outline:
      "bg-background text-foreground border border-foreground hover:bg-foreground hover:text-background",
    ghost:
      "bg-transparent text-muted-foreground border border-transparent hover:bg-muted hover:text-foreground",
    danger:
      "bg-danger-soft text-danger border border-danger/40 hover:bg-danger hover:text-white",
  };
  const s =
    size === "sm"
      ? "h-8 px-3.5 text-[11px] tracking-[0.1em]"
      : "h-12 px-6 text-xs tracking-[0.12em]";
  return (
    <button
      {...props}
      className={`inline-flex items-center justify-center gap-2 font-mono font-medium uppercase transition-all duration-150 active:scale-[0.99] disabled:opacity-45 disabled:pointer-events-none cursor-pointer ${v[variant]} ${s} ${className}`}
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
      className={`h-10 w-full border border-border bg-card px-3 font-mono text-xs text-foreground placeholder:text-muted-foreground/70 focus:outline-none focus:border-foreground ${className}`}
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
      className={`h-10 w-full border border-border bg-card px-3 font-mono text-xs text-foreground focus:outline-none focus:border-foreground ${className}`}
    />
  );
}
