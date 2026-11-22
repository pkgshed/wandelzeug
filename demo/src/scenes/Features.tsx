// The features that the clips leave out.
import type React from "react";
import { Frame, Heading, useEntrance } from "../parts";
import { colors, GUTTER } from "../theme";

const FEATURES = [
  { title: "Extra fields", text: "Pull request numbers, areas or tickets that wlz new asks for and wlz check validates." },
  { title: "Links", text: "References such as [#42] become links to your tracker." },
  { title: "Versions in step", text: "Files such as package.json follow each release." },
  { title: "Your history", text: "wlz import gives old releases their data, and wlz offboard leaves a plain changelog." },
  { title: "Monorepos", text: "Each project keeps its own .changes directory." },
  { title: "One binary", text: "Nothing else to install, and completion for five shells." },
] as const;

const Tile: React.FC<{ index: number; title: string; text: string }> = ({ index, title, text }) => {
  const enter = useEntrance(15 + index * 8);
  return (
    <div
      style={{
        background: colors.tile,
        border: `2px solid ${colors.border}`,
        borderRadius: 16,
        padding: "36px 40px",
        opacity: enter,
        transform: `translateY(${(1 - enter) * 30}px)`,
      }}
    >
      <div style={{ fontSize: 36, fontWeight: 700, color: colors.green }}>{title}</div>
      <div style={{ fontSize: 27, color: colors.subtext, marginTop: 14, lineHeight: 1.4 }}>{text}</div>
    </div>
  );
};

export const Features: React.FC = () => (
  <Frame>
    <Heading eyebrow="And more" headline="Made for teams and their tools" />
    <div style={{ position: "absolute", left: GUTTER, right: GUTTER, top: 300, display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 36 }}>
      {FEATURES.map((feature, index) => (
        <Tile key={feature.title} index={index} title={feature.title} text={feature.text} />
      ))}
    </div>
  </Frame>
);
