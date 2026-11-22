// A terminal clip in a card under its headline.
import type React from "react";
import { OffthreadVideo, Sequence, staticFile } from "remotion";
import { Frame, Heading, useEntrance } from "../parts";
import { colors, GUTTER, HEIGHT, WIDTH } from "../theme";
import { CLIP_LEAD_FRAMES, type ClipInfo, type ClipScene } from "../timeline";

/** The top of the card, below the heading. */
const CARD_TOP = 270;
const CARD_BOTTOM_SPACE = 30;

export const Clip: React.FC<{ scene: ClipScene; info: ClipInfo; position: string }> = ({ scene, info, position }) => {
  const enter = useEntrance(8);
  // Terminal text stays crisp only at its own size or below.
  const scale = Math.min(1, (WIDTH - 2 * GUTTER) / info.width, (HEIGHT - CARD_TOP - CARD_BOTTOM_SPACE) / info.height);
  const width = info.width * scale;
  const height = info.height * scale;

  return (
    <Frame>
      <Heading eyebrow={`${position} · ${scene.eyebrow}`} headline={scene.headline} subtitle={scene.subtitle} />
      <div
        style={{
          position: "absolute",
          top: CARD_TOP,
          left: (WIDTH - width) / 2,
          width,
          height,
          borderRadius: 16,
          overflow: "hidden",
          background: colors.terminal,
          boxShadow: "0 30px 80px rgba(0, 0, 0, 0.6)",
          opacity: enter,
          transform: `scale(${0.96 + 0.04 * enter})`,
        }}
      >
        <Sequence from={CLIP_LEAD_FRAMES} layout="none">
          <OffthreadVideo src={staticFile(`clips/${scene.clip}.mp4`)} muted style={{ width, height }} />
        </Sequence>
      </div>
    </Frame>
  );
};
