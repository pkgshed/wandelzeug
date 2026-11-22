// wlz render applies a changed template to the releases that the changelog holds.
import { defineVideo } from "termcut";
import { clip, look, RECORD_TWO_CHANGES, SET_UP, stage } from "./stage.ts";

export default defineVideo({ ...look, output: [clip("05-render")] }, async (t) => {
  await stage(t, "render", [...SET_UP, ...RECORD_TWO_CHANGES, "wlz release auto >/dev/null"]);
  await t.run("grep ^changeFormat .changes/config.yaml");
  await t.sleep("1.5s");
  await t.run(`sed -i 's|{{text}}"|{{text}}{{#pr}} (#{{pr}}){{/pr}}"|' .changes/config.yaml`);
  await t.run("wlz render");
  await t.expect(/rendered 1 release in CHANGELOG\.md/);
  await t.sleep("1s");
  await t.run("wlz show 1.5.0");
  await t.expect(/A crash on an empty config file \(#42\)/);
});
