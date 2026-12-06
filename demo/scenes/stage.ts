/**
 * What every scene shares: the look of the clips, and a fictional project
 * called aurora that a scene sets up off camera before it records.
 */

import { mkdir, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";
import type { defineVideo } from "termcut";

type Script = Parameters<typeof defineVideo>[1];
type Terminal = Parameters<Script>[0];

const demoDirectory = join(import.meta.dir, "..");

/** The path of the clip that a scene renders, which the Remotion composition plays. */
export const clip = (name: string): string =>
  join(demoDirectory, "public", "clips", `${name}.mp4`);

/**
 * The look of every clip. It fits the 1920×1080 composition without
 * scaling up, beside the narration, at the frame rate of the composition. Remotion draws the
 * rounded card and its shadow, so the clip has neither margin nor radius.
 */
export const look = {
  fps: 30,
  cols: 88,
  rows: 24,
  font: { family: "JetBrains Mono", size: 24 },
  theme: "catppuccin-mocha",
  windowBar: "colorful",
  margin: 0,
  borderRadius: 0,
  // tcut waits for the end of this prompt, which shellPrompt keeps.
  prompt: "$ ",
  maxPause: "3s",
  typingSpeed: "40ms",
  endPause: "1.5s",
  requires: ["git"],
} as const;

/** The release date of every recording, so the notes look the same on every render. */
const RELEASE_DATE = "2026-11-22";

/** The changelog that aurora kept by hand before it used wandelzeug. */
const HISTORY = `# Changelog

## [1.4.2] - 2025-03-02

### Fixed

- A crash when the output directory is missing

[1.4.2]: https://github.com/acme/aurora/compare/v1.4.1...v1.4.2
`;

/**
 * The environment of the recorded shell: wlz and frz from .bin, git without
 * the configuration of the machine, fixed authors and dates, and no pager.
 * The wlz and frz functions add the release date to wlz batch and to frz
 * release, which the clips never show. frz passes the date on to wlz.
 */
const environment = (bin: string): string[] => [
  `export PATH="${bin}:$PATH" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_PAGER=cat`,
  `export GIT_AUTHOR_NAME="Ada Lovelace" GIT_AUTHOR_EMAIL=ada@example.com GIT_COMMITTER_NAME="Ada Lovelace" GIT_COMMITTER_EMAIL=ada@example.com`,
  `export GIT_AUTHOR_DATE=${RELEASE_DATE}T09:00:00Z GIT_COMMITTER_DATE=${RELEASE_DATE}T09:00:00Z`,
  `wlz() { case "$1" in batch) command wlz "$@" --date ${RELEASE_DATE} ;; *) command wlz "$@" ;; esac; }`,
  `frz() { case "$1" in release) command frz "$@" --date ${RELEASE_DATE} ;; *) command frz "$@" ;; esac; }`,
];

/** The branch symbol of Powerline, which Nerd Fonts and JetBrains Mono draw. */
const BRANCH_SYMBOL = "\ue0a0";

/**
 * The prompt of the recorded shell, such as "~/aurora (branch symbol) main $ ". It shows
 * the directory in blue and the git branch in magenta, so the clips show
 * that wlz works in a git repository. HOME is the directory above the
 * project, so the project shows as ~/aurora.
 */
const shellPrompt = (home: string): string[] => [
  `export HOME=${home}`,
  `git_branch() { local name; name=$(git branch --show-current 2>/dev/null) && [ -n "$name" ] && printf ' ${BRANCH_SYMBOL} %s' "$name"; }`,
  `PS1='\\[\\e[1;34m\\]\\w\\[\\e[0;35m\\]$(git_branch)\\[\\e[0m\\] $ '`,
  "PS2='> '",
];

/**
 * Clears the screen for the first visible command. Every later prompt gets
 * a blank line before it, so that each command stands apart from the
 * output above it. The first prompt after the clear only turns the blank
 * lines on, so it stays on the top line.
 */
const CLEAR_SCREEN = `PROMPT_COMMAND='PROMPT_COMMAND=echo'; clear`;

/**
 * How long a fresh terminal shows only its prompt before the first
 * command, so that the viewer settles into the shell first.
 */
const FRESH_PROMPT_PAUSE = "2.5s";

/**
 * The title of the chapter that covers the fresh prompt before the first
 * step. The chapters of an MP4 always start at the start of the video, so
 * without this chapter, the first step would seem to start there.
 * scripts/record.ts leaves it out of the narration.
 */
export const FRESH_PROMPT_CHAPTER = "Fresh prompt";

/** The commands that set up wandelzeug in aurora and commit it. */
export const SET_UP = [
  "wlz init >/dev/null",
  "git add --all",
  `git commit --quiet --message "set up wandelzeug"`,
];

/**
 * The commands that set up freigabezeug in aurora, which releases with
 * wandelzeug as its engine, and commit it.
 */
export const SET_UP_RELEASES = [
  "frz setup >/dev/null 2>&1",
  "git add --all",
  `git commit --quiet --message "set up freigabezeug"`,
];

/** The commands that record two changes on main and commit them. */
export const RECORD_TWO_CHANGES = [
  `wlz new --kind Added --body "* Support for TOML config files" >/dev/null`,
  `wlz new --kind Fixed --no-breaking --body "* A crash on an empty config file" --meta pr=42 >/dev/null`,
  "git add --all",
  `git commit --quiet --message "support TOML"`,
];

/**
 * Creates aurora in a fresh directory for the scene, with its hand-kept
 * changelog in a git repository whose origin is on GitHub. It then runs
 * the given commands off camera, clears the screen, and lets the fresh
 * prompt sit for a moment.
 */
export async function stage(
  t: Terminal,
  scene: string,
  commands: readonly string[] = [],
): Promise<void> {
  const home = join("/tmp", "wandelzeug-demo", scene);
  const project = join(home, "aurora");
  await rm(project, { recursive: true, force: true });
  await mkdir(project, { recursive: true });
  await writeFile(join(project, "CHANGELOG.md"), HISTORY);
  await writeFile(join(project, "README.md"), "# aurora\n");

  await t.hide(async () => {
    for (const command of [...environment(join(demoDirectory, ".bin")), ...shellPrompt(home)]) {
      await t.run(command);
    }
    await t.run(`cd ${project}`);
    await t.run("git init --quiet --initial-branch=main");
    await t.run("git remote add origin git@github.com:acme/aurora.git");
    await t.run("git add --all");
    await t.run(`git commit --quiet --message "start aurora"`);
    for (const command of commands) {
      await t.run(command);
    }
    await t.run(CLEAR_SCREEN);
  });
  await t.chapter(FRESH_PROMPT_CHAPTER);
  await t.sleep(FRESH_PROMPT_PAUSE);
}

/**
 * Marks the start of a step with its narration, which the composition
 * shows beside the clip. tcut keeps the narration as the title of an MP4
 * chapter, which loses backslashes, "=", ";" and "#", so a narration with
 * them fails here.
 */
export async function narrate(t: Terminal, text: string): Promise<void> {
  if (/[\\=;#\n]/.test(text)) {
    throw new Error(`narrate ${JSON.stringify(text)}: leave out backslashes, "=", ";" and "#"`);
  }
  await t.chapter(text);
}

/**
 * Types a command that is too long for one line of the terminal on two
 * lines, joined by a backslash, as people type long commands, and waits
 * for the prompt.
 */
export async function runOnTwoLines(t: Terminal, first: string, second: string): Promise<void> {
  await t.type(`${first} \\`);
  await t.enter();
  await t.type(second);
  await t.enter();
  await t.wait();
}
