import test from "node:test";
import assert from "node:assert/strict";
import { fileURLToPath } from "node:url";
import { build } from "esbuild";

const resolveDir = fileURLToPath(new URL("..", import.meta.url));
const output = await build({
  stdin: {
    contents: `import React from "react";
      import { renderToStaticMarkup } from "react-dom/server";
      import { CopyableText } from "./src/components/ui/CopyableText";
      export const render = text => renderToStaticMarkup(React.createElement(CopyableText, { text }));`,
    resolveDir, loader: "tsx",
  },
  bundle: true, write: false, platform: "node", format: "esm", jsx: "automatic",
  alias: { "@": resolveDir + "src" },
  banner: { js: 'import { createRequire } from "node:module"; const require = createRequire(process.cwd() + "/package.json");' },
});
const { render } = await import(`data:text/javascript;base64,${Buffer.from(output.outputFiles[0].text).toString("base64")}`);

test("copy button preserves full value in accessible copy name without repeating preview", () => {
  const value = "synthetic-run-with-a-long-identifier";
  const html = render(value);
  assert.match(html, new RegExp(`<button[^>]*type="button"[^>]*aria-label="Copy ${value}"`));
  assert.match(html, /aria-hidden="true"[^>]*class="[^"]*hidden/);
  assert.doesNotMatch(html, /aria-describedby|role="tooltip"/);
});
