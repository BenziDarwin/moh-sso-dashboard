/* global console, process */
// Self-hosts the import map's shared dependencies (React, Carbon, Redux,
// single-spa, ...). Each one is bundled from the installed lockfile into a
// single content-hashed file under dist/assets/vendor/, and dist/import-map.json
// is rewritten to point at it. Run after staging and before inline-import-map.
//
// Every other shared dependency stays external in each bundle, so the import
// map still resolves one React, one Carbon, and so on, for the whole page.
// Carbon is large, so its two entries only carry the exports that the staged
// shell, microfrontends and packages import.
import { createHash } from "node:crypto";
import {
  cpSync,
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { build } from "esbuild";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const require = createRequire(import.meta.url);
const distDir = join(root, "dist");
const importMapPath = join(distDir, "import-map.json");
const vendorPath = "assets/vendor";
const assetBaseUrl = (process.env.FRONTEND_ASSET_BASE_URL ?? "").replace(/\/$/, "");
const basePath = (process.env.FRONTEND_BASE_PATH ?? "/").replace(/^\/?/, "/").replace(/\/$/, "");
const treeShaken = new Set(["@carbon/react", "@carbon/react/icons"]);

function jsFiles(directory, files = []) {
  if (!existsSync(directory)) return files;
  for (const entry of readdirSync(directory, { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) jsFiles(path, files);
    else if (entry.name.endsWith(".js")) files.push(path);
  }
  return files;
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

// Returns the names imported from `specifier` across the staged bundles, or
// null when any reference is not a plain named import, re-export or
// side-effect import (namespace, default, `export *` or dynamic imports, or
// the specifier in a string elsewhere). Null means the whole module is
// bundled, so an unexpected reference can only cost size, never a missing
// export. Rollup emits side-effect imports of externals in shared chunks to
// keep their execution order; those need the module but none of its exports.
function importedNames(specifier, sources) {
  const names = new Set();
  const quoted = new RegExp(`(["'])${escapeRegExp(specifier)}\\1`, "g");
  const named = /(?:^|[\s;{}()])(?:import|export)\s*\{([^{}]*)\}\s*from\s*$/;
  const sideEffect = /(?:^|[\s;{}()])import\s*$/;

  for (const source of sources) {
    for (const match of source.matchAll(quoted)) {
      const before = source.slice(Math.max(0, match.index - 20000), match.index);
      if (sideEffect.test(before)) continue;
      const clause = before.match(named);
      if (!clause) return null;

      for (const item of clause[1].split(",")) {
        const binding = item.trim();
        if (!binding) continue;
        const parts = binding.match(/^([A-Za-z_$][\w$]*)(?:\s+as\s+[A-Za-z_$][\w$]*)?$/);
        if (!parts || parts[1] === "default") return null;
        names.add(parts[1]);
      }
    }
  }

  return names;
}

function allExports(name) {
  const names = Object.keys(require(name)).filter((key) => key !== "__esModule");
  if ((name === "react" || name.startsWith("react-dom")) && !names.includes("default")) {
    names.push("default");
  }
  return names;
}

async function bundle(name, exportNames, shared) {
  const result = await build({
    absWorkingDir: root,
    stdin: {
      contents: exportNames.length
        ? `export { ${exportNames.join(", ")} } from ${JSON.stringify(name)};`
        : `import ${JSON.stringify(name)};`,
      resolveDir: root,
    },
    outfile: "vendor.js",
    write: false,
    metafile: true,
    bundle: true,
    format: "esm",
    platform: "browser",
    target: "es2022",
    minify: true,
    legalComments: "eof",
    logLevel: "error",
    define: { "process.env.NODE_ENV": '"production"' },
    plugins: [
      {
        name: "shared-import-map-dependencies",
        setup(builder) {
          builder.onResolve({ filter: /^[^./]/ }, ({ path }) =>
            path !== name && shared.has(path) ? { path, external: true } : undefined,
          );
        },
      },
    ],
  });

  // CommonJS packages (notably react-dom/client) call require() for their
  // peers even in an ESM bundle. Bridge those requires to the shared ESM
  // instances that the import map resolves.
  const requires = [
    ...new Set(
      Object.values(result.metafile.outputs)
        .flatMap((output) => output.imports)
        .filter((entry) => entry.external && entry.kind === "require-call")
        .map((entry) => entry.path),
    ),
  ];
  const bridge = requires.length
    ? requires
        .map((peer, index) => `import * as shared${index} from ${JSON.stringify(peer)};`)
        .join("\n") +
      `\nconst require = (name) => { switch(name) { ${requires
        .map(
          (peer, index) =>
            `case ${JSON.stringify(peer)}: return Object.assign({__esModule: true}, shared${index});`,
        )
        .join(" ")} default: throw new Error("Unexpected browser require: " + name); } };\n`
    : "";

  return bridge + result.outputFiles[0].text;
}

if (!existsSync(importMapPath)) {
  throw new Error(`Missing import map: ${importMapPath}; stage the build first`);
}

const importMap = JSON.parse(readFileSync(importMapPath, "utf8"));
const dependencies = Object.keys(importMap.imports).filter((name) => !name.startsWith("@moh-sso/"));
const shared = new Set(dependencies);
const outDir = join(distDir, vendorPath);
const shellSources = jsFiles(join(distDir, "assets"))
  .filter((file) => !file.startsWith(`${outDir}/`))
  .map((file) => readFileSync(file, "utf8"));
const sources = [join(distDir, "mf"), join(distDir, "packages")]
  .flatMap((directory) => jsFiles(directory))
  .map((file) => readFileSync(file, "utf8"))
  .concat(shellSources);

// A shell built with FRONTEND_SHARED_VENDORS=true leaves the shared
// dependencies as bare imports. Each one must resolve through the import map,
// or the page cannot start.
const unresolved = new Set();
const bareImport =
  /(?:^|[\s;{}()])(?:import|export)\s*(?:[\w$*{}\s,]+?from\s*)?["']((?:@[\w.-]+\/)?\w[\w.-]*(?:\/[\w.@-]+)*)["']|\bimport\(\s*["']((?:@[\w.-]+\/)?\w[\w.-]*(?:\/[\w.@-]+)*)["']\s*\)/g;
for (const source of shellSources) {
  for (const match of source.matchAll(bareImport)) {
    const specifier = match[1] ?? match[2];
    if (!importMap.imports[specifier]) unresolved.add(specifier);
  }
}
if (unresolved.size > 0) {
  throw new Error(
    `The shell imports modules that the import map does not provide: ${[...unresolved].join(", ")}`,
  );
}

rmSync(outDir, { recursive: true, force: true });
mkdirSync(outDir, { recursive: true });

for (const name of dependencies) {
  const used = treeShaken.has(name) ? importedNames(name, sources) : null;
  const exportNames = used ? [...used].sort() : allExports(name);
  const quoted = new RegExp(`(["'])${escapeRegExp(name)}\\1`);
  if (used && !sources.some((source) => quoted.test(source))) {
    delete importMap.imports[name];
    console.log(`  ${name}: not imported by any staged bundle; dropped from the import map`);
    continue;
  }

  const code = await bundle(name, exportNames, shared);
  const hash = createHash("sha256").update(code).digest("hex").slice(0, 10);
  const filename = `${name.replace(/^@/, "").replace(/[^A-Za-z0-9]+/g, "-")}-${hash}.js`;
  writeFileSync(join(outDir, filename), code);
  importMap.imports[name] = `${assetBaseUrl}/${vendorPath}/${filename}`;
  const scope = used ? `${exportNames.length} imported exports` : "all exports";
  console.log(`  ${name}: ${filename} (${(code.length / 1024).toFixed(1)} KiB, ${scope})`);
}

const importMapJson = `${JSON.stringify(importMap, null, 2)}\n`;
writeFileSync(importMapPath, importMapJson);

// stage-microfrontends copies dist into dist/<base>/ for a non-root base path.
if (basePath && basePath !== "/") {
  const baseDir = join(distDir, basePath.slice(1));
  rmSync(join(baseDir, vendorPath), { recursive: true, force: true });
  cpSync(outDir, join(baseDir, vendorPath), { recursive: true });
  writeFileSync(join(baseDir, "import-map.json"), importMapJson);
}

console.log(`Self-hosted ${dependencies.length} shared dependencies under /${vendorPath}/.`);
