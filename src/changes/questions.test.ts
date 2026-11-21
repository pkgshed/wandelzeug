import { afterEach, beforeEach, describe, expect, test } from "bun:test";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { initProject } from "../project/setup.ts";
import {
  GIT_ENV,
  maskFragmentIds,
  PR_FIELD_CONFIG,
  SCRIPT,
  writeConfig,
} from "../test-helpers.ts";

/** Control sequences, such as colours and cursor moves, which the questions draw with. */
const ESCAPE_SEQUENCES =
  /\u001b(?:\[[0-?]*[ -/]*[@-~]|\][^\u0007\u001b]*(?:\u0007|\u001b\\)|[@-Z\\-_])/g;

/** Keys as a terminal sends them. */
const KEY = {
  down: "\u001b[B",
  enter: "\r",
  interrupt: "\u0003",
} as const;

/** How long a test waits for a question before it fails with the screen so far. */
const PATIENCE_MS = 10_000;

/** The timeout of each test, above the patience, so the screen reaches the failure message. */
const TEST_TIMEOUT_MS = 2 * PATIENCE_MS;

/** A run of "wlz" in a pseudo-terminal, which waits for each question before it answers. */
type TerminalRun = {
  /**
   * Waits until the output after the previous match holds the text. The
   * questions redraw themselves after every key, so a match moves on past
   * what it found, and an earlier drawing never answers a later wait.
   */
  readonly waitFor: (text: string) => Promise<void>;
  readonly type: (keys: string) => void;
  /** The output so far, without control sequences. */
  readonly screen: () => string;
  readonly exited: Promise<number>;
  readonly stop: () => void;
};

function runInTerminal(
  directory: string,
  args: readonly string[],
): TerminalRun {
  const decoder = new TextDecoder();
  const listeners = new Set<() => void>();
  const notify = () => listeners.forEach((listener) => listener());
  let output = "";
  let consumed = 0;
  let closed = false;
  const child = Bun.spawn([process.execPath, SCRIPT, ...args], {
    cwd: directory,
    env: { ...GIT_ENV, VISUAL: "", EDITOR: "", NO_COLOR: "1" },
    terminal: {
      cols: 100,
      rows: 40,
      data: (_terminal, data) => {
        output += decoder.decode(data, { stream: true });
        notify();
      },
      // The terminal closes after the last output, so a wait can fail at once.
      exit: () => {
        closed = true;
        notify();
      },
    },
  });
  const screen = () => output.replace(ESCAPE_SEQUENCES, "");

  const waitFor = (text: string) =>
    new Promise<void>((resolve, reject) => {
      const fail = (reason: string) => {
        finish();
        reject(new Error(`${reason} ${JSON.stringify(text)}:\n${screen()}`));
      };
      const check = () => {
        const found = screen().indexOf(text, consumed);
        if (found !== -1) {
          consumed = found + text.length;
          finish();
          resolve();
          return;
        }
        if (closed) fail("wlz ended without printing");
      };
      const timer = setTimeout(
        () => fail(`waited ${PATIENCE_MS} ms in vain for`),
        PATIENCE_MS,
      );
      const finish = () => {
        clearTimeout(timer);
        listeners.delete(check);
      };
      listeners.add(check);
      check();
    });

  return {
    waitFor,
    type: (keys) => child.terminal?.write(keys),
    screen,
    exited: child.exited,
    stop: () => {
      child.kill();
      child.terminal?.close();
    },
  };
}

/** Reads the path that "wlz new" printed after "created". */
function createdPath(screen: string): string {
  const path = /created (\S+\.md)/.exec(screen)?.[1];
  if (path === undefined) throw new Error(`no created path in:\n${screen}`);
  return path;
}

