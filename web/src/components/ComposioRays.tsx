import { useEffect, useRef } from "react";
import * as THREE from "three";

const VERT = /* glsl */ `
  varying vec2 vUv;
  void main() {
    vUv = uv;
    gl_Position = vec4(position.xy, 0.0, 1.0);
  }
`;

// Architectural radial pleated light-beams with fine photographic film grain (Composio-inspired)
const FRAG = /* glsl */ `
  precision highp float;
  uniform float uTime;
  uniform float uScroll;
  uniform vec2 uResolution;
  uniform vec2 uMouse;
  varying vec2 vUv;

  float hash(vec2 p) {
    p = fract(p * vec2(123.34, 456.21));
    p += dot(p, p + 45.32);
    return fract(p.x * p.y);
  }

  void main() {
    vec2 uv = vUv;
    // Origin centered horizontally near the bottom-center (shifts subtly with scroll & mouse)
    vec2 origin = vec2(0.5 + (uMouse.x - 0.5) * 0.04, -0.32 - uScroll * 0.14);
    vec2 d = uv - origin;
    float aspect = uResolution.x / max(uResolution.y, 1.0);
    vec2 da = vec2(d.x * aspect, d.y);

    float angle = atan(da.x, da.y);
    float dist = length(da);

    // Architectural pleated facets radiating from bottom-center, fanning gently on scroll
    float rays = angle * (14.0 - uScroll * 2.4) + sin(uTime * 0.25) * 0.35 + uScroll * 0.45;
    float facet = fract(rays);
    // Sharp pleated edge on one side, smooth falloff across the facet
    float pleat = smoothstep(0.0, 0.08, facet) * (1.0 - facet * 0.52);

    // Wide luminous porcelain bowl in the upper-center so typography is ultra-legible
    vec2 bowlPos = vec2((uv.x - 0.5) * 1.15, (uv.y - 0.86) * 1.05);
    float bowlDist = length(bowlPos);
    float mask = smoothstep(0.42, 1.02, bowlDist);

    // Deep indigo / ultramarine -> lavender-periwinkle -> warm porcelain #FAF9F6
    vec3 deepIndigo = vec3(0.055, 0.045, 0.285);
    vec3 midViolet  = vec3(0.245, 0.220, 0.620);
    vec3 softMist   = vec3(0.680, 0.665, 0.860);
    vec3 porcelain  = vec3(0.980, 0.976, 0.965);

    // Stronger depth near the bottom corners, soft mist near the bowl rim
    float depthFactor = clamp(1.0 - uv.y * 0.92 + abs(uv.x - 0.5) * 0.35, 0.0, 1.0);
    vec3 rayColor = mix(softMist, midViolet, smoothstep(0.15, 0.68, depthFactor));
    rayColor = mix(rayColor, deepIndigo, smoothstep(0.55, 1.05, depthFactor));

    // Apply pleated facet lighting
    rayColor *= (0.74 + 0.42 * pleat);

    // Blend smoothly into warm porcelain bowl
    vec3 col = mix(porcelain, rayColor, mask * (0.85 + 0.15 * pleat));

    // Fine organic photographic grain (stronger in the pigmented rays, subtle in porcelain)
    float grain = (hash(gl_FragCoord.xy + fract(uTime * 0.05)) - 0.5) * (0.045 + 0.045 * mask);
    col = clamp(col + grain, 0.0, 1.0);

    gl_FragColor = vec4(col, 1.0);
  }
`;

export function ComposioRays() {
  const hostRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const el = hostRef.current;
    if (!el) return;

    let renderer: THREE.WebGLRenderer;
    try {
      renderer = new THREE.WebGLRenderer({ antialias: false, alpha: false, powerPreference: "high-performance" });
    } catch {
      return;
    }

    const reduced = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    renderer.setSize(el.clientWidth || 1440, el.clientHeight || 720);
    el.appendChild(renderer.domElement);

    const scene = new THREE.Scene();
    const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0, 1);

    const uniforms = {
      uTime: { value: 0 },
      uScroll: { value: 0 },
      uResolution: { value: new THREE.Vector2(el.clientWidth || 1440, el.clientHeight || 720) },
      uMouse: { value: new THREE.Vector2(0.5, 0.5) },
    };

    const geo = new THREE.PlaneGeometry(2, 2);
    const mat = new THREE.ShaderMaterial({
      vertexShader: VERT,
      fragmentShader: FRAG,
      uniforms,
      depthTest: false,
      depthWrite: false,
    });
    scene.add(new THREE.Mesh(geo, mat));

    const onMove = (e: MouseEvent) => {
      uniforms.uMouse.value.set(e.clientX / window.innerWidth, 1 - e.clientY / window.innerHeight);
    };
    window.addEventListener("mousemove", onMove, { passive: true });

    const onResize = () => {
      if (!el) return;
      const w = el.clientWidth || 1440;
      const h = el.clientHeight || 720;
      renderer.setSize(w, h);
      uniforms.uResolution.value.set(w, h);
    };
    window.addEventListener("resize", onResize);

    let targetScroll = 0;
    const onScroll = () => {
      const h = Math.max(el.clientHeight || 640, 1);
      targetScroll = Math.min(1.5, Math.max(0, window.scrollY / h));
    };
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });

    const clock = new THREE.Clock();
    let rafId = 0;

    const tick = () => {
      uniforms.uTime.value = clock.getElapsedTime();
      uniforms.uScroll.value += (targetScroll - uniforms.uScroll.value) * 0.1;
      renderer.render(scene, camera);
      if (!reduced) {
        rafId = window.requestAnimationFrame(tick);
      }
    };
    tick();

    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onResize);
      geo.dispose();
      mat.dispose();
      renderer.dispose();
      if (renderer.domElement.parentElement === el) {
        el.removeChild(renderer.domElement);
      }
    };
  }, []);

  return (
    <div
      ref={hostRef}
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 h-full w-full"
      style={{
        background:
          "radial-gradient(ellipse 75% 65% at 50% 18%, #FAF9F6 45%, #8E8AC4 78%, #1B1760 100%)",
      }}
    />
  );
}
