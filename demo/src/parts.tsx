/**
 * Building blocks of the scenes: a full frame that fades in and out, and
 * the eyebrow and headline at the top of a scene.
 */

import type React from "react";
import {
  AbsoluteFill,
  interpolate,
  spring,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import { colors, font, GUTTER } from "./theme";

const FADE_FRAMES = 12;

/** A frame in the colours of the theme that fades in at its start and out at its end. */
export const Frame: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const frame = useCurrentFrame();
  const { durationInFrames } = useVideoConfig();
  const opacity = interpolate(
    frame,
    [0, FADE_FRAMES, durationInFrames - FADE_FRAMES, durationInFrames],
    [0, 1, 1, 0],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp" },
  );
  return (
    <AbsoluteFill style={{ background: colors.background, fontFamily: font, color: colors.text }}>
      <AbsoluteFill style={{ opacity }}>{children}</AbsoluteFill>
    </AbsoluteFill>
  );
};

/** A value that springs from 0 to 1, starting at the given frame. */
export const useEntrance = (delay = 0): number => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  return spring({ frame: frame - delay, fps, config: { damping: 200 } });
};

/** The eyebrow, the headline and the subtitle at the top left of a scene. */
export const Heading: React.FC<{
  eyebrow?: string;
  headline: string;
  subtitle?: string;
  /** The space to the left and right edges of the frame. */
  gutter?: number;
}> = ({ eyebrow, headline, subtitle, gutter = GUTTER }) => {
  const enter = useEntrance();
  const lift = (1 - enter) * 24;
  return (
    <div style={{ position: "absolute", left: gutter, right: gutter, top: 64, opacity: enter, transform: `translateY(${lift}px)` }}>
      {eyebrow === undefined ? null : (
        <div style={{ color: colors.accent, fontSize: 26, letterSpacing: 4, textTransform: "uppercase" }}>
          {eyebrow}
        </div>
      )}
      <div style={{ fontSize: 60, fontWeight: 700, marginTop: 10 }}>{headline}</div>
      {subtitle === undefined ? null : (
        <div style={{ color: colors.subtext, fontSize: 28, marginTop: 14 }}>{subtitle}</div>
      )}
    </div>
  );
};
