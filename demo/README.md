# Demo video

This directory produces a video of about 80 seconds that shows what wandelzeug does and how a project works with it. [tcut](https://github.com/AmanVarshney01/tcut) records the terminal clips from scripts that run the `wlz` of this checkout, and [Remotion](https://www.remotion.dev) frames the clips with title cards into a 1920×1080 video.

## Render the video

The video renders in a [podman](https://podman.io) container, whose image pins Go, Bun, ffmpeg, git, and the fonts, so it looks the same on every machine. To record the clips and render the video, run the following command in the repository root:

```sh
just demo
```

The video lands in `demo/out/wandelzeug-demo.mp4`, which git ignores, as it does the clips in `demo/public/clips`. To run another step in the container, pass it to the script, as in `demo/render.sh bun run still`.

Without podman, the same steps run with Go, [Bun](https://bun.sh) 1.4.4 or later, and ffmpeg on the machine. The terminal font, JetBrains Mono, must be installed, or tcut uses another one. In this directory, run the following commands:

```sh
bun install
bun run record
bun run render
```

## How it works

- `scenes/` holds one tcut script for each clip. `scenes/stage.ts` sets up a fictional project called aurora off camera before each recording, with fixed git authors and dates and a fixed release date, so the clips show the same content on every recording. Before each command, a scene narrates it with `narrate`, which tcut keeps as a chapter of the clip.
- `scripts/record.ts` builds `wlz` into `.bin` and installs the `frz` that the justfile pins next to it, then records the scenes into `public/clips`, and writes the narration of each clip next to it as JSON. tcut renders the clips through the headless Chrome that Remotion downloads, unless `BUN_CHROME_PATH` names another browser.
- `src/` holds the Remotion composition. `src/timeline.ts` lists the scenes with their headlines, and the composition measures the clips and reads their narration, so its length and the narration beside each clip follow them. To preview it and adjust it, run `bun run studio`.
