// The same timeline renders previews and recordings without a server.
const play = $("#play"), video = $("#video"), statusLine = $("#status");
const counter = new Intl.NumberFormat("en-US", {notation:"compact",maximumFractionDigits:2});
const duration = 15000;
const formats = ["video/mp4;codecs=avc1.420028", "video/webm;codecs=vp8", "video/webm"];
const supported = formats.filter(type => c.captureStream && window.MediaRecorder?.isTypeSupported?.(type));
let playing = null;
video.disabled = !supported.length;
if (video.disabled) statusLine.textContent = "Recording unavailable in this browser. Preview and PNG still work.";

function confetti(p) {
  for (let k=0;k<44;k++) {
    const x = (k*137+35*Math.sin(k+p*6)+540)%540;
    const y = ((k*93+p*570)%605);
    if (y<75 || y>585 || (x>30 && x<510)) continue;
    g.save();
    g.translate(x,y);
    g.rotate(k+p*9);
    box(-3,-6,6,12,[P,V,"#f03789","#6543fc"][k%4]);
    g.restore();
  }
}

function frame(ms) {
  // Reserve the closing two seconds for the invitation.
  const length = 13000 / names.length;
  const index = Math.floor(ms / length);
  const phase = (ms % length) / length;
  if (ms < 13000) {
    draw(Math.min(index,names.length-1),phase);
    if (index===1 || index===names.length-2) confetti(phase);
    // Brief wipe into each new chapter.
    if (index && phase < .09) box(0,70,540*(1-ease(phase/.09)),537,K);
  } else {
    alt = [];
    const p = (ms-13000)/2000;
    box(0,0,540,675,L);
    t(">_ AGENT WRAPPED"+(r.Demo?"  /  DEMO":""),48,17,38,K,true);
    box(38,68,464,2,K);
    t("That was my "+r.Year+".",155,48);
    t("What’s yours?",230,68);
    cat(198,267+25*(1-ease(p*4))+6*Math.sin(p*9),10,W);
    star(100,338,4,K);
    star(440,389,3,K);
    box(38,506,464,80,K);
    t("npx @agent-wrapped/cli",557,30,65,L,true);
    box(38,608,464,2,K);
    t(r.Coverage,650,16);
    confetti(p);
  }
  box(0,0,540*ms/duration,5,"#f03789");
}

function finish(job, message) {
  if (job.stream) job.stream.getTracks().forEach(track=>track.stop());
  if (playing!==job) return;
  playing=null;
  document.querySelectorAll("button").forEach(b=>b.disabled=false);
  video.disabled=!supported.length;
  play.textContent="Replay 15s";
  statusLine.textContent=message;
  draw(job.selected);
}

function stopMovie(cancelled=false) {
  const job=playing;
  if (!job) return;
  cancelAnimationFrame(job.id);
  job.cancelled=cancelled;
  if (job.recorder?.state==="recording") job.recorder.stop();
  if (cancelled || !job.recorder) finish(job,cancelled?"Stopped.":"");
}

function startMovie(record) {
  if (playing) return;
  const job={selected:i};
  playing=job;
  document.querySelectorAll("button").forEach(b=>b.disabled=b!==play);
  play.textContent=record?"Cancel":"Stop";
  statusLine.textContent=record?"Recording locally. Keep this tab visible.":"Playing recap";
  try {
    frame(0);
    if (record) {
      job.stream=c.captureStream(30);
      const chunks=[];
      for (const mimeType of supported) {
        try {
          job.recorder=new MediaRecorder(job.stream,{mimeType,videoBitsPerSecond:6000000});
          job.recorder.start();
          break;
        } catch { job.recorder=null; }
      }
      const recorder=job.recorder;
      if (!recorder) throw Error("No recorder");
      recorder.ondataavailable=e=>{if(e.data.size) chunks.push(e.data)};
      recorder.onerror=()=>{cancelAnimationFrame(job.id);finish(job,"Video recording failed. Try another browser.")};
      recorder.onstop=()=>{
        if (job.cancelled || playing!==job) return;
        if (!chunks.length) return finish(job,"No video captured. Try another browser.");
        const ext=recorder.mimeType.includes("mp4")?"mp4":"webm";
        const a=document.createElement("a");
        a.href=URL.createObjectURL(new Blob(chunks,{type:recorder.mimeType}));
        a.download="Agent-Wrapped-"+r.Year+"."+ext;
        a.click();
        setTimeout(()=>URL.revokeObjectURL(a.href),60000);
        finish(job,"Video ready · "+ext.toUpperCase());
      };
    }
    const start=performance.now();
    function tick(now) {
      if (playing!==job) return;
      const elapsed=Math.max(0,now-start);
      if (elapsed>=duration) return stopMovie();
      frame(elapsed);
      if (record) play.textContent="Cancel · "+Math.ceil((duration-elapsed)/1000)+"s";
      job.id=requestAnimationFrame(tick);
    }
    job.id=requestAnimationFrame(tick);
  } catch {
    finish(job,"Video unavailable. Try another browser.");
  }
}
play.onclick=()=>playing?stopMovie(true):startMovie(false);
video.onclick=()=>startMovie(true);
document.addEventListener("visibilitychange",()=>{
  if (document.hidden && playing) {
    stopMovie(true);
    statusLine.textContent="Stopped while the tab was hidden. Keep it visible to finish.";
  }
});
