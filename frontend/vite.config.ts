import { defineConfig } from "vite";

// Wails serves the built assets from ./dist and injects the runtime bridge at
// window.go / window.runtime. Base is relative so the bundle works when loaded
// from the embedded asset server (wails://).
export default defineConfig({
  base: "./",
  build: {
    outDir: "dist",
    emptyOutDir: true,
    target: "es2021",
  },
});