describe.skipIf(process.platform === "win32")("questions in a terminal", () => {
  let root: string;
  let run: TerminalRun | undefined;

  beforeEach(async () => {
    root = await mkdtemp(join(tmpdir(), "wandelzeug-terminal-"));
    await initProject(root);
  });

  afterEach(async () => {
    run?.stop();
    run = undefined;
    await rm(root, { recursive: true, force: true });
  });

  /** Starts "wlz new" with the given options in a pseudo-terminal. */
  const startNew = (...args: string[]): TerminalRun => {
    run = runInTerminal(root, ["new", ...args]);
    return run;
  };

  const readCreated = async (session: TerminalRun): Promise<string> =>
    readFile(join(root, createdPath(session.screen())), "utf8");

  test(
    "a bare new asks for the kind, the body, and whether a fix breaks",
    async () => {
      const session = startNew();
      await session.waitFor("Kind");
      await session.waitFor("No notable change");
      session.type(KEY.down.repeat(4) + KEY.enter);

      await session.waitFor("Change");
      session.type("Crash on start" + KEY.enter);
      await session.waitFor("Breaking change?");
      session.type("y");

      expect(await session.exited).toBe(0);
      expect(maskFragmentIds(session.screen())).toContain(
        "created .changes/unreleased/001-<id>-fixed-crash-on-start.md",
      );
      expect(await readCreated(session)).toBe(
        "---\nkind: Fixed\nbreaking: true\n---\n* Crash on start\n",
      );
    },
    TEST_TIMEOUT_MS,
  );

  test(
    "the breaking question defaults to no",
    async () => {
      const session = startNew("--kind", "Changed", "--body", "* Format");
      await session.waitFor("Breaking change?");
      session.type(KEY.enter);

      expect(await session.exited).toBe(0);
      expect(await readCreated(session)).toBe(
        "---\nkind: Changed\n---\n* Format\n",
      );
    },
    TEST_TIMEOUT_MS,
  );

  test(
    "a kind that never breaks asks no breaking question",
    async () => {
      const session = startNew();
      await session.waitFor("No notable change");
      session.type(KEY.enter);
      await session.waitFor("Change");
      session.type("Support for TOML config" + KEY.enter);

      expect(await session.exited).toBe(0);
      expect(session.screen()).not.toContain("Breaking change?");
      expect(await readCreated(session)).toBe(
        "---\nkind: Added\n---\n* Support for TOML config\n",
      );
    },
    TEST_TIMEOUT_MS,
  );

  test(
    "no notable change records an empty change with its reason",
    async () => {
      const session = startNew();
      await session.waitFor("No notable change");
      session.type(KEY.down.repeat(6) + KEY.enter);
      await session.waitFor("Reason (optional)");
      session.type("CI only" + KEY.enter);

      expect(await session.exited).toBe(0);
      expect(maskFragmentIds(session.screen())).toContain(
        "created .changes/unreleased/001-<id>-empty.md",
      );
      expect(await readCreated(session)).toBe(
        "---\nempty: true\n---\nCI only\n",
      );
    },
    TEST_TIMEOUT_MS,
  );

  test(
    "content options leave no notable change out of the kinds",
    async () => {
      const session = startNew("--body", "* Feature");
      await session.waitFor("Security");
      expect(session.screen()).not.toContain("No notable change");
      session.type(KEY.interrupt);

      expect(await session.exited).toBe(1);
      expect(session.screen()).toContain("new: cancelled, nothing recorded");
    },
    TEST_TIMEOUT_MS,
  );

  test(
    "an extra field asks again until its answer fits",
    async () => {
      await writeConfig(root, PR_FIELD_CONFIG);
      const session = startNew("--kind", "Added", "--body", "* Feature");
      await session.waitFor("Pull request number");
      session.type("abc" + KEY.enter);
      await session.waitFor("expects an integer");
      session.type("\u007f".repeat(3) + "#42" + KEY.enter);

      expect(await session.exited).toBe(0);
      expect(await readCreated(session)).toBe(
        "---\nkind: Added\npr: 42\n---\n* Feature\n",
      );
    },
    TEST_TIMEOUT_MS,
  );
});
