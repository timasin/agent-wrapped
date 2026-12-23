"""Bundle the coding edition's UI, canvas primitives and recorder into the chat skill."""
import sys
from pathlib import Path

root = Path(__file__).resolve().parents[1]
web = root / "web"
app = (web / "app.js").read_text()
shared = (app[:app.index("const copyStyle")] +
          app[app.index("let i = 0,"):app.index("function drawPodium")])
shared = (shared.replace('r.HistoryOnly[n]', 'false')
          .replace('key(38, history, "History only");', 'key(38, "#302f40", "No data");')
          .replace('High tokens', 'High volume')
          .replace(' + " days with tokens, " + r.HistoryDays + " history-only days"', ' + " active days"'))
player = (root / "scripts/chat-player.js").read_text()
controls = app[app.index('$("#prev").onclick'):]
movie = (web / "video.js").read_text().replace("npx @agent-wrapped/cli", "github.com/timasin/agent-wrapped")
movie = movie.replace('"That was my "+r.Year+"."', 'r.Year==="AI"?"That was my year.":"That was my "+r.Year+"."')
html = (web / "index.html").read_text()
for key, value in {"styles.css": (web / "styles.css").read_text(), "data": "/*DATA*/",
                   "personas.js": shared, "app.js": player + controls, "video.js": movie}.items():
    html = html.replace("@@" + key + "@@", value)
target = root / "skills/agent-wrapped/scripts/cards.html"
if "--check" in sys.argv:
    if target.read_text() != html:
        sys.exit("Rebuild the skill player and ZIP")
else:
    target.write_text(html)
