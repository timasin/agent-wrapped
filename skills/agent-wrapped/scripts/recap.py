"""Generate privacy-conscious Wrapped cards from chat exports. Python 3.9+."""
import argparse
import json
import re
from collections import Counter
from datetime import datetime, timezone
from pathlib import Path
from zoneinfo import ZoneInfo, ZoneInfoNotFoundError

PATTERNS = [
    ("Wordsmith", r"\b(write|rewrite|draft|edit|polish|translate|email|caption)\b"),
    ("Planner", r"\b(plan|schedule|itinerary|organize|checklist|roadmap)\b"),
    ("Decision maker", r"\b(compare|versus|vs|choose|should|better|pros and cons)\b"),
    ("Curious mind", r"\b(why|explain|teach|understand|learn|how does)\b"),
    ("Maker", r"\b(build|create|design|generate|implement|debug)\b"),
]


def messages(chat):
    if isinstance(chat.get("mapping"), dict):
        nodes = chat["mapping"]
        key = chat.get("current_node")
        chain = []
        seen = set()
        if key:
            while key:
                if key in seen or key not in nodes:
                    raise ValueError("Incomplete conversation branch")
                seen.add(key)
                chain.append(nodes[key])
                key = nodes[key].get("parent")
        else:
            chain = nodes.values()
        for node in chain:
            m = node.get("message") or {}
            if (m.get("author", {}).get("role") != "user"
                    or (m.get("metadata") or {}).get("is_visually_hidden_from_conversation")):
                continue
            parts = (m.get("content") or {}).get("parts", [])
            yield "ChatGPT", m.get("id") or node.get("id"), m.get("create_time"), " ".join(
                p for p in parts if isinstance(p, str))
    elif isinstance(chat.get("chat_messages"), list):
        for m in chat["chat_messages"]:
            if m.get("sender") == "human":
                body = m.get("text") or " ".join(
                    p.get("text", "") for p in m.get("content", [])
                    if isinstance(p, dict) and p.get("type") == "text")
                yield "Claude", m.get("uuid"), m.get("created_at"), body
    else:
        raise ValueError("Use ChatGPT or Claude conversation JSON files")


def timestamp(value, zone):
    if isinstance(value, (float, int)):
        return datetime.fromtimestamp(value, zone)
    dt = datetime.fromisoformat(str(value).replace("Z", "+00:00"))
    return dt.astimezone(zone) if dt.tzinfo else dt.replace(tzinfo=timezone.utc).astimezone(zone)


def summarize(files, year, zone):
    days, hours, sources, themes, threads = (Counter() for _ in range(5))
    seen = set()
    skipped = 0
    for index, file in enumerate(files):
        chats = json.loads(Path(file).read_text(encoding="utf-8-sig"))
        if isinstance(chats, dict):
            chats = chats.get("conversations", [chats])
        for number, chat in enumerate(chats):
            cid = chat.get("uuid") or chat.get("id") or chat.get("conversation_id") or (index, number)
            for i, (src, mid, stamp, body) in enumerate(messages(chat)):
                key = (src, cid, mid or i)
                if key in seen:
                    continue
                seen.add(key)
                try:
                    dt = timestamp(stamp, zone)
                except (ValueError, TypeError, OSError, OverflowError):
                    skipped += 1
                    continue
                if dt.year != year:
                    continue
                days[dt.date()] += 1
                hours[dt.hour] += 1
                sources[src] += 1
                threads[src, cid] += 1
                for title, pattern in PATTERNS:
                    if re.search(pattern, body, re.I):
                        themes[title] += 1
    if not days:
        raise ValueError("No dated user messages in the selected year")
    kind, hits = themes.most_common(1)[0] if themes else ("", 0)
    if hits < 3:
        kind, hits = ("Deep diver" if max(threads.values()) >= 10 else "Explorer"), 0
    months = Counter()
    for day, count in days.items():
        months[day.month] += count
    daily = [0] * 366
    for day, count in days.items():
        daily[day.timetuple().tm_yday - 1] = count
    return dict(daily=daily, themes=themes.most_common(3), year=year, zone=str(zone), sources=dict(sources), chats=len(threads),
                prompts=sum(days.values()), days=len(days), longest=max(threads.values()),
                peak_hour=min(hours, key=lambda h: (-hours[h], h)),
                month=min(months, key=lambda m: (-months[m], m)),
                persona=kind, matches=hits, skipped=skipped)


