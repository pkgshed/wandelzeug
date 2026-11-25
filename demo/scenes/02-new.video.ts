import { defineVideo } from "termcut";
import { clip, look, narrate, runOnTwoLines, SET_UP, stage } from "./stage.ts";

export default defineVideo(
  { ...look, output: [clip("02-new")], keys: true },
  async (t) => {
    await stage(t, "new", SET_UP);
    await narrate(t, "New work starts on a branch");
    await t.run("git switch --quiet --create toml-config");
    await t.sleep("1s");

    await narrate(t, "`wlz new` asks for the kind and the text of the change");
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

    await narrate(t, "Scripts pass the answers as options, with extra data such as a pull request");
    await runOnTwoLines(t, "wlz new -k Fixed --no-breaking -m pr=42", `-b "* A crash on an empty config file"`);
    await t.sleep("2s");
    await narrate(t, "Every change is a file of its own, so branches never conflict");
    await t.run("ls .changes/unreleased");
    await t.sleep("2s");
    await narrate(t, "Front matter holds the data, Markdown the text");
    await t.run("cat .changes/unreleased/002-*");
    await t.expect(/pr: 42/);
    await t.sleep("1s");
  },
);
