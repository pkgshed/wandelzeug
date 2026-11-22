// wlz check --since fails a branch without a change file, and an empty change says why it has none.
import { defineVideo } from "termcut";
import { clip, look, SET_UP, stage } from "./stage.ts";

export default defineVideo({ ...look, output: [clip("03-check")] }, async (t) => {
  await stage(t, "check", SET_UP);
  await t.run("git switch --quiet --create refactor-parser");
  await t.run("wlz check --since main");
  await t.expect(/no change file added or modified since main/);
  await t.sleep("2s");
  await t.run(`wlz new --empty --reason "Refactoring only"`);
  await t.run(`git add .changes && git commit --quiet --message "refactor the parser"`);
  await t.run("wlz check --since main");
  await t.expect(/checked 0 changes and 1 empty change/);
});
