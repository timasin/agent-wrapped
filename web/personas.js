// Seven rows of seven pixels, one resolution and five two-line captions per type.
const personalities = {
  "Midnight Operator": {
    pixels:[14,28,56,56,57,31,14], goal:"Meet my pillow/before midnight.",
    jokes:["My bedtime is/“after this build.”","One more test./Then sunrise.","My rubber duck/is asleep.","Dark mode./Darker window.","Tomorrow started/three fixes ago."]
  },
  "Weekend Warrior": {
    pixels:[34,127,65,127,69,75,127], goal:"Keep Sunday/for brunch.",
    jokes:["Saturday plans?/Ship something.","My side project/works weekends.","Sunday scaries?/Merge conflicts.","Out of office./Still in Vim.","My hobby has/a backlog."]
  },
  "Early Bird": {
    pixels:[8,42,28,62,28,42,8], goal:"Have breakfast/before the build.",
    jokes:["First commit./Then coffee.","My alarm clock/runs tests.","The sun was/late again.","My kettle is/still compiling.","I beat the standup/to the bug."]
  },
  "Corporate Coder": {
    pixels:[28,20,127,65,127,73,127], goal:"Book a meeting/with my code.",
    jokes:["Even my bots/clock out.","My code has/office hours.","Lunch break./Build break.","I found a gap/between meetings.","My agent wants/a calendar invite."]
  },
  "Sprint Specialist": {
    pixels:[6,12,24,63,6,12,24], goal:"Leave some work/for next month.",
    jokes:["A whole season/in one sprint.","I found the turbo/button.","My deadline/had a deadline.","My commits/travel in packs.","That quiet spell?/Loading screen."]
  },
  "December Convert": {
    pixels:[8,28,8,62,28,127,8], goal:"Start before/the holidays.",
    jokes:["December brought/a laptop.","My logs begin/with winter.","My gift list/was a backlog.","All I got was/a green build.","The year’s finale/had a terminal."]
  },
  "AI Polygamist": {
    pixels:[54,127,127,62,28,8,0], goal:"Let both agents/compare notes.",
    jokes:["My other agent/knows about us.","One ticket./Two opinions.","Both agents say/they fixed it.","I got a second/first draft.","My bots need/a group chat."]
  },
  "Cache Whisperer": {
    pixels:[62,65,62,65,62,65,62], goal:"Remember where/I put my keys.",
    jokes:["I’ve said this/before.","My prompts/have déjà vu.","My context/has a memory.","We’ve cached/this conversation.","My favourite key?/Replay."]
  },
  "Context Hoarder": {
    pixels:[48,72,127,65,65,65,127], goal:"Send a snippet/for a change.",
    jokes:["Here’s the repo./Move that button.","A little context./Volume one.","My short version/has chapters.","The appendix/has an appendix.","One more file./For context."]
  },
  "Output Factory": {
    pixels:[126,66,90,66,90,66,126], goal:"Ask for the/short version.",
    jokes:["I ask for a line./I get a novel.","My agent writes/in trilogies.","The summary/needs a summary.","My scroll wheel/wants a raise.","Two words in./A sequel out."]
  },
  "Tab Collector": {
    pixels:[15,9,57,41,121,72,120], goal:"Close one tab/on purpose.",
    jokes:["One more tab/should do it.","My tabs have/tabs.","Every window/is a new idea.","I can quit/any tab now.","I know it’s open/somewhere."]
  },
  "Deep Diver": {
    pixels:[62,65,119,85,119,8,28], goal:"Surface for air/between builds.",
    jokes:["Headphones on./World off.","One rabbit hole./No map.","My coffee went/cold again.","I came up for air/at line 900.","I found the bug’s/family tree."]
  },
  "Token Billionaire": {
    pixels:[73,107,127,62,62,0,62], goal:"Find a bank/that takes tokens.",
    jokes:["A billion tokens./Still no yacht.","My balance is/in tokens.","My portfolio?/Mostly context.","I’m rich in/decimal places.","I asked for change./Got more tokens."]
  },
  "Marathon Coder": {
    pixels:[62,34,20,8,20,42,62], goal:"Stand up before/the next test.",
    jokes:["Five more minutes./Six hours ago.","My chair knows/too much.","I ran a marathon./Seated.","My stopwatch/needs a break.","The build ended./I kept going."]
  },
  "Consistency Machine": {
    pixels:[8,42,119,93,119,42,8], goal:"Schedule a day/off the grid.",
    jokes:["Same time/tomorrow.","My streak has/a routine.","Even my keyboard/knows the drill.","My calendar/is mostly green.","Back again./Same terminal."]
  },
  "Serial Starter": {
    pixels:[8,8,8,127,8,8,8], goal:"Finish one thing/before starting two.",
    jokes:["New folder./New me.","Every idea gets/a fresh terminal.","Another day./Another README.","I collect/first commits.","I named it/final-final-v2."]
  },
  "Terminal Pilot": {
    pixels:[32,16,8,16,32,0,15], goal:"Save that command/as an alias.",
    jokes:["My mouse/is on leave.","I live at/the prompt.","My flight plan?/Up arrow twice.","My other shell/is a terminal.","Enter is my/launch button."]
  },
  "Code Detective": {
    pixels:[56,68,68,68,58,5,3], goal:"Write down/where I found it.",
    jokes:["The plot thickens/in utils.","I followed/the imports.","Every file/is a suspect.","The clues were/in the logs.","One more look/at the evidence."]
  },
  "Patch Artist": {
    pixels:[3,7,14,28,56,112,96], goal:"Keep the diff/to one screen.",
    jokes:["Just a touch-up./Forty lines later.","My canvas/is a diff.","One last edit./For real.","Green and red./My palette.","A little patch/of perfection."]
  },
  "Agent Conductor": {
    pixels:[3,5,9,17,34,68,56], goal:"Give the bots/a lunch break.",
    jokes:["My team fits/in a terminal.","I delegated/the delegation.","My standup/is a log file.","Everyone has/a task now.","My agents want/a team outing."]
  },
  Explorer: {
    pixels:[8,28,42,73,42,28,8], goal:"Follow one idea/all the way.",
    jokes:["Just looking./For now.","A new trail./A blinking cursor.","No map./Just a prompt.","I came here/to try one thing.","Let’s see/what this does."]
  }
};

