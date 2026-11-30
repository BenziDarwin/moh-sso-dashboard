/* global console, process */
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { dirname } from "node:path";
import { fileURLToPath, URL } from "node:url";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const distDir = join(root, "dist");
const basePath = (process.env.FRONTEND_BASE_PATH ?? "/").replace(/^\/?/, "/").replace(/\/$/, "");
const importMapPath = join(distDir, "import-map.json");

const staticImport =
  /(?:^|[\s;{}()])(?:import|export)\s*(?:[\w$*{}\s,]+?from\s*)?["']([^"'\s]+)["']/g;
const cssFile = /new URL\(\s*["']([^"']+\.css)["']\s*,\s*import\.meta\.url\s*\)/g;

function readImportMap() {
  if (!existsSync(importMapPath)) {
    throw new Error(`Missing import map: ${importMapPath}`);
  }

  return JSON.parse(readFileSync(importMapPath, "utf8"));
}

function sameOrigin(url) {
  return typeof url === "string" && url.startsWith("/") && !url.startsWith("//");
}

function resolveUrl(specifier, fromUrl, imports) {
  if (specifier.startsWith("./") || specifier.startsWith("../")) {
    return new URL(specifier, `https://portal.invalid${fromUrl}`).pathname;
  }
  if (sameOrigin(specifier)) return specifier;
  return sameOrigin(imports[specifier]) ? imports[specifier] : undefined;
}

// Follows the static imports of the given modules through relative chunks and
// the import map, and collects the stylesheets that microfrontend entries add
// at runtime. Only same-origin files that exist in dist are returned, so a
// stray match can never produce a preload that 404s. Dynamic imports are lazy
// and are left out.
function staticGraph(startUrls, imports) {
  const modules = new Set();
  const styles = new Set();
  const pending = startUrls.filter(sameOrigin);

  while (pending.length > 0) {
    const url = pending.pop();
    const file = join(distDir, url);
    if (modules.has(url) || !url.endsWith(".js") || !existsSync(file)) continue;
    modules.add(url);

    const source = readFileSync(file, "utf8");
    for (const match of source.matchAll(staticImport)) {
      const next = resolveUrl(match[1], url, imports);
      if (next && !modules.has(next)) pending.push(next);
    }
    for (const match of source.matchAll(cssFile)) {
      const style = new URL(match[1], `https://portal.invalid${url}`).pathname;
      if (existsSync(join(distDir, style))) styles.add(style);
    }
  }

  return { modules, styles };
}

// The shell entry's static module graph, minus what index.html already loads
// or preloads (Vite adds its own chunks). Preloading these lets the browser
// fetch the shared dependencies in parallel with the entry instead of
// discovering them one level at a time.
function shellPreloads(html, imports) {
  const entry = html.match(/<script\s+type="module"[^>]*\ssrc="(\/[^"]+)"/)?.[1];
  if (!entry) return { entry: undefined, modules: [] };

  const { modules } = staticGraph([entry], imports);
  return {
    entry,
    modules: [...modules].filter((url) => !html.includes(`"${url}"`)).sort(),
    graph: modules,
  };
}

// For each microfrontend, the modules and stylesheets that mounting it needs
// beyond what the shell has already loaded: its entry and static chunks, the
// packages and vendor files they import, and single-spa itself. The shell
// preloads the entry for the current route as soon as it starts, in parallel
// with authentication, instead of after it.
function microfrontendPreloads(imports, shellGraph) {
  const runtime = ["single-spa", "single-spa-react"].map((name) => imports[name]);
  const manifest = {};

  for (const [name, url] of Object.entries(imports)) {
    if (!name.startsWith("@moh-sso/") || !sameOrigin(url) || !url.includes("/mf/")) continue;

    const { modules, styles } = staticGraph([url, ...runtime], imports);
    manifest[name] = {
      modules: [...modules].filter((module) => !shellGraph.has(module)).sort(),
      styles: [...styles].sort(),
    };
  }

  return manifest;
}

function inlineImportMap(indexPath, importMap) {
  if (!existsSync(indexPath)) {
    return false;
  }

  const html = readFileSync(indexPath, "utf8");
  const importMapJson = JSON.stringify(importMap, null, 2);
  const imports = importMap.imports ?? {};
  const shell = shellPreloads(html, imports);
  // Module preloads must follow the import map: a module fetch that starts
  // before the map is parsed makes browsers ignore the map.
  const preloadLinks = shell.modules
    .map((url) => `\n    <link rel="modulepreload" crossorigin href="${url}" />`)
    .join("");
  const manifest = JSON.stringify(
    microfrontendPreloads(imports, shell.graph ?? new Set()),
  ).replaceAll("<", "\\u003c");
  const manifestScript = `\n    <script type="application/json" id="moh-microfrontend-preloads">${manifest}</script>`;
  const inlineScript = `<script type="importmap">\n${importMapJson}\n    </script>${preloadLinks}${manifestScript}`;
  const externalImportMapPattern =
    /<script\s+type=["']importmap["']\s+src=["'][^"']+["']\s*>\s*<\/script>/;

  let nextHtml = html;

  if (nextHtml.includes("<!-- import-map:generated -->")) {
    nextHtml = nextHtml.replace("<!-- import-map:generated -->", inlineScript);
  } else if (externalImportMapPattern.test(nextHtml)) {
    nextHtml = nextHtml.replace(externalImportMapPattern, inlineScript);
  } else if (!nextHtml.includes('type="importmap"')) {
    nextHtml = nextHtml.replace("</head>", `    ${inlineScript}\n  </head>`);
  }

  writeFileSync(indexPath, nextHtml);
  return true;
}

const importMap = readImportMap();
const targets = [join(distDir, "index.html")];

if (basePath && basePath !== "/") {
  targets.push(join(distDir, basePath.slice(1), "index.html"));
}

const updated = targets.filter((target) => inlineImportMap(target, importMap));

if (updated.length === 0) {
  throw new Error("No index.html files were found for import-map injection.");
}

console.log(`Inlined production import map into ${updated.length} HTML file(s).`);
