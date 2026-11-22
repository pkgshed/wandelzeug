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
    subtitle: "wlz picks the version, writes the changelog, commits it, and tags it.",
  },
  {
    clip: "05-render",
    eyebrow: "Render",
    headline: "Change a template, keep the history",
    subtitle: "Each release keeps its data, so wlz render applies a new template to past releases.",
  },
];

/** What calculateMetadata measures of a clip. */
export type ClipInfo = {
  readonly frames: number;
  readonly width: number;
  readonly height: number;
};

export const TITLE_FRAMES = Math.round(4.5 * FPS);
export const OVERVIEW_FRAMES = Math.round(7 * FPS);
export const FEATURES_FRAMES = Math.round(8 * FPS);
export const END_FRAMES = Math.round(6 * FPS);

/** The frames of a clip scene before its clip starts, while the headline comes in. */
export const CLIP_LEAD_FRAMES = Math.round(1 * FPS);

export const clipSceneFrames = (clip: ClipInfo): number =>
  CLIP_LEAD_FRAMES + clip.frames;

export const totalFrames = (clips: readonly ClipInfo[]): number =>
  TITLE_FRAMES +
  OVERVIEW_FRAMES +
  clips.reduce((sum, clip) => sum + clipSceneFrames(clip), 0) +
  FEATURES_FRAMES +
  END_FRAMES;
