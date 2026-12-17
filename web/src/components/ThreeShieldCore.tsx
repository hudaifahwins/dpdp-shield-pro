import { useEffect, useRef, useState } from "react";
import * as THREE from "three";
import { CyberCanvas } from "@/components/CyberCanvas";

const CORE_VERTEX = /* glsl */ `
  uniform float uTime;
  uniform float uBurst;
  varying vec3 vNormal;
  varying vec3 vPos;
  varying float vWave;

  void main() {
    vNormal = normalize(normalMatrix * normal);
    vec3 p = position;
    float wave = sin(p.x * 3.2 + uTime * 1.8) * cos(p.y * 3.2 - uTime * 1.4) * sin(p.z * 3.2 + uTime);
    float disp = wave * (0.06 + uBurst * 0.14);
    p += normal * disp;
    vWave = wave;
    vPos = (modelViewMatrix * vec4(p, 1.0)).xyz;
    gl_Position = projectionMatrix * vec4(vPos, 1.0);
  }
`;

const CORE_FRAGMENT = /* glsl */ `
  uniform float uTime;
  uniform float uBurst;
  varying vec3 vNormal;
  varying vec3 vPos;
  varying float vWave;

  void main() {
    vec3 viewDir = normalize(-vPos);
    float fresnel = pow(1.0 - max(dot(viewDir, normalize(vNormal)), 0.0), 2.4);
    float scan = smoothstep(0.45, 0.95, sin(vPos.y * 14.0 - uTime * 4.5) * 0.5 + 0.5);

    vec3 baseCol = vec3(0.02, 0.04, 0.06);
    vec3 emerald = vec3(0.0, 1.0, 0.58);
    vec3 crimson = vec3(1.0, 0.2, 0.4);
    vec3 accent = mix(emerald, crimson, clamp(uBurst * 0.85, 0.0, 0.85));

    vec3 col = baseCol + accent * (fresnel * 1.35 + scan * 0.22 + max(vWave, 0.0) * 0.15);
    float alpha = clamp(0.28 + fresnel * 0.72 + scan * 0.12, 0.0, 0.95);
    gl_FragColor = vec4(col, alpha);
  }
`;

