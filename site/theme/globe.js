// A small globe of dots. Its colours come from the post's address, so each
// post has its own. It stays still until it is hovered or touched.
(function () {
  "use strict";

  // A small, repeatable random number generator, seeded from a string.
  function seeded(text) {
    var h = 2166136261;
    for (var i = 0; i < text.length; i++) {
      h ^= text.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return function () {
      h += 0x6d2b79f5;
      var t = h;
      t = Math.imul(t ^ (t >>> 15), t | 1);
      t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  var dark = window.matchMedia("(prefers-color-scheme: dark)");
  var still = window.matchMedia("(prefers-reduced-motion: reduce)");

  function globe(canvas) {
    var rand = seeded(canvas.dataset.seed || "manu");
    var hue = Math.floor(rand() * 360);
    var hues = [hue, (hue + 35 + rand() * 30) % 360, (hue + 300 + rand() * 30) % 360];
    var bands = 2 + rand() * 3;
    var phase = rand() * Math.PI * 2;

    // Points spread evenly over a sphere (a Fibonacci lattice).
    var n = 380;
    var points = [];
    for (var i = 0; i < n; i++) {
      var y = 1 - (2 * (i + 0.5)) / n;
      var r = Math.sqrt(1 - y * y);
      var a = i * Math.PI * (3 - Math.sqrt(5));
      var lat = Math.asin(y);
      var c = Math.floor(((Math.sin(lat * bands + Math.cos(a) * 1.3 + phase) + 1) / 2) * 2.999);
      points.push({ x: Math.cos(a) * r, y: y, z: Math.sin(a) * r, c: c });
    }

    var ctx = canvas.getContext("2d");
    var size = canvas.clientWidth || 112;
    var scale = window.devicePixelRatio || 1;
    canvas.width = size * scale;
    canvas.height = size * scale;
    ctx.scale(scale, scale);

    var angle = rand() * Math.PI * 2;
    var tilt = 0.4;
    var spinning = false;
    var last = 0;

    function draw() {
      var light = dark.matches ? 68 : 58;
      var sat = dark.matches ? 30 : 38;
      var R = size / 2 - 4;
      ctx.clearRect(0, 0, size, size);
      var cosA = Math.cos(angle), sinA = Math.sin(angle);
      var cosT = Math.cos(tilt), sinT = Math.sin(tilt);
      for (var i = 0; i < points.length; i++) {
        var p = points[i];
        var x = p.x * cosA + p.z * sinA;
        var z = -p.x * sinA + p.z * cosA;
        var y = p.y * cosT - z * sinT;
        z = p.y * sinT + z * cosT;
        var depth = (z + 1) / 2; // 0 at the back, 1 at the front
        ctx.globalAlpha = 0.12 + depth * 0.78;
        ctx.fillStyle = "hsl(" + hues[p.c] + "," + sat + "%," + light + "%)";
        ctx.beginPath();
        ctx.arc(size / 2 + x * R, size / 2 - y * R, 0.7 + depth * 1.1, 0, Math.PI * 2);
        ctx.fill();
      }
      ctx.globalAlpha = 1;
    }

    function frame(now) {
      if (!spinning) return;
      if (last) angle += (now - last) * 0.0006;
      last = now;
      draw();
      requestAnimationFrame(frame);
    }

    function start() {
      if (spinning || still.matches) return;
      spinning = true;
      last = 0;
      requestAnimationFrame(frame);
    }

    function stop() {
      spinning = false;
    }

    // A mouse spins it while hovering; a touch starts or stops it.
    canvas.addEventListener("pointerenter", function (e) {
      if (e.pointerType === "mouse") start();
    });
    canvas.addEventListener("pointerleave", function (e) {
      if (e.pointerType === "mouse") stop();
    });
    canvas.addEventListener("pointerdown", function (e) {
      if (e.pointerType === "mouse") return;
      if (spinning) { stop(); } else { start(); }
    });
    dark.addEventListener("change", draw);
    draw();
  }

  var canvases = document.querySelectorAll("canvas.globe");
  for (var i = 0; i < canvases.length; i++) globe(canvases[i]);
})();
