import { useEffect, useRef } from "react";

interface Packet {
  x: number;
  y: number;
  vx: number;
  vy: number;
  tokenized: boolean;
  alpha: number;
}

export function CyberCanvas({ burstTrigger }: { burstTrigger: number }) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const packetsRef = useRef<Packet[]>([]);

  // Spawn a burst of inbound crimson packets whenever an interception fires
  useEffect(() => {
    if (burstTrigger === 0) return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    const h = canvas.height;
    for (let i = 0; i < 14; i++) {
      packetsRef.current.push({
        x: Math.random() * 80,
        y: h * (0.2 + Math.random() * 0.6),
        vx: 3.4 + Math.random() * 2.8,
        vy: (Math.random() - 0.5) * 0.5,
        tokenized: false,
        alpha: 0.95,
      });
    }
  }, [burstTrigger]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const reduced = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
    let rafId = 0;

    const resize = () => {
      const parent = canvas.parentElement;
      if (!parent) return;
      canvas.width = parent.clientWidth;
      canvas.height = parent.clientHeight;
    };
    resize();
    window.addEventListener("resize", resize);

    // Seed ambient background telemetry packets
    const spawnAmbient = () => {
      if (packetsRef.current.length < 22 && canvas.width > 0) {
        packetsRef.current.push({
          x: 0,
          y: canvas.height * (0.15 + Math.random() * 0.7),
          vx: 1.4 + Math.random() * 1.4,
          vy: (Math.random() - 0.5) * 0.25,
          tokenized: false,
          alpha: 0.55,
        });
      }
    };

    const draw = () => {
      const w = canvas.width;
      const h = canvas.height;
      const shieldX = w * 0.5;
      ctx.clearRect(0, 0, w, h);

      // Subtle center firewall meridian line
      const grad = ctx.createLinearGradient(shieldX, 0, shieldX, h);
      grad.addColorStop(0, "rgba(0, 255, 148, 0)");
      grad.addColorStop(0.5, "rgba(0, 255, 148, 0.22)");
      grad.addColorStop(1, "rgba(0, 255, 148, 0)");
      ctx.strokeStyle = grad;
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.moveTo(shieldX, 0);
      ctx.lineTo(shieldX, h);
      ctx.stroke();

      // Subtle horizontal topology lanes
      ctx.strokeStyle = "rgba(255, 255, 255, 0.03)";
      for (let i = 1; i <= 4; i++) {
        const ly = (h / 5) * i;
        ctx.beginPath();
        ctx.moveTo(0, ly);
        ctx.lineTo(w, ly);
        ctx.stroke();
      }

      if (!reduced) {
        if (Math.random() < 0.08) spawnAmbient();
        const next: Packet[] = [];
        for (const p of packetsRef.current) {
          p.x += p.vx;
          p.y += p.vy;
          if (!p.tokenized && p.x >= shieldX) {
            p.tokenized = true;
            // Flash ring at shield crossing
            ctx.beginPath();
            ctx.arc(shieldX, p.y, 10, 0, Math.PI * 2);
            ctx.strokeStyle = "rgba(0, 255, 148, 0.45)";
            ctx.lineWidth = 1.5;
            ctx.stroke();
          }
          if (p.x < w + 20) {
            // Packet trail
            const color = p.tokenized
              ? `rgba(0, 255, 148, ${p.alpha})`
              : `rgba(255, 51, 102, ${p.alpha})`;
            ctx.strokeStyle = color;
            ctx.lineWidth = 2;
            ctx.beginPath();
            ctx.moveTo(p.x - 18, p.y);
            ctx.lineTo(p.x, p.y);
            ctx.stroke();

            ctx.fillStyle = color;
            ctx.beginPath();
            ctx.arc(p.x, p.y, 2.2, 0, Math.PI * 2);
            ctx.fill();
            next.push(p);
          }
        }
        packetsRef.current = next;
        rafId = window.requestAnimationFrame(draw);
      }
    };

    draw();
    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener("resize", resize);
    };
  }, []);

  return (
    <canvas
      ref={canvasRef}
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 h-full w-full opacity-70"
    />
  );
}
