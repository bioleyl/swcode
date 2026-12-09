import { defineConfig } from 'vite';

// Where GitHub Pages serves the site (https://bioleyl.github.io/swcode/); SITE_BASE overrides it for another host.
// The development server serves from the root.
const PAGES_BASE = process.env.SITE_BASE ?? '/swcode/';
const DEV_BASE = '/';

// Two builds: the site the browser loads, into dist/site, and the render the prerender runs (dist/server).
export default defineConfig(({ command, isPreview, isSsrBuild }) => ({
  base: command === 'build' || isPreview === true ? PAGES_BASE : DEV_BASE,
  build: {
    // One stylesheet for the whole site, instead of one per chunk: fewer blocking requests.
    cssCodeSplit: false,
    outDir: isSsrBuild ? 'dist/server' : 'dist/site',
    target: 'es2024',
  },
  preview: { port: 4320 },
  // The files of public/ are served as they are: pictures, icons.
  publicDir: isSsrBuild ? false : 'public',
  server: { port: 5320 },
  // The server bundle holds the site's code, Jadis and jlib: the prerender sets up the DOM before loading it.
  ssr: { noExternal: true },
}));
