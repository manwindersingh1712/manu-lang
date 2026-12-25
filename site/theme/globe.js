// Dot globe.
//
// A sphere of fine dots, shaded by depth in two soft colours. Its tilt, starting
// angle and colours come from data-seed (the post's address): same seed, same
// globe.
//
// At rest it is completely still. Hover over it (or touch it) and it slowly
// turns while the dots part around the pointer; move away and it settles.
// Plain canvas, no libraries.
{
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const darkMode = matchMedia('(prefers-color-scheme: dark)');
  const TAU = Math.PI * 2;

  const hash = s => {
    let h = 2166136261;
    for (const ch of s) { h ^= ch.charCodeAt(0); h = Math.imul(h, 16777619); }
    return h >>> 0;
  };
  const random = seed => () => { // mulberry32
    seed = (seed + 0x6D2B79F5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };

  // Evenly spread points on a sphere (a Fibonacci lattice).
  const COUNT = 900;
  const points = Array.from({ length: COUNT }, (_, i) => {
    const y = 1 - (2 * (i + 0.5)) / COUNT, ring = Math.sqrt(1 - y * y), th = i * 2.39996;
    return [Math.cos(th) * ring, y, Math.sin(th) * ring];
  });

  const start = canvas => {
    const ctx = canvas.getContext('2d');
    const r = random(hash(canvas.dataset.seed || 'manu'));

    // The post's globe.
    const hueTop = 190 + r() * 40;            // soft teal to blue at the top...
    const hueBottom = hueTop + 45 + r() * 25; // ...shading toward lilac at the bottom
    const tilt = 0.2 + r() * 0.35;
    const spin = r() * TAU;

    let w = 0, h = 0, dpr = 1, frame = 0, last = 0;
    let energy = 0, want = 0, release = 0, time = 0;
    const pointer = { x: 0, y: 0, tx: 0, ty: 0 };

    const draw = () => {
      const dark = darkMode.matches;
      ctx.clearRect(0, 0, w, h);
      const R = Math.min(w, h) * 0.42, cx = w / 2, cy = h / 2; // fills the strip's height with a little air
      const rot = spin + time * 0.35;
      const cr = Math.cos(rot), sr = Math.sin(rot), ct = Math.cos(tilt), st = Math.sin(tilt);
      const reach = Math.max(40, R * 0.38);
      for (const [x0, y0, z0] of points) {
        const x1 = x0 * cr + z0 * sr, z1 = -x0 * sr + z0 * cr;
        const y2 = y0 * ct - z1 * st, z2 = y0 * st + z1 * ct;
        if (z2 < -0.15) continue; // only the near side, and a sliver of the edge
        let x = cx + x1 * R, y = cy + y2 * R;
        if (energy > 0.01) { // dots part around the pointer
          const dx = x - pointer.x, dy = y - pointer.y, d = Math.hypot(dx, dy) || 1;
          const f = energy * R * 0.18 * Math.exp(-(d * d) / (2 * reach * reach));
          x += (dx / d) * f; y += (dy / d) * f;
        }
        const depth = (z2 + 0.15) / 1.15;
        const hue = hueTop + (hueBottom - hueTop) * ((y0 + 1) / 2);
        ctx.fillStyle = `hsla(${hue},55%,${dark ? 72 : 50}%,${0.25 + 0.65 * depth})`;
        ctx.beginPath();
        ctx.arc(x, y, (0.45 + 1.15 * depth) * Math.max(0.75, R / 130), 0, TAU);
        ctx.fill();
      }
    };

    const tick = now => {
      frame = 0;
      time += Math.min(0.05, (now - (last || now)) / 1000) * (reduced ? 0 : energy);
      last = now;
      if (release && performance.now() > release) { want = 0; release = 0; }
      energy += (want - energy) * (reduced ? 1 : 0.07);
      pointer.x += (pointer.tx - pointer.x) * 0.15;
      pointer.y += (pointer.ty - pointer.y) * 0.15;
      draw();
      if (want || energy > 0.003 || release) frame = requestAnimationFrame(tick);
      else { energy = 0; last = 0; draw(); } // settled: completely still, no loop running
    };
    const wake = () => { if (!frame) frame = requestAnimationFrame(tick); };

    const aim = (e, jump) => {
      const b = canvas.getBoundingClientRect();
      pointer.tx = e.clientX - b.left; pointer.ty = e.clientY - b.top;
      if (jump) { pointer.x = pointer.tx; pointer.y = pointer.ty; }
    };
    canvas.addEventListener('pointerenter', e => { if (e.pointerType === 'mouse') { want = 1; release = 0; aim(e, energy < 0.05); wake(); } });
    canvas.addEventListener('pointermove', e => { if (want) { aim(e); wake(); } });
    canvas.addEventListener('pointerleave', e => { if (e.pointerType === 'mouse') { want = 0; wake(); } });
    // Touch: wake on touch, settle a couple of seconds after the finger lifts.
    canvas.addEventListener('pointerdown', e => { if (e.pointerType !== 'mouse') { want = 1; release = 0; aim(e, true); wake(); } });
    const lift = e => { if (e.pointerType !== 'mouse') { release = performance.now() + 2200; wake(); } };
    canvas.addEventListener('pointerup', lift);
    canvas.addEventListener('pointercancel', lift);

    const resize = () => {
      dpr = Math.min(devicePixelRatio || 1, 2);
      w = canvas.clientWidth; h = canvas.clientHeight;
      if (!w || !h) return;
      canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      pointer.x = pointer.tx = w / 2; pointer.y = pointer.ty = h / 2;
      draw();
    };
    new ResizeObserver(resize).observe(canvas);
    darkMode.addEventListener('change', () => { if (w) draw(); });
  };

  for (const canvas of document.querySelectorAll('canvas.hero-art')) start(canvas);
}
