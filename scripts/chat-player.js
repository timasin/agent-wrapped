// Report strings are drawn on canvas or assigned to textContent, never parsed as HTML.
const measured = Boolean(r.Daily);
const names = ["Year in AI", ...r.Deck.map(row => row[0])];
const stickers = {
  Wordsmith:[3,7,14,28,56,112,96], Planner:[34,127,65,127,69,75,81],
  Maker:[8,28,62,127,28,28,28], "Curious mind":[62,99,3,14,8,0,8],
  "Decision maker":[8,28,42,8,42,73,8], "Deep diver":[8,8,8,73,42,28,8],
  Explorer:[28,34,73,85,73,34,28]
};
const copyStyle = {pixels: stickers[r.Persona] || [127,65,93,65,127,24,16]};
$("h1").textContent = r.Year + " replay";
$("strong").textContent = r.Coverage;
names.forEach((name, j) => {
  const b = document.createElement("button"), label = document.createElement("span");
  label.textContent = "　" + name;
  b.textContent = "0" + (j+1);
  b.append(label);
  b.ariaLabel = name;
  b.onclick = () => draw(j);
  $("nav").append(b);
});
function ease(x) {
  return 1 - (1 - Math.min(1, Math.max(0, x))) ** 3;
}
function lines(value, y, size, color=K, max=3) {
  // Shrink multi-line copy before wrapping. Canvas constrains a single long word.
  let rows;
  do {
    rows = [""];
    g.font = "bold "+size+"px Arial";
    g.letterSpacing = "0px";
    for (const word of value.trim().split(/\s+/)) {
      let last = rows.length-1, next = (rows[last]+" "+word).trim();
      if (rows[last] && g.measureText(next).width>460) rows.push(word);
      else rows[last] = next;
    }
    if (rows.length<=max) break;
    size -= 2;
  } while (size>10);
  rows.forEach((row,j)=>t(row,y+j*size*1.08,size,38,color));
}
function podium(rise) {
  t("WHAT I ASKED FOR",116,17,38,K,true);
  t("My prompt mix",184,56);
  const items = r.Themes;
  const order = items.length===3 ? [1,0,2] : items.map((_,k)=>k);
  if (!items.length) {
    cat(201,254,9,W);
    t("No matching English keywords.",512,30);
  }
  order.forEach((rank,j)=>{
    const [theme,hits]=items[rank], width=464/items.length, x=38+j*width;
    const h=(248-60*rank)*rise, y=532-h;
    box(x,y,width-6,h,["#5120ff","#df2d90",K][rank]);
    t(theme,y-46,Math.min(21,210/theme.length),x+4);
    t(fmt(hits)+" hits",y-18,17,x+5);
    if(h>62) t(String(rank+1),y+53,48,x+width/2-16,W);
  });
  t(r.Deck[1][2],578,18);
}
function draw(j,phase=null) {
  i=(j+names.length)%names.length;
  alt=[];
  document.querySelectorAll("nav button").forEach((b,k)=>b.setAttribute("aria-current",k===i));
  g.setTransform(2,0,0,2,0,0);
  const rise=phase===null?1:ease(phase*1.65), lift=phase===null?0:60*(1-rise)+5*Math.sin(phase*10);
  const bg=measured?[L,W,"#d7ed70",K,P,V,L][i]:(r.Peak?[L,W,K,P,W,V,L]:[L,W,K,P,V,L])[i];
  const ink=bg===K?W:K;
  box(0,0,540,675,bg);
  t(">_ AGENT WRAPPED",48,17,38,ink,true);
  t(String(r.Year),48,17,459,ink,true);
  for(const y of [68,608])box(38,y,464,2,ink);
  t("github.com/timasin/agent-wrapped",636,17,38,ink,true);
  t("0"+(i+1)+" / 0"+names.length,636,15,438,ink,true);
  t(r.Coverage,660,16,38,ink);
  const [label,title,line]=r.Deck[i-1]||[];
  if(!i){
    t("My year in",153,74);t("AI chats",228,79);
    cat(185,268+lift,11,W);star(86,333,4,K);star(456,420,3,K);
    t(measured?fmt(r.Chats)+(r.Chats===1?" conversation later…":" conversations later…"):"One quick question…",545,37);
    t(measured?Object.keys(r.Sources).join(" + "):"And then a few follow-ups.",580,23);
  }else if(!measured && r.Peak && i===2){
    t("MY CHAT RHYTHM",120,18,38,W,true);
    t(title,209,59,38,L);
    t(r.Peak,326,92,38,W);
    t(r.TimingSource,369,23,38,V,true);
    star(437,418+lift,4,L);star(364,439,2,V);
    lines(line,494,31,W);
  }else if(!measured && i < names.length-2){
    t(label.toUpperCase(),117,18,38,ink,true);
    if(i===2){
      star(440,183+lift,4,L);star(364,221,2,V);
      t("…",218,86,38,L);
      lines(title,302,59,L,2);
      lines(line,451,32,W);
    }else{
      box(38,164+lift,464,187,K);
      box(80,348+lift,32,28,K);
      g.save();g.translate(19,0);g.scale(.92,1);
      lines(title,243+lift,52,i===1?L:W,2);
      g.restore();
      lines(line,454,32);
    }
  }else if(measured && i===2){
    podium(rise);
  }else if(measured && i===3){
    t(title,146,56,38,L);
    t(r.Peak+" · "+r.TimingSource,211,38,38,W);
    lines(r.TimeCaption,259,23,V,2);
    drawActivity(rise);
    t(line,542,54,38,L);t("My busiest month",579,24,38,W);
  }else if(measured && (i===1 || i===4)){
    t(label.toUpperCase(),121,18,38,K,true);
    t(i===1?"I sent…":"One thread.",200,59);
    box(38,244,464,161,K);t(fmt(Math.round((i===1?r.Prompts:r.Longest)*rise)),366,102,54,L);
    t(((i===1?r.Prompts:r.Longest)===1?"message":"messages")+(i===1?"":" from me"),462,41);
    t(i===1?line:"Apparently I had follow-ups.",509,29);
    t(fmt(r.ActiveDays)+(r.ActiveDays===1?" active day":" active days"),576,23,38,K,true);
  }else{
    t(label.toUpperCase(),117,18,38,ink,true);
    lines(title,183,56,ink,2);
    cat(205,271+lift,8,ink===W?L:W);
    star(117,321,4,ink);star(428,398,3,ink);
    lines(line,489,30,ink);
  }
  c.ariaLabel=alt.join(". ");
}
