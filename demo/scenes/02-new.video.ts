// wlz new records a change as its own file, by questions or by options.
import { defineVideo } from "termcut";
import { clip, look, SET_UP, stage } from "./stage.ts";

export default defineVideo(
  { ...look, output: [clip("02-new")], keys: true },
  async (t) => {
    await stage(t, "new", SET_UP);
    await t.run("git switch --quiet --create toml-config");

    await t.type("wlz new");
    await t.enter();
    await t.wait(/No notable change/, { scope: "screen" });
    await t.sleep("1s");
    await t.enter();
    await t.wait(/Support for TOML config/, { scope: "screen" });
    await t.sleep("500ms");
    await t.type("Support for TOML config files");
    await t.enter();
    await t.wait(/created .*added-support-for-toml-config-files\.md/, { scope: "screen" });
    await t.wait();
    await t.sleep("1.5s");

    await t.run(`wlz new -k Fixed --no-breaking -b "* A crash on an empty config file" -m pr=42`);
    await t.run("ls .changes/unreleased");
    await t.run("cat .changes/unreleased/002-*");
    await t.expect(/pr: 42/);
  },
);
