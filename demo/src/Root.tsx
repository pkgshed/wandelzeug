// The composition of the demo, whose length follows the clips that tcut recorded.
import { parseMedia } from "@remotion/media-parser";
import type React from "react";
import { type CalculateMetadataFunction, Composition, staticFile } from "remotion";
import { Demo, type DemoProps } from "./Demo";
import { FPS, HEIGHT, WIDTH } from "./theme";
import { CLIP_SCENES, type ClipInfo, type RecordedNarration, type Step, totalFrames } from "./timeline";

/** The address of a file that the recording wrote into public/clips. */
const clipFile = (name: string): string =>
  new URL(staticFile(`clips/${name}`), window.location.origin).href;

/** Reads the narration steps that the recording wrote next to a clip. */
async function readSteps(clip: string): Promise<Step[]> {
  const response = await fetch(clipFile(`${clip}.json`));
  if (!response.ok) {
    throw new Error(`read clips/${clip}.json: status ${response.status}, run "bun run record" first`);
  }
  const narration: RecordedNarration = await response.json();
  return narration.steps.map((step) => ({ startFrame: Math.round(step.start * FPS), text: step.text }));
}

/** Measures the length and the size of a clip in public/clips, and reads its narration. */
async function measureClip(clip: string): Promise<ClipInfo> {
  const src = clipFile(`${clip}.mp4`);
  const { durationInSeconds, dimensions } = await parseMedia({
    src,
    fields: { durationInSeconds: true, dimensions: true },
    acknowledgeRemotionLicense: true,
  });
  if (durationInSeconds === null || dimensions === null) {
    throw new Error(`measure clips/${clip}.mp4: no duration or size, run "bun run record" first`);
  }
  return {
    frames: Math.floor(durationInSeconds * FPS),
    width: dimensions.width,
    height: dimensions.height,
    steps: await readSteps(clip),
  };
}

const calculateMetadata: CalculateMetadataFunction<DemoProps> = async () => {
  const clips = await Promise.all(CLIP_SCENES.map((scene) => measureClip(scene.clip)));
  return { durationInFrames: totalFrames(clips), props: { clips } };
};

export const Root: React.FC = () => (
  <Composition
    id="Demo"
    component={Demo}
    width={WIDTH}
    height={HEIGHT}
    fps={FPS}
    durationInFrames={1}
    defaultProps={{ clips: [] }}
    calculateMetadata={calculateMetadata}
  />
);
