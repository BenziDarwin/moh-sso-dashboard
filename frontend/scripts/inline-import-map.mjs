/* global console, process */
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { dirname } from "node:path";
import { fileURLToPath } from "node:url";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const distDir = join(root, "dist");
const basePath = (process.env.FRONTEND_BASE_PATH ?? "/").replace(/^\/?/, "/").replace(/\/$/, "");
const importMapPath = join(distDir, "import-map.json");

const bareImport =
  /(?:^|[\s;{}()])(?:import|export)\s*(?:[\w$*{}\s,]+?from\s*)?["']((?:@[\w.-]+\/)?\w[\w.-]*(?:\/[\w.@-]+)*)["']/g;

function readImportMap() {
  if (!existsSync(importMapPath)) {
    throw new Error(`Missing import map: ${importMapPath}`);
  }

  return JSON.parse(readFileSync(importMapPath, "utf8"));
}

// The self-hosted shared dependencies that the shell entry imports statically,
// and the ones those import in turn. Preloading them lets the browser fetch
// them in parallel with the entry instead of discovering them one level at a
// time. Only same-origin paths are preloaded; CDN entries are left alone.
function modulePreloads(html, imports) {
  const entry = html.match(/<script\s+type="module"[^>]*\ssrc="(\/[^"]+)"/)?.[1];
  if (!entry) return [];

  const preloads = new Set();
  const pending = [entry];
  while (pending.length > 0) {
    const file = join(distDir, pending.pop());
    if (!existsSync(file)) continue;

    for (const match of readFileSync(file, "utf8").matchAll(bareImport)) {
      const url = imports[match[1]];
      if (url?.startsWith("/") && !url.startsWith("//") && !preloads.has(url)) {
        preloads.add(url);
        pending.push(url);
      }
    }
  }

  return [...preloads].sort();
}

function inlineImportMap(indexPath, importMap) {
  if (!existsSync(indexPath)) {
    return false;
  }

  const html = readFileSync(indexPath, "utf8");
  const importMapJson = JSON.stringify(importMap, null, 2);
  // Module preloads must follow the import map: a module fetch that starts
  // before the map is parsed makes browsers ignore the map.
  const preloadLinks = modulePreloads(html, importMap.imports ?? {})
    .map((url) => `\n    <link rel="modulepreload" crossorigin href="${url}" />`)
    .join("");
  const inlineScript = `<script type="importmap">\n${importMapJson}\n    </script>${preloadLinks}`;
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
