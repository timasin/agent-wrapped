const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const video = fs.readFileSync("web/video.js", "utf8");

for (const count of [4, 5, 6, 7]) {
  const buttons = {};
  const noop = () => {};
  let card;
  const context = vm.createContext({
    names: Array(count), c: {}, document: { addEventListener: noop },
    $: id => buttons[id] ??= {}, draw: index => { card = index; },
    g: {save: noop, restore: noop, translate: noop, rotate: noop},
    box: noop, t: noop, P: "", V: "", K: ""
  });
  vm.runInContext(video, context);
  assert.equal(vm.runInContext("duration", context), count * 3000);
  assert.equal(buttons["#play"].textContent, "Play " + count * 3 + "s recap");
  for (let i = 0; i < count; i++) {
    for (const offset of [0, 1500, 2999]) {
      card = undefined;
      context.frame(3000 * i + offset);
      assert.equal(card, i);
    }
  }
}
