// The demo video: the title, how it works, a clip for each step, more features, and the end card.
import type React from "react";
import { useEffect, useState } from "react";
import { continueRender, delayRender, Series } from "remotion";
import "@fontsource-variable/jetbrains-mono";
import { Clip } from "./scenes/Clip";
import { End } from "./scenes/End";
import { Features } from "./scenes/Features";
import { Overview } from "./scenes/Overview";
import { Title } from "./scenes/Title";
import {
  CLIP_SCENES,
  type ClipInfo,
  clipSceneFrames,
  END_FRAMES,
  FEATURES_FRAMES,
  OVERVIEW_FRAMES,
  TITLE_FRAMES,
} from "./timeline";

export type DemoProps = {
  /** What calculateMetadata measured of each clip, in the order of CLIP_SCENES. */
  readonly clips: readonly ClipInfo[];
};

/** Holds the render until the browser loaded both weights of the font. */
const useFonts = (): void => {
  const [handle] = useState(() => delayRender("load JetBrains Mono"));
  useEffect(() => {
    const weights = ["400", "700"].map((weight) =>
      document.fonts.load(`${weight} 32px "JetBrains Mono Variable"`),
    );
    Promise.all(weights).then(() => continueRender(handle));
  }, [handle]);
};

export const Demo: React.FC<DemoProps> = ({ clips }) => {
  useFonts();
  return (
    <Series>
      <Series.Sequence durationInFrames={TITLE_FRAMES}>
        <Title />
      </Series.Sequence>
      <Series.Sequence durationInFrames={OVERVIEW_FRAMES}>
        <Overview />
      </Series.Sequence>
      {CLIP_SCENES.map((scene, index) => {
        const info = clips[index];
        if (info === undefined) return null;
        return (
          <Series.Sequence key={scene.clip} durationInFrames={clipSceneFrames(info)}>
            <Clip scene={scene} info={info} position={`${index + 1}/${CLIP_SCENES.length}`} />
          </Series.Sequence>
        );
      })}
      <Series.Sequence durationInFrames={FEATURES_FRAMES}>
        <Features />
      </Series.Sequence>
      <Series.Sequence durationInFrames={END_FRAMES}>
        <End />
      </Series.Sequence>
    </Series>
  );
};
