// A terminal clip in a card under its headline, with the narration of its
// commands to the right.
import type React from "react";
import { OffthreadVideo, staticFile } from "remotion";
import { Frame, Heading, useEntrance } from "../parts";
import { colors, HEIGHT, WIDTH } from "../theme";
import type { ClipInfo, ClipScene } from "../timeline";
import { Narration } from "./Narration";

/** The top of the card, below the heading. */
const CARD_TOP = 270;
const CARD_BOTTOM_SPACE = 30;
/**
 * The space between the edges of the frame and the card or the narration.
 * It is narrower than in the other scenes, so the narration gets room.
 */
const CLIP_GUTTER = 72;
const COLUMN_GAP = 48;
/** The narrowest narration, for which a wide clip would scale down. */
const NARRATION_MIN_WIDTH = 360;
/** Lines the first step of the narration up with the first line of the terminal. */
const NARRATION_OFFSET = 34;

export const Clip: React.FC<{ scene: ClipScene; info: ClipInfo; position: string }> = ({ scene, info, position }) => {
  const enter = useEntrance(8);
  // Terminal text stays crisp only at its own size or below.
  const widthForClip = WIDTH - 2 * CLIP_GUTTER - COLUMN_GAP - NARRATION_MIN_WIDTH;
  const scale = Math.min(1, widthForClip / info.width, (HEIGHT - CARD_TOP - CARD_BOTTOM_SPACE) / info.height);
  const width = info.width * scale;
  const height = info.height * scale;
  const narrationLeft = CLIP_GUTTER + width + COLUMN_GAP;

  return (
    <Frame>
      <Heading eyebrow={`${position} · ${scene.eyebrow}`} headline={scene.headline} subtitle={scene.subtitle} gutter={CLIP_GUTTER} />
      <div
        style={{
          position: "absolute",
          top: CARD_TOP,
          left: CLIP_GUTTER,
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
        <OffthreadVideo src={staticFile(`clips/${scene.clip}.mp4`)} muted style={{ width, height }} />
      </div>
      <Narration steps={info.steps} left={narrationLeft} top={CARD_TOP + NARRATION_OFFSET} width={WIDTH - CLIP_GUTTER - narrationLeft} />
    </Frame>
  );
};
