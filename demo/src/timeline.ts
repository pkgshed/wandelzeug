/**
 * The scenes of the demo and how long each one runs. The clip scenes run as
 * long as their clips, which calculateMetadata measures.
 */

import { FPS } from "./theme";

/** A scene that plays a terminal clip under a headline. */
export type ClipScene = {
  /** The clip in public/clips, without its extension. */
  readonly clip: string;
  readonly eyebrow: string;
  readonly headline: string;
  readonly subtitle: string;
};

export const CLIP_SCENES: readonly ClipScene[] = [
  {
    clip: "01-init",
    eyebrow: "Set up",
    headline: "Adopt the changelog you have",
    subtitle: "wlz init adds .changes and two markers. Everything already in CHANGELOG.md stays.",
  },
  {
    clip: "02-new",
    eyebrow: "Record",
    headline: "Every change is its own file",
    subtitle: "Answer a few questions, or pass the change as options in a script.",
  },
  {
    clip: "03-check",
    eyebrow: "Check",
    headline: "Enforced in CI",
    subtitle: "A branch without a change file fails. An empty change says why it needs none.",
  },
  {
    clip: "04-release",
    eyebrow: "Release",
    headline: "Release in one step",
    subtitle: "wlz picks the version and writes the changelog, and freigabezeug commits and tags it.",
  },
  {
    clip: "05-render",
    eyebrow: "Render",
    headline: "Change a template, keep the history",
    subtitle: "Each release keeps its data, so wlz render applies a new template to past releases.",
  },
];

/**
 * The narration of a clip as public/clips/NAME.json holds it: each step
 * with its start in seconds. scripts/record.ts writes it from the
 * chapters that the scene marks before its commands.
 */
export type RecordedNarration = {
  readonly steps: readonly { readonly start: number; readonly text: string }[];
};

/** A step of the narration beside a clip, which starts with its command. */
export type Step = {
  readonly startFrame: number;
  /** The narration, with commands in backticks. */
  readonly text: string;
};

/** What calculateMetadata measures and reads of a clip. */
export type ClipInfo = {
  readonly frames: number;
  readonly width: number;
  readonly height: number;
  readonly steps: readonly Step[];
};

export const TITLE_FRAMES = Math.round(4.5 * FPS);
export const OVERVIEW_FRAMES = Math.round(7 * FPS);
export const FEATURES_FRAMES = Math.round(8 * FPS);
export const END_FRAMES = Math.round(6 * FPS);

export const totalFrames = (clips: readonly ClipInfo[]): number =>
  TITLE_FRAMES +
  OVERVIEW_FRAMES +
  clips.reduce((sum, clip) => sum + clip.frames, 0) +
  FEATURES_FRAMES +
  END_FRAMES;
