import { defineVideo } from "termcut";
import { clip, look, narrate, RECORD_TWO_CHANGES, runOnTwoLines, SET_UP, stage } from "./stage.ts";

export default defineVideo({ ...look, output: [clip("05-render")] }, async (t) => {
  await stage(t, "render", [...SET_UP, ...RECORD_TWO_CHANGES, "wlz release auto >/dev/null"]);
  await narrate(t, "Release 1.5.0 lists the fix without its pull request");
  await t.run("wlz show 1.5.0 | grep crash");
  await t.expect(/A crash on an empty config file$/m);
  await t.sleep("2s");
  await narrate(t, "A new changeFormat template adds the pull request number");
  await runOnTwoLines(t, `sed -i 's|{{text}}"$|{{text}}{{#pr}} (#{{pr}}){{/pr}}"|'`, ".changes/wandelzeug.yaml");
  await t.sleep("1.5s");
  await narrate(t, "`wlz render` renders the past releases again from their data");
  await t.run("wlz render");
  await t.expect(/rendered 1 release in CHANGELOG\.md/);
  await t.sleep("2s");
  await narrate(t, "The released fix now names its pull request");
  await t.run("wlz show 1.5.0 | grep crash");
  await t.expect(/A crash on an empty config file \(#42\)/);
  await t.sleep("1s");
});
