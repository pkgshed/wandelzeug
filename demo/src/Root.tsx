// The composition of the demo, whose length follows the clips that tcut recorded.
import { parseMedia } from "@remotion/media-parser";
import type React from "react";
import { type CalculateMetadataFunction, Composition, staticFile } from "remotion";
import { Demo, type DemoProps } from "./Demo";
import { FPS, HEIGHT, WIDTH } from "./theme";
import { CLIP_SCENES, type ClipInfo, totalFrames } from "./timeline";

/** Measures the length and the size of a clip in public/clips. */
async function measureClip(clip: string): Promise<ClipInfo> {
  const src = new URL(staticFile(`clips/${clip}.mp4`), window.location.origin).href;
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
