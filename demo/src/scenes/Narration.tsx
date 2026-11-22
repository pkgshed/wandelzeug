// The narration beside a clip: a step for each command, which appears when
// the command starts. The current step has a dot and its commands in the
// accent colour. A finished step recedes and gets a tick.
import type React from "react";
import { spring, useCurrentFrame, useVideoConfig } from "remotion";
import { colors } from "../theme";
import type { Step } from "../timeline";

const TEXT_SIZE = 26;
const LINE_HEIGHT = 1.4;
const MARKER_WIDTH = 22;

const Tick: React.FC = () => (
  <svg width={MARKER_WIDTH} height={MARKER_WIDTH} viewBox="0 0 24 24" fill="none" stroke={colors.green} strokeWidth={3} strokeLinecap="round" strokeLinejoin="round">
    <path d="M4 12.5l5 5L20 6.5" />
  </svg>
);

const Dot: React.FC = () => (
  <div style={{ width: 12, height: 12, borderRadius: 6, background: colors.accent }} />
);

/** The text of a step, whose commands in backticks stand out while the step is current. */
const StepText: React.FC<{ text: string; current: boolean }> = ({ text, current }) => (
  <>
    {text.split("`").map((part, index) => {
      const isCommand = index % 2 === 1;
      const colour = isCommand && current ? colors.accent : undefined;
      return (
        // The parts never move, so their position is a stable key.
        <span key={index} style={{ color: colour }}>
          {part}
        </span>
      );
    })}
  </>
);

const StepRow: React.FC<{ step: Step; done: boolean }> = ({ step, done }) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const enter = spring({ frame: frame - step.startFrame, fps, config: { damping: 200 } });
  return (
    <div style={{ display: "flex", gap: 18, opacity: enter, transform: `translateX(${(1 - enter) * 24}px)` }}>
      <div style={{ width: MARKER_WIDTH, height: TEXT_SIZE * LINE_HEIGHT, flexShrink: 0, display: "flex", alignItems: "center", justifyContent: "center" }}>
        {done ? <Tick /> : <Dot />}
      </div>
      <div style={{ fontSize: TEXT_SIZE, lineHeight: LINE_HEIGHT, color: done ? colors.muted : colors.text }}>
        <StepText text={step.text} current={!done} />
      </div>
    </div>
  );
};

export const Narration: React.FC<{
  steps: readonly Step[];
  left: number;
  top: number;
  width: number;
}> = ({ steps, left, top, width }) => {
  const frame = useCurrentFrame();
  const started = steps.filter((step) => frame >= step.startFrame);
  return (
    <div style={{ position: "absolute", left, top, width, display: "flex", flexDirection: "column", gap: 30 }}>
      {started.map((step, index) => (
        <StepRow key={step.startFrame} step={step} done={index < started.length - 1} />
      ))}
    </div>
  );
};
