import { defineVideo } from "termcut";
import { clip, look, narrate, RECORD_TWO_CHANGES, SET_UP, stage } from "./stage.ts";

export default defineVideo({ ...look, output: [clip("04-release")] }, async (t) => {
  await stage(t, "release", [...SET_UP, ...RECORD_TWO_CHANGES]);
  await narrate(t, "An added feature makes the next version 1.5.0");
  await t.run("wlz next auto");
  await t.expect(/^1\.5\.0$/m);
  await t.sleep("2s");
  await narrate(t, "`wlz release` writes the changelog, commits it, and tags the commit");
  await t.run("wlz release auto");
  await t.expect(/released 1\.5\.0 in commit/);
  await t.sleep("2s");
  await narrate(t, "The release commit carries the tag v1.5.0");
  await t.run("git log --oneline --decorate -1");
  await t.sleep("1.5s");
  await narrate(t, "`wlz show` prints the notes, ready for a GitHub release");
  await t.run("wlz show 1.5.0");
  await t.expect(/compare\/v1\.4\.2\.\.\.v1\.5\.0/);
  await t.sleep("1s");
});
