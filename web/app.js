const $ = (s) => document.querySelector(s),
  c = $("canvas"),
  g = c.getContext("2d"),
  K = "#141322",
  L = "#beff55",
  V = "#b8a2ff",
  P = "#ff9271",
  W = "#fff7e8";
const fmt = (n) => n.toLocaleString("en-US");
const total = r.Input + r.Output + r.CacheReads + r.CacheWrites;
const peak = (a) => a.indexOf(Math.max(...a));
const hour = peak(r.Hours);
const month =
  "January February March April May June July August September October November December".split(
    " ",
  )[peak(r.Months)];
const topAgent = Object.keys(r.Agents).sort(
  (a, b) => r.Agents[b] - r.Agents[a],
)[0];
$("h1").textContent = r.Year + " replay";
$("strong").textContent = r.Demo ? "Demo data" : "Local data";
let i = 0,
  start,
  alt;
function box(x, y, w, h, f) {
  g.fillStyle = f;
  g.fillRect(x, y, w, h);
}
function t(s, y, z, x = 38, f = K, m = false) {
  g.fillStyle = f;
  g.font = "bold " + z + "px " + (m ? "monospace" : "Arial");
  g.letterSpacing = m ? "0px" : -z * 0.055 + "px";
  g.fillText(s, x, y, 508 - x);
  alt.push(s);
}
function star(x, y, r, f) {
  for (let j = -4; j <= 4; j++) {
    let w = [5, 2, 1, 1, 1][Math.abs(j)];
    box(x - w * r, y + j * r, 2 * w * r, r, f);
  }
}
function cat(x, y, u, col) {
  let rows = [
    "  ##         ##  ",
    "  #o#       #o#  ",
    "  #oo#######oo#  ",
    "  #ooooooooooo#  ",
    " #ooooooooooooo# ",
    " #oo##ooooo##oo# ",
    " #oo##ooooo##oo# ",
    " #oooooo#oooooo# ",
    "  #ooooooooooo#  ",
    "   ###########  #",
    "   #ooooooooo#  #",
    "  #ooooooooooo###",
  ];
  rows.forEach((s, j) =>
    [...s].forEach((a, k) => {
      if (a != " ") box(x + k * u, y + j * u, u, u, a == "#" ? K : col);
    }),
  );
  box(x - u, y + 9 * u, 16 * u, 8 * u, K);
  box(x, y + 10 * u, 14 * u, 7 * u, V);
  box(x - 3 * u, y + 17 * u, 20 * u, u, K);
  t(">_", y + 15 * u, u * 4, x + 4.5 * u, K, true);
}
function drawActivity(progress) {
  const high = Math.max(1, ...r.Daily);
  const history = "#ffae6c";
  const low = "#a493ff";
  const mid = "#62e6db";
  const days = new Date(0);
  days.setUTCFullYear(r.Year, 0, 1);
  // Retain a high-contrast minimum for even a single token.
  for (let n = 0; days.getUTCFullYear() === r.Year; n++, days.setUTCDate(days.getUTCDate()+1)) {
    const x = 38 + Math.floor(n / 7) * 8.8;
    if (days.getUTCDate() === 1) {
      t("Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split(" ")[days.getUTCMonth()], 335, 14, x, W, true);
    }
    const v = r.Daily[n];
    const color = v > 0 ? (v >= high * 0.55 ? L : v >= high * 0.12 ? mid : low)
      : r.HistoryOnly[n] ? history : "#302f40";
    box(x, 346 + (n % 7) * 12, 7.4, 10, n < progress * 366 ? color : "#302f40");
  }
  const key = (x, color, label) => {
    box(x, 449, 12, 12, color);
    t(label, 461, 17, x + 19, W);
  };
  key(38, history, "History only");
  key(175, low, "Low");
  key(259, mid, "Medium");
  key(385, L, "High tokens");
  alt.push(r.ActiveDays + " days with tokens, " + r.HistoryDays + " history-only days");
}

function drawPodium(progress) {
  const ranks = r.Podium;
  const colors = ["#5220fa", "#e32d8d", "#21191a"];
  const centers = [[270], [355, 185], [270, 112, 428]][ranks.length - 1];
  const width = ranks.length === 1 ? 244 : 148;
  const compact = new Intl.NumberFormat("en-US", {
    notation: "compact", maximumFractionDigits: 1
  });
  function centered(text, x, y, size, color, maxWidth) {
    g.save();
    g.textAlign = "center";
    g.font = "bold " + size + "px Arial";
    g.letterSpacing = -size * 0.035 + "px";
    g.fillStyle = color;
    g.fillText(text, x, y, maxWidth);
    alt.push(text);
    g.restore();
  }
  function badge(x, y, model) {
    g.save();
    g.translate(x, y);
    g.shadowColor = "#30243b30";
    g.shadowBlur = 20;
    g.shadowOffsetY = 7;
    g.fillStyle = "#fffefa";
    g.beginPath();
    g.roundRect(-31, -31, 62, 62, 15);
    g.fill();
    g.shadowColor = "transparent";
    const claude = model.startsWith("claude");
    const deepseek = model.startsWith("deepseek");
    g.strokeStyle = claude ? "#e27649" : deepseek ? "#346af4" : K;
    g.lineWidth = claude ? 4 : 3;
    g.lineCap = "round";
    const petals = claude ? 12 : 6;
    for (let k = 0; k < petals; k++) {
      g.rotate((2 * Math.PI) / petals);
      g.beginPath();
      if (claude) {
        g.moveTo(0, 0);
        g.lineTo(k % 2 ? 18 : 21, 0);
      } else {
        g.ellipse(9, 0, 12, 7, Math.PI / 5, 0, 2 * Math.PI);
      }
      g.stroke();
    }
    g.restore();
  }
  t("WHO DID THE THINKING", 113, 17, 38, K, true);
  t("The model podium", 179, 56);
  ranks.forEach(({ Name, Tokens }, rank) => {
    const rise = ease(progress * 2 - (ranks.length - rank - 1) * 0.45);
    if (!rise) return;
    g.save();
    g.beginPath();
    g.rect(0, 180, 540, 367);
    g.clip();
    g.translate(0, (1 - rise) * 370);
    const x = centers[rank], y = 337 + rank * 60;
    badge(x, y - 100, Name);
    const family = name => name.replace(/-20[0-9]{6}$/, "");
    const unique = ranks.filter(m => family(m.Name) === family(Name)).length === 1;
    const label = (unique ? family(Name) : Name).replace(/^claude-(sonnet|haiku|opus)-(\d+)-(\d+)/, "Claude $1 $2.$3")
      .replace(/\b(sonnet|haiku|opus)\b/, word => word[0].toUpperCase()+word.slice(1))
      .replace(/^gpt-/, "GPT-");
    centered(label, x, y - 43, 17, K, 149);
    centered(compact.format(Tokens) + " tokens", x, y - 16, 16, K, 144);
    g.beginPath();
    g.roundRect(x - width / 2, y, width, 547 - y, [14, 14, 0, 0]);
    g.fillStyle = colors[rank];
    g.fill();
    centered(String(rank + 1), x, y + 71, 62, "#fff", width);
    g.restore();
  });
  const note = r.UnattributedTokens
    ? compact.format(r.UnattributedTokens) + " tokens without a recognized model excluded"
    : "Ranked by total tokens, including cache reads and writes";
  centered(note, 270, 583, 17, K, 464);
}

const names = [
  "Year in code",
  "Token count",
  "Coding habits",
  "Agent records",
  "Developer type",
  r.Year + 1 + (r.Savings ? " savings" : " resolution"),
];
if (r.Podium?.length) names.splice(2, 0, "Model podium");
names.forEach((n, j) => {
  let b = document.createElement("button");
  b.innerHTML = "0" + (j + 1) + " <span>　" + n + "</span>";
  b.ariaLabel = n;
  b.onclick = () => draw(j);
  $("nav").append(b);
});
function ease(x) {
  return 1 - (1 - Math.min(1, Math.max(0, x))) ** 3;
}
function draw(j, phase = null) {
  const progress = phase === null ? 1 : Math.min(1, phase * 1.65);
  const rise = ease(progress);
  const lift = phase === null ? 0 : 75 * (1-rise) + 6 * Math.sin(phase*10);

  i = (j + names.length) % names.length;
  const card = r.Podium?.length && i >= 2 ? (i === 2 ? "podium" : i - 1) : i;
  alt = [];
  document
    .querySelectorAll("nav button")
    .forEach((b, k) => b.setAttribute("aria-current", k == i));
  g.setTransform(2, 0, 0, 2, 0, 0);
  let bg = card === "podium" ? "#d7ed70" : [L, W, K, P, V, L][card],
    ink = card == 2 ? W : K;
  box(0, 0, 540, 675, bg);
  t(">_ AGENT WRAPPED" + (r.Demo ? "  /  DEMO" : ""), 48, 17, 38, ink, true);
  t(String(r.Year), 48, 17, 459, ink, true);
  for (let y of [68, 608]) box(38, y, 464, 2, ink);
  t("npx @agent-wrapped/cli",
    636, 21, 38, ink, true);
  t("0" + (i + 1) + " / 0" + names.length, 636, 15, 438, ink, true);
  t(r.Coverage, 660, 16, 38, ink);
  function row(y, a, b) {
    box(38, y - 34, 464, 1, K);
    t(a, y, 19);
    let z = 23;
    g.font = "bold 23px Arial";
    g.letterSpacing = "-1.265px";
    t(b, y, z, Math.max(270, 500 - g.measureText(b).width));
  }
  g.save();
  g.beginPath();
  g.rect(0, 70, 540, 537);
  g.clip();
  if (phase !== null) g.translate(0, 38 * (1 - ease(phase * 5)));
  switch (card) {
    case "podium":
      drawPodium(progress);
      break;
    case 0:
      t("My year in", 150, 74);
      t("AI coding", 230, 89);
      for (let [x, y, r] of [
        [72, 345, 4],
        [425, 277, 3],
        [462, 398, 5],
        [123, 262, 2],
        [103, 465, 3],
        [407, 469, 2],
      ])
        star(x, y, r, K);
      cat(180, 265+lift, 12, W);
      t(
        fmt(r.Sessions) +
          (r.Sessions === 1 ? " session later…" : " sessions later…"),
        541,
        36,
      );
      t("I still type “please” in the terminal.", 579, 24);
      break;
    case 1:
      t(total >= 1e9 ? "Finally, I’m in the" : "My agents had", 137, 49);
      t(total >= 1e9 ? "billionaire club." : "a lot to say.", 194, 52);
      box(38, 233, 464, 200, K);
      t(progress === 1 ? r.TotalLabel : counter.format(total * rise), 334, 71, 55, L);
      t("TOKENS CONSUMED", 392, 19, 59, W, true);
      for (let x = 38; x < 500; x += 16) box(x, 432, 8, 7, K);
      t(r.Cost ? "$" + fmt(r.Cost) : r.OutputLabel, 533, 80);
      t(
        r.Cost ? "Estimated API cost for the same usage" : "Output tokens",
        576,
        22,
      );
      break;
    case 2:
      t((hour % 12 || 12) + (hour < 12 ? " AM" : " PM"), 201, 102, 32, L);
      box(423, 103, 63, 70, V);
      box(411, 115, 87, 46, V);
      box(441, 92, 60, 54, K);
      star(391, 176, 3, W);
      star(366, 111, 2, W);
      t("My busiest hour.", 252, 37, 38, W);
      t(
        hour < 6 || hour >= 22
          ? "Apparently, I work the night shift."
          : "My calendar calls this focus time.",
        291,
        24,
        38,
        V,
      );
      drawActivity(progress);
      t(month, 543, 56, 38, L);
      t("Busiest month by token volume", 579, 23, 38, W);
      break;
    case 3:
      const count = r.MaxEvents;
      t(r.Demo ? "“One more try.”" : "One session.", 149, 66);
      t(fmt(Math.round(count * rise)), 337, Math.min(218, 438 / fmt(count).length), 27);
      const blocks = Math.min(count, 48);
      for (let n = 0; n < Math.floor(blocks * rise); n++)
        box(
          303 + (n % 8) * 25,
          195 + Math.floor(n / 8) * 25,
          18,
          18,
          n === blocks - 1 ? W : K,
        );
      t(
        r.Demo
          ? "Iterations in my longest agent loop"
          : "Usage events in my busiest session",
        386,
        26,
      );
      row(
        444,
        "Longest session",
        Math.floor(r.LongestMinutes / 60) +
          "h " +
          (r.LongestMinutes % 60) +
          "m",
      );
      if (r.Demo) {
        row(490, "Costliest session", "$178");
      } else {
        row(490, "Most tokens in a session", r.MaxSessionLabel);
      }
      row(536, "Recorded tool calls", fmt(r.ToolCalls));
      row(582, "Most-used tool", r.MostUsedToolCount
        ? r.MostUsedTool + " × " + fmt(r.MostUsedToolCount)
        : "Unavailable");
      break;
    case 4:
      const captions = {
        "Midnight Operator": ["My bedtime is", "“after this build.”"],
        "Weekend Warrior": ["Saturday plans?", "Ship something."],
        "Token Billionaire": ["A billion tokens.", "Still no yacht."],
        "Tab Collector": ["One more tab", "should do it."],
        "Marathon Coder": ["Five more minutes.", "Six hours ago."],
        "Consistency Machine": ["Same time", "tomorrow."],
        "Cache Whisperer": ["I’ve said this", "before."],
        "Early Bird": ["First commit.", "Then coffee."],
        "Sprint Specialist": ["A whole season", "in one sprint."],
        "AI Polygamist": ["My other agent", "knows about us."],
        "Corporate Coder": ["Even my bots", "clock out."],
        "Context Hoarder": ["Here’s the repo.", "Move that button."],
        "Output Factory": ["I ask for a line.", "I get a novel."],
        "Serial Starter": ["New folder.", "New me."],
        "Deep Diver": ["Headphones on.", "World off."],
        "December Convert": ["Late to the party.", "Brought a laptop."],
        Explorer: ["Just looking.", "For now."],
      };
      const [first, second] = r.Name.split(" ");
      const [line, punch] = captions[r.Name];
      const a = second ? "The " + first : "The Code",
        b = second || first;
      t("MY DEVELOPER TYPE", 112, 17, 38, K, true);
      t(a, 181, 65);
      t(b, 251, Math.min(72, 500 / b.length));
      cat(344, 202+lift, 9, L);
      star(472, 175, 3, K);

      g.font = "bold 24px Arial";
      g.letterSpacing = "-1px";
      const captionSize = Math.min(
        24,
        (24 * 285) /
          Math.max(g.measureText(line).width, g.measureText(punch).width),
      );
      t(line, 319, captionSize);
      t(punch, 351, captionSize);
      t(r.Why, 441, 25);
      row(
        511,
        r.Traits?.[0] ? "Also" : "Top agent by tokens",
        r.Traits?.[0] || topAgent,
      );
      row(
        570,
        r.Traits?.[1] ? "Also" : "Active days",
        r.Traits?.[1] || fmt(r.ActiveDays + r.HistoryDays),
      );
      break;
    case 5:
      t("My " + (r.Year + 1) + " resolution", 143, 48);
      if (r.Savings) {
        t("Spend less on", 205, 51);
        t("“try again.”", 263, 56);
        box(38, 300, 464, 175, K);
        t("$" + fmt(r.Savings), 415, 112, 54, L);
        star(449, 344, 4, W);
        t("Potential annual savings", 520, 34);
        t(
          "About " +
            Math.round((100 * r.Savings) / r.Cost) +
            "% of my estimated API cost.",
          561,
          23,
        );
      } else {
        t("Make every", 205, 51);
        t("token count.", 263, 56);
        box(38, 300, 464, 175, K);
        t(r.AverageLabel, 415, 96, 54, L);
        t("Tokens per session this year", 520, 32);
        t("Next year, shorter prompts. Probably.", 561, 23);
      }
      break;
  }
  g.restore();
  c.ariaLabel = alt.join(". ");
}
$("#prev").onclick = () => draw(i - 1);
$("#next").onclick = () => draw(i + 1);
onkeydown = (e) => {
  if (playing) return;
  if (e.key == "ArrowLeft") draw(i - 1);
  if (e.key == "ArrowRight") draw(i + 1);
};
c.onpointerdown = (e) => {
  start = e.clientX;
  c.setPointerCapture(e.pointerId);
};
c.onpointerup = (e) => {
  if (playing) return;
  let dx = start - e.clientX;
  if (Math.abs(dx) > 35) draw(i + Math.sign(dx));
};
$("#save").onclick = () => {
  let a = document.createElement("a");
  a.download = "Agent-Wrapped-" + r.Year + "-0" + (i + 1) + ".png";
  a.href = c.toDataURL();
  a.click();
};
draw(0);

// Print one portrait page per card, then restore the selected chapter.
$("#print").onclick = () => window.print();
window.onbeforeprint = () => {
  if (playing) stopMovie(true);
  const selected = i;
  const pages = $("#pages");
  pages.replaceChildren();
  names.forEach((_, index) => {
    draw(index);
    const copy = c.cloneNode(false);
    copy.getContext("2d").drawImage(c, 0, 0);
    pages.append(copy);
  });
  draw(selected);
};
window.onafterprint = () => $("#pages").replaceChildren();