export function ThreeShieldCore({ burstTrigger }: { burstTrigger: number }) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const burstValRef = useRef(0);
  const [webglFailed, setWebglFailed] = useState(false);

  useEffect(() => {
    if (burstTrigger > 0) {
      burstValRef.current = 1.0;
    }
  }, [burstTrigger]);

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    let renderer: THREE.WebGLRenderer;
    try {
      renderer = new THREE.WebGLRenderer({ alpha: true, antialias: true, powerPreference: "high-performance" });
    } catch {
      setWebglFailed(true);
      return;
    }

    const reduced = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
    renderer.setSize(el.clientWidth || 1200, el.clientHeight || 600);
    el.appendChild(renderer.domElement);

    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(42, (el.clientWidth || 1200) / (el.clientHeight || 600), 0.1, 100);
    camera.position.set(0, 0, 7.2);

    const group = new THREE.Group();
    // Position the 3D shield slightly left-center behind the hero bridge so it shines through the dark grid
    group.position.set(-0.35, 0.05, 0);
    scene.add(group);

    // 1. Custom GLSL Shader Core
    const uniforms = {
      uTime: { value: 0 },
      uBurst: { value: 0 },
    };
    const coreGeo = new THREE.IcosahedronGeometry(1.75, 4);
    const coreMat = new THREE.ShaderMaterial({
      vertexShader: CORE_VERTEX,
      fragmentShader: CORE_FRAGMENT,
      uniforms,
      transparent: true,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
    });
    const coreMesh = new THREE.Mesh(coreGeo, coreMat);
    group.add(coreMesh);

    // 2. Outer Geodesic Wireframe Cage
    const wireGeo = new THREE.IcosahedronGeometry(2.15, 2);
    const wireMat = new THREE.MeshBasicMaterial({
      color: 0x00ff94,
      wireframe: true,
      transparent: true,
      opacity: 0.18,
    });
    const wireMesh = new THREE.Mesh(wireGeo, wireMat);
    group.add(wireMesh);

    // 3. Dual Tilted Orbital Telemetry Rings
    const ringGeo1 = new THREE.TorusGeometry(2.75, 0.012, 12, 128);
    const ringMat1 = new THREE.MeshBasicMaterial({ color: 0x00ff94, transparent: true, opacity: 0.35 });
    const ring1 = new THREE.Mesh(ringGeo1, ringMat1);
    ring1.rotation.x = Math.PI * 0.36;
    ring1.rotation.y = Math.PI * 0.18;
    group.add(ring1);

    const ringGeo2 = new THREE.TorusGeometry(3.15, 0.01, 12, 128);
    const ringMat2 = new THREE.MeshBasicMaterial({ color: 0xff3366, transparent: true, opacity: 0.28 });
    const ring2 = new THREE.Mesh(ringGeo2, ringMat2);
    ring2.rotation.x = -Math.PI * 0.28;
    ring2.rotation.y = -Math.PI * 0.22;
    group.add(ring2);

    // 4. 900 GPU Orbital Telemetry Particles
    const count = 900;
    const positions = new Float32Array(count * 3);
    const colors = new Float32Array(count * 3);
    for (let i = 0; i < count; i++) {
      const r = 2.35 + Math.random() * 2.2;
      const theta = Math.random() * Math.PI * 2;
      const phi = Math.acos(2 * Math.random() - 1);
      positions[i * 3] = r * Math.sin(phi) * Math.cos(theta);
      positions[i * 3 + 1] = r * Math.sin(phi) * Math.sin(theta);
      positions[i * 3 + 2] = r * Math.cos(phi);

      const isThreat = i % 5 === 0;
      colors[i * 3] = isThreat ? 1.0 : 0.0;
      colors[i * 3 + 1] = isThreat ? 0.2 : 1.0;
      colors[i * 3 + 2] = isThreat ? 0.4 : 0.58;
    }
    const pGeo = new THREE.BufferGeometry();
    pGeo.setAttribute("position", new THREE.BufferAttribute(positions, 3));
    pGeo.setAttribute("color", new THREE.BufferAttribute(colors, 3));
    const pMat = new THREE.PointsMaterial({
      size: 0.045,
      vertexColors: true,
      transparent: true,
      opacity: 0.75,
      blending: THREE.AdditiveBlending,
      depthWrite: false,
    });
    const points = new THREE.Points(pGeo, pMat);
    group.add(points);

    // Mouse parallax
    let targetRotX = 0;
    let targetRotY = 0;
    const onMove = (e: MouseEvent) => {
      const nx = (e.clientX / window.innerWidth) * 2 - 1;
      const ny = (e.clientY / window.innerHeight) * 2 - 1;
      targetRotY = nx * 0.35;
      targetRotX = ny * 0.22;
    };
    window.addEventListener("mousemove", onMove, { passive: true });

    const onResize = () => {
      if (!el) return;
      const w = el.clientWidth || 1200;
      const h = el.clientHeight || 600;
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
      renderer.setSize(w, h);
    };
    window.addEventListener("resize", onResize);

    const clock = new THREE.Clock();
    let rafId = 0;

    const animate = () => {
      const dt = clock.getDelta();
      const elapsed = clock.getElapsedTime();

      // Decay burst pulse smoothly
      burstValRef.current = Math.max(0, burstValRef.current - dt * 1.4);
      uniforms.uTime.value = elapsed;
      uniforms.uBurst.value = burstValRef.current;

      const speedBoost = 1 + burstValRef.current * 4.0;
      coreMesh.rotation.y += dt * 0.22 * speedBoost;
      coreMesh.rotation.x += dt * 0.08 * speedBoost;
      wireMesh.rotation.y -= dt * 0.14 * speedBoost;
      wireMesh.rotation.z += dt * 0.06;
      ring1.rotation.z += dt * 0.28 * speedBoost;
      ring2.rotation.z -= dt * 0.22 * speedBoost;
      points.rotation.y += dt * 0.07 * speedBoost;

      group.rotation.y += (targetRotY - group.rotation.y) * 0.04;
      group.rotation.x += (targetRotX - group.rotation.x) * 0.04;

      renderer.render(scene, camera);
      if (!reduced) {
        rafId = window.requestAnimationFrame(animate);
      }
    };

    animate();

    return () => {
      window.cancelAnimationFrame(rafId);
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("resize", onResize);
      coreGeo.dispose();
      coreMat.dispose();
      wireGeo.dispose();
      wireMat.dispose();
      ringGeo1.dispose();
      ringMat1.dispose();
      ringGeo2.dispose();
      ringMat2.dispose();
      pGeo.dispose();
      pMat.dispose();
      renderer.dispose();
      if (renderer.domElement.parentElement === el) {
        el.removeChild(renderer.domElement);
      }
    };
  }, []);

  if (webglFailed) {
    return <CyberCanvas burstTrigger={burstTrigger} />;
  }

  return (
    <div
      ref={containerRef}
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 h-full w-full opacity-90"
    />
  );
}
