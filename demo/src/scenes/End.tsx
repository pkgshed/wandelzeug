// The end card: the commands that get a project started.
import type React from "react";
import { AbsoluteFill } from "remotion";
import { Frame, useEntrance } from "../parts";
import { colors } from "../theme";

const COMMANDS = ["go install github.com/pkgshed/wandelzeug/cmd/wlz@latest", "wlz init"] as const;

export const End: React.FC = () => {
  const heading = useEntrance();
  const block = useEntrance(12);
  const footer = useEntrance(30);
  return (
    <Frame>
      <AbsoluteFill style={{ justifyContent: "center", alignItems: "center" }}>
        <div style={{ fontSize: 72, fontWeight: 700, opacity: heading }}>Get started</div>
        <div
          style={{
            marginTop: 56,
            padding: "40px 56px",
            background: colors.terminal,
            border: `2px solid ${colors.border}`,
            borderRadius: 16,
            fontSize: 36,
            lineHeight: 1.8,
            opacity: block,
            transform: `scale(${0.96 + 0.04 * block})`,
          }}
        >
          {COMMANDS.map((command) => (
            <div key={command}>
              <span style={{ color: colors.muted }}>$ </span>
              {command}
            </div>
          ))}
        </div>
        <div style={{ marginTop: 56, fontSize: 32, color: colors.subtext, opacity: footer }}>
          github.com/pkgshed/wandelzeug
        </div>
      </AbsoluteFill>
    </Frame>
  );
};
