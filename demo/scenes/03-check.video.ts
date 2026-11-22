import { defineVideo } from "termcut";
import { clip, look, narrate, SET_UP, stage } from "./stage.ts";

export default defineVideo({ ...look, output: [clip("03-check")] }, async (t) => {
  await stage(t, "check", SET_UP);
  await narrate(t, "A branch that only refactors code");
  await t.run("git switch --quiet --create refactor-parser");
  await t.sleep("1s");
  await narrate(t, "`wlz check` fails, because the branch records no change");
  await t.run("wlz check --since main");
  await t.expect(/no change file added or modified since main/);
  await t.sleep("2.5s");
  await narrate(t, "An empty change says why the branch needs none");
  await t.run(`wlz new --empty --reason "Refactoring only"`);
  await t.sleep("1.5s");
  await narrate(t, "It goes into the commit with the work");
  await t.run(`git add .changes && git commit -q -m "refactor the parser"`);
  await t.sleep("1s");
  await narrate(t, "Now the check passes");
  await t.run("wlz check --since main");
  await t.expect(/checked 0 changes and 1 empty change/);
  await t.sleep("1s");
});
