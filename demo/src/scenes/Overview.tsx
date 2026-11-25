// How wandelzeug works, in three steps.
import type React from "react";
import { Frame, Heading, useEntrance } from "../parts";
import { colors, GUTTER } from "../theme";

const STEPS = [
  { title: "Record", text: "Each change lands in its own Markdown file, so branches never conflict in CHANGELOG.md." },
  { title: "Check", text: "CI fails a branch without a change file, and validates every entry." },
  { title: "Release", text: "One command turns the files into a release, commits it, and tags it." },
] as const;

const Step: React.FC<{ index: number; title: string; text: string }> = ({ index, title, text }) => {
  const enter = useEntrance(20 + index * 18);
  return (
    <div style={{ display: "flex", alignItems: "baseline", gap: 40, opacity: enter, transform: `translateX(${(1 - enter) * -40}px)` }}>
      <div style={{ fontSize: 96, fontWeight: 700, color: colors.accent, width: 90 }}>{index + 1}</div>
      <div>
        <div style={{ fontSize: 50, fontWeight: 700 }}>{title}</div>
        <div style={{ fontSize: 32, color: colors.subtext, marginTop: 8 }}>{text}</div>
      </div>
    </div>
  );
};

export const Overview: React.FC = () => (
  <Frame>
    <Heading eyebrow="How it works" headline="One file per change, one command per release" />
    <div style={{ position: "absolute", left: GUTTER, right: GUTTER, top: 330, display: "flex", flexDirection: "column", gap: 56 }}>
      {STEPS.map((step, index) => (
        <Step key={step.title} index={index} title={step.title} text={step.text} />
      ))}
    </div>
  </Frame>
);
