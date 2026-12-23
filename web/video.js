// The same timeline renders previews and recordings without a server.
const play = $("#play"), video = $("#video"), statusLine = $("#status");
const counter = new Intl.NumberFormat("en-US", {notation:"compact",maximumFractionDigits:2});
const cardDuration = 3000;
const duration = names.length * cardDuration;
const timeLabel = duration / 1000 + "s";
play.textContent = "Play " + timeLabel + " recap";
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
  const index = Math.min(names.length - 1, Math.floor(ms / cardDuration));
  const phase = Math.min(1, (ms - index * cardDuration) / cardDuration);
  draw(index, phase);
  if (index === 1 || index >= names.length - 2) confetti(phase);
  // Keep the invitation in the header so the final card gets its full slot.
  if (index === names.length - 1) t("What’s yours?", 48, 16, 310, K, true);
  box(0,0,540*ms/duration,5,"#f03789");
}

function finish(job, message) {
  if (job.stream) job.stream.getTracks().forEach(track=>track.stop());
  if (playing!==job) return;
  playing=null;
  document.querySelectorAll("button").forEach(b=>b.disabled=false);
  video.disabled=!supported.length;
  play.textContent="Replay " + timeLabel;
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
