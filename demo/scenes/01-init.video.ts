import { defineVideo } from "termcut";
import { clip, look, narrate, stage } from "./stage.ts";

export default defineVideo({ ...look, output: [clip("01-init")] }, async (t) => {
  await stage(t, "init");
  await narrate(t, "A changelog kept by hand, with one release");
  await t.run("cat CHANGELOG.md");
  await t.sleep("1.5s");
  await narrate(t, "`wlz init` adds .changes and two markers, and takes 1.4.2 as the baseline");
  await t.run("wlz init");
  await t.expect(/with baseline 1\.4\.2/);
  await t.sleep("3s");
  await narrate(t, "`wlz latest` reads the newest release");
  await t.run("wlz latest");
  await t.expect(/^1\.4\.2$/m);
  await t.sleep("1s");
});
