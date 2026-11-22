// The title card: the name typed out like a command, then the promise.
import type React from "react";
import { AbsoluteFill, useCurrentFrame } from "remotion";
import { Frame, useEntrance } from "../parts";
import { colors } from "../theme";

const NAME = "wandelzeug";
const FRAMES_PER_LETTER = 3;
const TYPING_START = 10;

export const Title: React.FC = () => {
  const frame = useCurrentFrame();
  const typed = Math.max(0, Math.min(NAME.length, Math.floor((frame - TYPING_START) / FRAMES_PER_LETTER)));
  const typingEnd = TYPING_START + NAME.length * FRAMES_PER_LETTER;
  const cursorOn = frame < typingEnd || Math.floor(frame / 15) % 2 === 0;
  const tagline = useEntrance(typingEnd + 4);

  return (
    <Frame>
      <AbsoluteFill style={{ justifyContent: "center", alignItems: "center" }}>
        <div style={{ fontSize: 150, fontWeight: 700, letterSpacing: -2 }}>
          <span style={{ color: colors.muted }}>$ </span>
          {NAME.slice(0, typed)}
          <span style={{ display: "inline-block", width: 80, height: 150, marginLeft: 8, verticalAlign: "bottom", background: cursorOn ? colors.accent : "transparent" }} />
        </div>
        <div style={{ fontSize: 46, color: colors.subtext, marginTop: 36, opacity: tagline, transform: `translateY(${(1 - tagline) * 16}px)` }}>
          Changelog entries without merge conflicts.
        </div>
      </AbsoluteFill>
    </Frame>
  );
};