def cards(s):
    import calendar
    hour = s["peak_hour"]
    reason = (f'{s["matches"]:,} prompts matched this style by keyword.' if s["matches"]
              else f'{s["longest"]:,} messages in my longest thread.')
    goal = {
        "Wordsmith": ("Hit send.", "Give my first draft a fighting chance."),
        "Planner": ("Go off script.", "Leave room on the itinerary for a wrong turn."),
        "Decision maker": ("Pick one.", "Close the comparison table before adding option four."),
        "Curious mind": ("Teach it back.", "Explain one rabbit hole to a friend."),
        "Maker": ("Ship the thing.", "Take a small idea all the way to done."),
        "Deep diver": ("Come up for air.", "Turn my longest thread into one small experiment."),
        "Explorer": ("Stay curious.", "Ask a question outside my usual orbit."),
    }[s["persona"]]
    return [
        ["My messages", f'{s["prompts"]:,}', 'Across one conversation.' if s['chats']==1 else f'Across {s["chats"]:,} conversations.'],
        ["Prompt podium", "My prompt mix", "English keyword matches. A message can match several."],
        ["My rhythm", f'{hour % 12 or 12} {"PM" if hour >= 12 else "AM"}', calendar.month_name[s["month"]]],
        ["Chat records", f'{s["longest"]:,}', "My messages in one conversation."],
        ["My chat personality", s["persona"], reason],
        [f'My {s["year"] + 1} resolution', *goal],
    ]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("files", nargs="*")
    parser.add_argument("--year", type=int)
    parser.add_argument("--zone", default="UTC")
    parser.add_argument("--highlights", help="JSON array of 3 to 5 [label, headline, line] cards")
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    if args.year is not None and not 1 <= args.year <= 9999:
        parser.error("Choose a calendar year")
    report = dict(Year=args.year or "AI")
    if args.highlights:
        if args.files:
            parser.error("Choose highlights or exports")
        deck = json.loads(Path(args.highlights).read_text(encoding="utf-8"))
        if not isinstance(deck, list) or not 3 <= len(deck) <= 5 or not all(
                isinstance(row, list) and len(row) == 3 and all(isinstance(v, str) and
                0 < len(v) <= limit for v, limit in zip(row, (30, 32, 90))) for row in deck):
            parser.error("Use 3–5 cards with text lengths up to 30, 32 and 90")
        coverage = "Highlights from selected chats"
    else:
        if not args.files or not args.year:
            parser.error("Supply a year and conversation files")
        s = summarize(args.files, args.year, ZoneInfo(args.zone))
        print(json.dumps({k:v for k,v in s.items() if k != "daily"}))
        report.update(Daily=s["daily"], ActiveDays=s["days"], Themes=s["themes"],
                      Chats=s["chats"], Prompts=s["prompts"], Longest=s["longest"], Sources=s["sources"], Persona=s["persona"])
        deck = cards(s)
        coverage = f'{args.year}  /  {" + ".join(sorted(s["sources"]))}  /  Export sample'
    template = Path(__file__).with_name("cards.html").read_text(encoding="utf-8")
    payload = json.dumps(dict(report, Coverage=coverage, Deck=deck)).replace("<", r"\u003c")
    with open(args.out, "x", encoding="utf-8") as out:
        out.write(template.replace("/*DATA*/", payload))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, TypeError, OSError, KeyError, AttributeError, ZoneInfoNotFoundError):
        raise SystemExit("Check the year, time zone, conversation JSON format and unused output path.") from None
