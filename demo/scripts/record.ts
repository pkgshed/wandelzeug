/**
 * Records the terminal clips of the demo: it builds wlz from this checkout
 * and installs the frz that the justfile pins, then runs each scene in
 * scenes/ through tcut, one after another, into public/clips. Next to each
 * clip, it writes the narration steps that the scene marks as chapters.
 * tcut renders through the headless Chrome of Remotion, unless
 * BUN_CHROME_PATH names another one.
 */

import { $ } from "bun";
import { readdir } from "node:fs/promises";
import { basename, join } from "node:path";
import { FRESH_PROMPT_CHAPTER } from "../scenes/stage.ts";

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

/**
 * The narration of a clip as public/clips/NAME.json holds it: each step
 * with its start in seconds, which src/Root.tsx reads.
 */
type Narration = { steps: { start: number; text: string }[] };

/** The chapters of a clip as ffprobe prints them in JSON. */
type ProbedChapters = { chapters: { start_time: string; tags: { title: string } }[] };

/**
 * Reads the chapters that tcut wrote into a clip as narration steps,
 * without the chapter of the fresh prompt.
 */
async function readNarration(clipPath: string): Promise<Narration> {
  const probed: ProbedChapters = await $`ffprobe -v error -show_chapters -print_format json ${clipPath}`.json();
  const steps = probed.chapters
    .filter((chapter) => chapter.tags.title !== FRESH_PROMPT_CHAPTER)
    .map((chapter) => ({ start: Number(chapter.start_time), text: chapter.tags.title }));
  return { steps };
}

async function sceneFiles(): Promise<string[]> {
  const names = await readdir(join(demoDirectory, "scenes"));
  return names
    .filter((name) => name.endsWith(".video.ts"))
    .sort()
    .map((name) => join(demoDirectory, "scenes", name));
}

/**
 * Reads the version of frz that the justfile pins for CI, so the demo
 * releases with the same frz.
 */
async function pinnedFrzVersion(): Promise<string> {
  const justfile = await Bun.file(join(repository, "justfile")).text();
  const version = /^frz_version := "([^"]+)"$/m.exec(justfile)?.[1];
  if (version === undefined) {
    throw new Error("find frz_version in the justfile");
  }
  return version;
}

const bin = join(demoDirectory, ".bin");
await $`scripts/build.sh ${join(bin, "wlz")}`.cwd(repository);
// frz needs a newer Go than wlz, which GOTOOLCHAIN=auto downloads.
await $`go install github.com/pkgshed/freigabezeug/cmd/frz@${await pinnedFrzVersion()}`
  .cwd(repository)
  .env({ ...process.env, GOBIN: bin, GOTOOLCHAIN: "auto" });
const chrome = process.env.BUN_CHROME_PATH ?? (await headlessChrome());
const only = process.argv.slice(2);

for (const scene of await sceneFiles()) {
  if (only.length > 0 && !only.some((name) => scene.includes(name))) continue;
  console.log(`recording ${scene}`);
  await $`bunx tcut ${scene} --force`
    .cwd(demoDirectory)
    .env({ ...process.env, BUN_CHROME_PATH: chrome });

  const clipPath = join(demoDirectory, "public", "clips", `${basename(scene, ".video.ts")}.mp4`);
  const narration = await readNarration(clipPath);
  await Bun.write(clipPath.replace(/\.mp4$/, ".json"), `${JSON.stringify(narration, null, 2)}\n`);
}
