// wlz init adopts the changelog that aurora kept by hand.
import { defineVideo } from "termcut";
import { clip, look, stage } from "./stage.ts";

export default defineVideo({ ...look, output: [clip("01-init")] }, async (t) => {
  await stage(t, "init");
  await t.run("cat CHANGELOG.md");
  await t.sleep("1.5s");
  await t.run("wlz init");
  await t.expect(/with baseline 1\.4\.2/);
  await t.sleep("2.5s");
  await t.run("wlz latest");
  await t.expect(/^1\.4\.2$/m);
});
