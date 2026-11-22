/**
 * Records the terminal clips of the demo: it builds wlz from this checkout,
 * then runs each scene in scenes/ through tcut, one after another, into
 * public/clips. tcut renders through the headless Chrome of Remotion,
 * unless BUN_CHROME_PATH names another one.
 */

import { $ } from "bun";
import { readdir } from "node:fs/promises";
import { join } from "node:path";

const demoDirectory = join(import.meta.dir, "..");
const repository = join(demoDirectory, "..");

/** Asks Remotion for its headless Chrome, which it downloads when missing. */
async function headlessChrome(): Promise<string> {
  const output = await $`bunx remotion browser ensure`.cwd(demoDirectory).text();
  const path = /Has browser at (\S+)/.exec(output)?.[1];
  if (path === undefined) {
    throw new Error(`find the headless Chrome of Remotion in:\n${output}`);
  }
  return path;
}

async function sceneFiles(): Promise<string[]> {
  const names = await readdir(join(demoDirectory, "scenes"));
  return names
    .filter((name) => name.endsWith(".video.ts"))
    .sort()
    .map((name) => join(demoDirectory, "scenes", name));
}

await $`scripts/build.sh ${join(demoDirectory, ".bin", "wlz")}`.cwd(repository);
const chrome = process.env.BUN_CHROME_PATH ?? (await headlessChrome());
const only = process.argv.slice(2);

for (const scene of await sceneFiles()) {
  if (only.length > 0 && !only.some((name) => scene.includes(name))) continue;
  console.log(`recording ${scene}`);
  await $`bunx tcut ${scene} --force`
    .cwd(demoDirectory)
    .env({ ...process.env, BUN_CHROME_PATH: chrome });
}
