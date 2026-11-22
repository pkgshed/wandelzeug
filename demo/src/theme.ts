/**
 * The look of the composition: the palette of the Catppuccin Mocha theme
 * that the terminal clips use, and their font.
 */

export const colors = {
  background: "#11111b",
  terminal: "#1e1e2e",
  tile: "#181825",
  border: "#313244",
  text: "#cdd6f4",
  subtext: "#a6adc8",
  muted: "#6c7086",
  accent: "#cba6f7",
  green: "#a6e3a1",
  peach: "#fab387",
} as const;

export const font = '"JetBrains Mono Variable", "JetBrains Mono", monospace';

export const FPS = 30;
export const WIDTH = 1920;
export const HEIGHT = 1080;

/** The space between the edges of the frame and its content. */
export const GUTTER = 120;
