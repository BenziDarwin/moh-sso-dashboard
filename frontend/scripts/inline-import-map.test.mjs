/* global process */
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

import { versionImportMap } from "./inline-import-map.mjs";

function fixture(files) {
  const dir = mkdtempSync(join(tmpdir(), "moh-import-map-"));
  for (const [path, content] of Object.entries(files)) {
    mkdirSync(join(dir, path, ".."), { recursive: true });
    writeFileSync(join(dir, path), content);
  }
  process.on("exit", () => rmSync(dir, { recursive: true, force: true }));
  return dir;
}

test("stable module entries get a content version; hashed and remote URLs do not", () => {
  const dir = fixture({
    "packages/ui/index.js": "export const usePanelActions = 1;",
    "mf/email/single-spa.js": 'import "./assets/root-AbCdEf12.js";',
    "assets/vendor/react-2a292e5a9d.js": "export default {};",
  });
  const { imports } = versionImportMap(
    {
      imports: {
        "@moh-sso/ui": "/packages/ui/index.js",
        "@moh-sso/email": "/mf/email/single-spa.js",
        react: "/assets/vendor/react-2a292e5a9d.js",
        "@moh-sso/remote": "https://cdn.example.org/remote/index.js",
        "@moh-sso/missing": "/packages/missing/index.js",
      },
    },
    dir,
  );

  assert.match(imports["@moh-sso/ui"], /^\/packages\/ui\/index\.js\?v=[0-9a-f]{12}$/);
  assert.match(imports["@moh-sso/email"], /^\/mf\/email\/single-spa\.js\?v=[0-9a-f]{12}$/);
  assert.equal(imports.react, "/assets/vendor/react-2a292e5a9d.js");
  assert.equal(imports["@moh-sso/remote"], "https://cdn.example.org/remote/index.js");
  assert.equal(imports["@moh-sso/missing"], "/packages/missing/index.js");
});

test("a changed entry gets a new URL, an unchanged one keeps it", () => {
  const map = { imports: { "@moh-sso/ui": "/packages/ui/index.js", "@moh-sso/api": "/packages/api/index.js" } };
  const before = versionImportMap(map, fixture({ "packages/ui/index.js": "v1", "packages/api/index.js": "same" }));
  const after = versionImportMap(map, fixture({ "packages/ui/index.js": "v2", "packages/api/index.js": "same" }));

  assert.notEqual(before.imports["@moh-sso/ui"], after.imports["@moh-sso/ui"]);
  assert.equal(before.imports["@moh-sso/api"], after.imports["@moh-sso/api"]);
});

test("running twice does not add a second version", () => {
  const dir = fixture({ "packages/ui/index.js": "v1" });
  const once = versionImportMap({ imports: { "@moh-sso/ui": "/packages/ui/index.js" } }, dir);
  assert.deepEqual(versionImportMap(once, dir), once);
});