// Use only report aggregates. Replaying a video never rerolls the text.
function selectCopy(report) {
  const style = personalities[report.Name] || personalities.Explorer;
  const seed = [report.Year,report.Name,report.Sessions,report.Events,report.ActiveDays,
    report.HistoryDays,report.MostUsedTool,report.ToolCalls,report.Input,report.Output,
    report.CacheReads,report.CacheWrites,report.PeakDay,report.Hours,report.Months,
    Object.keys(report.Models || {}).sort()].join("|");
  function pick(key, values) {
    let n=0;
    for (const ch of key + seed) n=(Math.imul(n,31)+ch.charCodeAt(0))>>>0;
    return values[n % values.length];
  }
  return {
    ...style,
    caption:pick("persona",style.jokes).split("/"),
    intro:pick("intro",["I still type “please” in the terminal.","It started with a quick question.","My rubber duck learned to type.","Somehow, it’s still compiling.","I said “one more fix” a lot."]),
    tokenTitle:pick("tokens",["My agents had/a lot to say.","That was quite/a conversation.","I kept the/terminal talking.","All that for/a quick fix.","My year in/tiny pieces."]).split("/"),
    records:pick("records",["One session.","All in one go.","One sitting?","My busiest run.","One long chat."]),
    daytime:pick("day",["My calendar calls this focus time.","The bugs kept office hours.","Prime time for one more fix."]),
    nighttime:pick("night",["Apparently, I work the night shift.","The bugs were up late too.","My keyboard missed bedtime."])
  };
}
