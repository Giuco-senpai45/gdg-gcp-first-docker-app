---
marp: true
title: First Docker app on Google Cloud in 45 minutes
description: GDG workshop. From source code to a public URL with Docker, Artifact Registry and Cloud Run.
size: 16:9
paginate: true
header: '![h:30](assets/gdg-mark.png)'
style: |
  @import url('https://fonts.googleapis.com/css2?family=Figtree:wght@400;600;700&family=Google+Sans+Code:wght@400;600&family=Outfit:wght@600;700;800&display=swap');

  section {
    --ink: #202124;
    --soft: #5f6368;
    --fog: #bdc1c6;
    --night: #202124;
    --blue: #4285f4;
    --blue-ink: #1967d2;
    --blue-soft: #8ab4f8;
    --red: #ea4335;
    --red-ink: #c5221f;
    --red-soft: #f28b82;
    --green: #34a853;
    --green-ink: #188038;
    --green-soft: #81c995;
    --pill: var(--blue-ink);

    display: flex;
    flex-direction: column;
    justify-content: flex-start;
    padding: 56px 72px 60px;
    color: var(--ink);
    font-family: 'Figtree', system-ui, -apple-system, 'Segoe UI', sans-serif;
    font-size: 22px;
    line-height: 1.45;
    background-color: #ffffff;
    background-image: linear-gradient(to right, var(--green) 0 33.34%, var(--red) 33.34% 66.67%, var(--blue) 66.67%);
    background-size: 100% 12px;
    background-position: left bottom;
    background-repeat: no-repeat;
  }
  section::after { color: var(--soft); font-size: 15px; bottom: 26px; right: 40px; }
  header { left: auto; right: 44px; top: 30px; margin: 0; padding: 0; }
  header img { display: block; }

  /* where we are in the pipeline: set with the footer directive */
  footer {
    left: 72px; right: auto; bottom: 25px; margin: 0; padding: 0;
    font-size: 14px; font-weight: 600; letter-spacing: 0.03em; color: var(--fog);
  }
  footer strong { font-family: inherit; font-weight: 700; color: var(--pill); }

  h1, h2, h3, h6, strong { font-family: 'Outfit', 'Figtree', system-ui, sans-serif; }
  h1, h2 { color: var(--ink); border: 0; padding: 0; }
  h1 { font-size: 78px; font-weight: 800; line-height: 1.05; letter-spacing: -0.02em; margin: 0; }
  h1 em { font-style: normal; color: var(--blue); }
  h2 { font-size: 42px; font-weight: 700; line-height: 1.1; letter-spacing: -0.02em; margin: 0 0 28px; }
  h6 {
    align-self: flex-start; justify-self: start;
    font-size: 17px; font-weight: 600; line-height: 1.2; color: #ffffff;
    background: var(--pill); padding: 7px 18px; border-radius: 100px; margin: 0 0 12px;
  }
  p { margin: 0 0 16px; }
  strong { font-weight: 700; }

  /* code */
  code { font-family: 'Google Sans Code', ui-monospace, 'SF Mono', Menlo, Consolas, monospace; }
  :not(pre) > code { background: #f1f3f4; color: var(--ink); border-radius: 6px; padding: 0.08em 0.35em; font-size: 0.88em; }
  pre {
    background: var(--night); color: #ffffff; border: 0; border-radius: 14px;
    padding: 20px 24px; margin: 0 0 26px; font-size: 17px; line-height: 1.55;
  }
  pre code { background: none; color: #ffffff; }
  pre code .hljs-keyword, pre code .hljs-built_in, pre code .hljs-type, pre code .hljs-attr { color: var(--blue-soft); }
  pre code .hljs-string, pre code .hljs-number, pre code .hljs-literal { color: var(--green-soft); }
  pre code .hljs-comment, pre code .hljs-meta { color: var(--fog); }
  pre code .hljs-variable, pre code .hljs-subst, pre code .hljs-title, pre code .hljs-name,
  pre code .hljs-params, pre code .hljs-section, pre code .hljs-symbol, pre code .hljs-property { color: #ffffff; }

  /* pill colours */
  section.dive { --pill: var(--red-ink); }
  section.green { --pill: var(--green-ink); }

  /* callout strip */
  blockquote {
    margin: 4px 0 0; padding: 14px 24px; border: 0; border-radius: 14px;
    background: var(--blue-ink); color: #ffffff;
  }
  blockquote p { margin: 0; }
  blockquote strong { color: #ffffff; }
  section.pipeline blockquote { background: var(--green-ink); }

  /* tables */
  table { display: table; width: 100%; border-collapse: collapse; font-size: 21px; margin: 0; }
  th, td { text-align: left; padding: 9px 14px; border: 1px solid #dadce0; background: #ffffff; }
  th { font-family: 'Outfit', sans-serif; font-weight: 700; background: #f1f3f4; }
  tr:nth-child(2n) td { background: #ffffff; }
  section.contract td:last-child { color: var(--red-ink); font-weight: 600; }

  /* point lists: a bold lead line, then one line of detail */
  ul, ol { margin: 0; padding: 0; list-style: none; }
  li { color: var(--soft); margin: 0 0 20px; }
  li strong { display: block; color: var(--ink); font-size: 25px; line-height: 1.2; margin-bottom: 4px; }
  li strong + br { display: none; }
  li code { font-size: 0.86em; }

  /* cover */
  section.lead { justify-content: space-between; padding-top: 64px; }
  section.lead pre { align-self: flex-start; margin-bottom: 0; }
  section.lead p { color: var(--soft); margin: 0; }
  section.lead > p:first-of-type { position: absolute; right: 84px; top: 50%; transform: translateY(-54%); }
  section.lead > p:first-of-type img { display: block; width: 400px; }

  /* statement: words on the left, one picture on the right */
  section.statement {
    background: var(--blue-ink); color: #ffffff;
    display: grid; align-content: center; column-gap: 56px;
    grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr);
  }
  section.statement > * { grid-column: 1; }
  section.statement h6 { background: #ffffff; color: var(--blue-ink); margin-bottom: 24px; }
  section.statement h2 { color: #ffffff; font-size: 68px; font-weight: 800; line-height: 1.05; margin-bottom: 28px; }
  section.statement p { font-size: 26px; line-height: 1.4; margin: 0; }
  section.statement > .host { grid-column: 2; grid-row: 1 / span 3; align-self: center; }

  /* code beside points */
  section.split, section.two {
    display: grid; align-content: start; column-gap: 36px;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  }
  section.two { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
  section.split > h6, section.split > h2, section.two > h6, section.two > h2,
  section.two > p, section.two > ul, section.two > .wide { grid-column: 1 / -1; }
  section.split > pre, section.split > div { grid-column: 1; align-self: start; }
  section.split > ul, section.split > div.side { grid-column: 2; align-self: center; }
  section.split.rev > ul { grid-column: 1; }
  section.split.rev > pre { grid-column: 2; align-self: start; }
  section.split.rows2 > ul { grid-row: 3 / span 2; }
  section.two > p { color: var(--soft); }

  /* cards and fact rows */
  section.cards ul, section.cards ol, section.facts ul {
    display: grid; gap: 24px; grid-template-columns: repeat(4, minmax(0, 1fr)); margin: 0 0 30px;
  }
  section.three ul, section.facts ul { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  section.pair ul { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  section.cards li {
    margin: 0; padding: 16px 18px 14px; border: 1.5px solid #dadce0; border-radius: 12px;
    background: #f8f9fa; font-size: 20px;
  }
  section.cards li code { display: block; margin-top: 12px; padding: 0; background: none; color: var(--blue-ink); font-size: 16px; }
  section.facts li { margin: 0; font-size: 20px; }
  section.facts ul { margin-top: 6px; }

  /* ---------- diagrams ----------
     Built from plain <div>, <span>, <b>, <small>, <i> and <code> with
     classes, which Marp lets through without the --html flag.
     .flow  boxes in a row          .box   one thing        .arr  an arrow
     .zone  a place boxes live in   .fork  one-to-many      .stack layers

     Every shape takes its colours from four variables: --f fill, --c border,
     --ct title ink, --cs subtitle ink. Blue is the default and means "it runs".
     The colour classes at the end of this block switch family. */
  section { --f: #e8f0fe; --c: #4285f4; --ct: #174ea6; --cs: #1967d2; }

  .flow { display: flex; align-items: center; margin: 0 0 26px; }
  .flow .flow { margin: 0; }
  .box {
    flex: 1 1 0; min-width: 0; padding: 12px 16px; border-radius: 12px;
    background: var(--f); border: 1.5px solid var(--c); color: var(--cs);
    font-size: 16px; line-height: 1.3;
  }
  .box small, .group > small {
    display: block; font-size: 13px; font-weight: 600; line-height: 1.3; color: var(--cs);
  }
  .box b {
    display: block; font-family: 'Outfit', sans-serif; font-size: 22px; font-weight: 700;
    line-height: 1.2; color: var(--ct); margin: 1px 0 3px; overflow-wrap: anywhere;
  }
  .box code { background: none; padding: 0; font-size: 14px; color: var(--ct); overflow-wrap: anywhere; }
  .box i { display: block; font-style: normal; font-size: 14px; font-weight: 700; color: var(--ct); }
  .box.slim { flex: none; }
  .mini .box { padding: 9px 14px; font-size: 15px; }
  .mini .box b { font-size: 19px; margin: 0; }
  .big .box { padding: 22px 16px; font-size: 19px; }
  .big .box b { font-size: 26px; margin: 0 0 6px; }
  .big .arr { flex-basis: 100px; }
  .flow.big, .big .flow { align-items: stretch; } /* zones and boxes share one height */
  .ghost { border-style: dashed; background: transparent; }

  /* a thin line with a small head; the command that makes the step rides on top */
  .arr { flex: 0 0 96px; align-self: center; height: 12px; position: relative; margin: 0 6px 0 10px; }
  .arr.short { flex-basis: 54px; }
  .arr.long { flex-basis: 250px; }
  .arr::after {
    content: ''; position: absolute; inset: 0; background: var(--soft);
    clip-path: polygon(0 5px, calc(100% - 9px) 5px, calc(100% - 9px) 1px, 100% 6px,
                       calc(100% - 9px) 11px, calc(100% - 9px) 7px, 0 7px);
  }
  .arr code {
    position: absolute; left: -6px; right: 4px; bottom: 16px; text-align: center;
    background: none; padding: 0; font-size: 14px; font-weight: 600; line-height: 1.2; color: var(--ink);
  }
  .arr.back { margin: 0 10px 0 6px; }
  .arr.back::after { transform: scaleX(-1); }
  .arr.dead::after { /* a signal that never arrives */
    clip-path: inset(5px 0);
    background: repeating-linear-gradient(to right, var(--red-ink) 0 8px, transparent 8px 14px);
  }
  .arr.dead::before {
    content: '✕'; position: absolute; right: -6px; top: -8px;
    font-size: 26px; font-weight: 800; line-height: 1; color: var(--red-ink);
  }
  .arr.down { flex: none; width: 12px; height: 44px; margin: 10px 0 6px 44px; }
  .arr.down::after {
    clip-path: polygon(5px 0, 7px 0, 7px calc(100% - 9px), 11px calc(100% - 9px),
                       6px 100%, 1px calc(100% - 9px), 5px calc(100% - 9px));
  }
  .arr.down code { left: 26px; right: auto; bottom: 14px; white-space: nowrap; }
  .tag {
    flex: none; padding: 7px 12px; border-radius: 8px; background: var(--night); color: #ffffff;
    font-family: 'Google Sans Code', ui-monospace, monospace; font-size: 15px; font-weight: 600;
  }

  /* a dashed outline around the boxes that live in one place */
  .zone {
    flex: 1 1 0; min-width: 0; display: flex; flex-direction: column;
    padding: 10px 18px 18px; border: 1.5px dashed #9aa0a6; border-radius: 18px;
  }
  .zone.wide { flex-grow: 3; }
  .zone > .flow { flex: 1; }
  .zone > small {
    display: block; margin: 0 0 10px 2px; font-family: 'Outfit', sans-serif;
    font-size: 16px; font-weight: 700; line-height: 1.3; color: var(--ink);
  }
  .zone > small i {
    margin-left: 6px; font-family: 'Figtree', sans-serif; font-style: normal;
    font-size: 14px; font-weight: 400; color: var(--soft);
  }

  /* one box hands over to several: a bus, then an arrow into each */
  .fork { flex: 2.3 1 0; min-width: 0; display: grid; gap: 16px; padding-left: 62px; }
  .arr.join { margin-right: 0; }
  .arr.join::after { clip-path: inset(5px 0); }
  .fork > .box { position: relative; }
  .fork > .box::before {
    content: ''; position: absolute; left: -65.5px; top: calc(50% - 6px); width: 62px; height: 12px;
    background: var(--soft);
    clip-path: polygon(0 5px, calc(100% - 9px) 5px, calc(100% - 9px) 1px, 100% 6px,
                       calc(100% - 9px) 11px, calc(100% - 9px) 7px, 0 7px);
  }
  .fork > .box::after {
    content: ''; position: absolute; left: -65.5px; top: -10px; bottom: -10px; width: 2px; background: var(--soft);
  }
  .fork > .box:first-child::after { top: calc(50% - 1px); }
  .fork > .box:last-child::after { bottom: calc(50% - 1px); }
  .fork > .box > em { /* the share of traffic, on the branch */
    position: absolute; left: -60px; width: 46px; bottom: calc(50% + 9px); text-align: center;
    font-family: 'Outfit', sans-serif; font-style: normal; font-size: 16px; font-weight: 800; color: var(--ink);
  }

  .stack { display: grid; gap: 8px; margin: 0 0 26px; }
  .stack > small { display: block; font-size: 15px; font-weight: 600; line-height: 1.3; color: var(--soft); margin-bottom: 4px; }
  .layer {
    display: flex; justify-content: space-between; align-items: center; gap: 12px;
    padding: 9px 16px; border: 1.5px solid var(--c); border-radius: 10px;
    background: var(--f); color: var(--ct); font-size: 16px; line-height: 1.3;
  }
  .layer code { background: none; padding: 0; color: inherit; font-size: 16px; }
  .layer i {
    font-family: 'Outfit', sans-serif; font-style: normal; font-size: 13px; font-weight: 600;
    white-space: nowrap; padding: 2px 12px; border-radius: 100px; background: var(--cs); color: #ffffff;
  }
  .layer.rw { margin-left: 44px; border-style: dashed; }
  .cut { /* where the build cache stops */
    display: flex; align-items: center; gap: 12px; margin: 4px 0;
    font-family: 'Outfit', sans-serif; font-size: 15px; font-weight: 700; color: var(--red-ink);
  }
  .cut::before, .cut::after { content: ''; flex: 1; border-top: 1.5px dashed var(--red); }
  .brace { position: relative; display: grid; gap: 8px; padding-left: 44px; }
  .brace > span { /* a vertical tab naming the layers beside it */
    position: absolute; left: 0; top: 0; bottom: 0; width: 32px; border-radius: 10px;
    background: #e8eaed; color: var(--ink); writing-mode: vertical-rl; transform: rotate(180deg);
    text-align: center; line-height: 32px;
    font-family: 'Outfit', sans-serif; font-size: 14px; font-weight: 700;
  }
  .bar { display: block; height: 10px; margin: 10px 0 4px; border-radius: 5px; background: var(--c); }
  .bar.tiny { width: 2%; min-width: 8px; }

  /* the plan, to scale: one minute is one unit of width */
  .time { display: flex; gap: 6px; margin: 0 0 24px; }
  .time span {
    min-width: 0; padding: 9px 12px 10px; border-radius: 10px;
    background: var(--f); border: 1.5px solid var(--c); color: var(--cs);
    font-size: 15px; line-height: 1.25;
  }
  .time b { display: block; font-family: 'Outfit', sans-serif; font-size: 21px; font-weight: 800; color: var(--ct); }
  .time .m5 { flex: 5 1 0; } .time .m7 { flex: 7 1 0; } .time .m8 { flex: 8 1 0; } .time .m10 { flex: 10 1 0; }

  /* statement slide: three processes on one kernel, one of them fenced in */
  .host { display: grid; gap: 16px; padding: 18px 20px 20px; border: 1.5px solid #ffffff; border-radius: 18px; }
  .host > small { display: block; font-family: 'Outfit', sans-serif; font-size: 16px; font-weight: 700; color: #ffffff; }
  .procs { display: flex; gap: 12px; align-items: stretch; }
  .procs span {
    flex: 1 1 0; display: grid; align-content: center; padding: 14px 6px; text-align: center;
    border: 1.5px solid rgba(255, 255, 255, 0.7); border-radius: 12px; color: #ffffff;
    font-family: 'Google Sans Code', ui-monospace, monospace; font-size: 17px;
  }
  .procs .jail { flex: 1.9 1 0; border: 3px dashed var(--blue-ink); outline: 2px solid #ffffff; background: #ffffff; color: var(--blue-ink); }
  .jail b { font-size: 20px; }
  .jail i { font-family: 'Figtree', sans-serif; font-style: normal; font-size: 14px; font-weight: 600; }
  .kernel {
    padding: 12px; border-radius: 12px; text-align: center; background: #ffffff; color: var(--blue-ink);
    font-family: 'Outfit', sans-serif; font-size: 19px; font-weight: 700;
  }

  /* a revision and the containers it runs */
  .group {
    flex: 2.3 1 0; min-width: 0; display: grid; gap: 8px; padding: 10px 14px 14px;
    background: var(--f); border: 1.5px solid var(--c); border-radius: 12px;
  }
  .group > small { color: var(--ct); font-weight: 700; }
  .insts { display: flex; gap: 8px; }
  .insts span {
    flex: 1 1 0; padding: 8px 4px; text-align: center; border: 1.5px solid var(--c); border-radius: 8px;
    background: #ffffff; color: var(--ct);
    font-family: 'Google Sans Code', ui-monospace, monospace; font-size: 14px; font-weight: 600;
  }
  .insts .ghost { border-style: dashed; border-color: #9aa0a6; background: transparent; color: var(--soft); }

  /* three stacks side by side, standing on the same floor */
  .cols {
    display: grid; grid-template-rows: auto auto; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr);
    column-gap: 30px; row-gap: 14px; margin: 0 0 20px;
  }
  .cols > .stack { align-self: end; margin: 0; }
  .cols .layer { justify-content: center; text-align: center; font-weight: 600; }
  .layer.guard { font-weight: 700; }
  .cap { font-size: 18px; line-height: 1.35; color: var(--soft); }
  .cap b { display: block; font-family: 'Outfit', sans-serif; font-size: 22px; font-weight: 700; color: var(--ink); }
  .cap code { display: block; margin-top: 6px; padding: 0; background: none; font-size: 15px; color: var(--blue-ink); }

  /* colour families. Grey: yours, at rest. Green: stored, or the good path.
     Red: lost or rebuilt. Yellow: new and on trial. Keep these last. */
  .c-ink, .layer { --f: #f1f3f4; --c: #9aa0a6; --ct: #202124; --cs: #5f6368; }
  .c-green, .layer.hit, .time .end { --f: #e6f4ea; --c: #34a853; --ct: #0d652d; --cs: #188038; }
  .c-red, .layer.miss, .layer.rw, .time .deep { --f: #fce8e6; --c: #ea4335; --ct: #a50e0e; --cs: #c5221f; }
  .c-yellow { --f: #fef7e0; --c: #f9ab00; --ct: #8d4e00; --cs: #b06000; }
  .layer.app { --f: #e8f0fe; --c: #4285f4; --ct: #174ea6; --cs: #1967d2; }
---

<!-- _class: lead -->
<!-- _paginate: false -->
<!-- _header: '' -->

![GDG On Campus UBB](assets/gdg-on-campus-ubb.png)

###### GDG workshop · hands-on

# First Docker app<br>on Google Cloud<br>*in 45 minutes*

```bash
$ docker build
$ docker push
$ gcloud run deploy
```

GDG On Campus UBB · [Date] · [Speaker]

<!--
Open with the finished service already running in a browser tab. Everyone will have their own URL like this one by minute 32.
-->

---

<!-- _class: pipeline -->

###### The goal

## From source code to a public URL

<div class="flow big">
<div class="zone"><small>Cloud Shell <i>where you type</i></small>
<div class="flow">
<div class="box c-ink"><b>Code</b>A small Go web server and a Dockerfile</div>
<div class="arr"><code>docker build</code></div>
<div class="box c-ink"><b>Image</b>Read-only layers around one binary</div>
</div>
</div>
<div class="arr"><code>docker push</code></div>
<div class="zone"><small>Google Cloud <i>your project</i></small>
<div class="flow">
<div class="box c-green"><b>Registry</b>Stored and versioned in Artifact Registry</div>
<div class="arr"><code>gcloud run deploy</code></div>
<div class="box"><b>Cloud Run</b>Running behind a public HTTPS URL</div>
</div>
</div>
</div>

> **Result:** an HTTPS endpoint that autoscales and drops to zero when idle.

<!--
This is the whole workshop on one slide. Each arrow is one command, and docker push is the moment the image leaves Cloud Shell. Grey is what sits on your side, green is what is stored, blue is what runs: the same colours come back on every diagram. The two deep dives sit between Image and Registry (layers) and after Cloud Run (its internals).
-->

---

<!-- _footer: '**Code** › Image › Registry › Cloud Run' -->

###### The app

## A service that describes itself

<div class="flow">
<div class="box c-ink slim"><small>Anyone</small><b>Browser</b>or <code>curl</code></div>
<div class="arr"><code>HTTP :8080</code></div>
<div class="box"><small>One Go file, standard library only</small><b>./server</b>About 150 lines. On <code>SIGTERM</code> it drains its requests, logs a goodbye and exits.</div>
<div class="arr join"><code>three routes</code></div>
<div class="fork">
<div class="box"><b>GET /</b>The web page, compiled into the binary with <code>//go:embed</code></div>
<div class="box"><b>GET /stats</b>Revision, instance and uptime in every answer</div>
<div class="box"><b>GET /burst?n=10000</b>Thousands of goroutines released at once, collected over one channel</div>
</div>
</div>

> The page it serves draws its own request path, live, from these routes.

<!--
Show the running page here. It draws its own request path and its own insides, so scroll through the three diagrams. Each box pays off later: identity in the traffic split, the binary in the multi-stage build, the clean exit in PID 1. On a one-CPU test machine 10,000 goroutines finished in 12 to 40 ms, and each parked goroutine cost about 3 kB, which is why the endpoint caps n at 50,000.
-->

---

###### The plan

## 45 minutes at a glance

<div class="time">
<span class="m5"><b>0–5</b>Mental model</span>
<span class="m10"><b>5–15</b>Build and run</span>
<span class="m7 deep"><b>15–22</b>Deep dive: layers</span>
<span class="m10"><b>22–32</b>Ship it</span>
<span class="m8 deep"><b>32–40</b>Deep dive: Cloud Run</span>
<span class="m5 end"><b>40–45</b>Wrap-up</span>
</div>

| Minutes | Block | What happens |
| --- | --- | --- |
| 0–5 | Mental model | The finished URL, then a container as a host process |
| 5–15 | Build and run | Write the Dockerfile, run the container in Cloud Shell |
| 15–22 | Deep dive: layers | Overlay filesystem, build cache, multi-stage, PID 1 |
| 22–32 | Ship it | Push to Artifact Registry, deploy, tags versus digests |
| 32–40 | Deep dive: Cloud Run | Contract, sandbox, revisions, traffic splitting |
| 40–45 | Wrap-up | Cleanup, next steps, questions |

<!--
The bar is to scale: one minute is one unit of width. The two red blocks are the deep dives, where the optional detail slides sit. If the room runs late, shorten the Cloud Run deep dive to the traffic split only.
-->

---

<!-- _class: statement -->
<!-- _paginate: false -->
<!-- _header: '' -->

###### Mental model · minutes 0–5

## A container is an isolated process.

Namespaces isolate it, cgroups limit it, and an image is the stack of read-only layers it starts from.

<div class="host">
<small>One machine</small>
<div class="procs"><span>sshd</span><span>dockerd</span><span class="jail"><b>./server</b><i>namespaces + cgroups</i></span></div>
<div class="kernel">One Linux kernel, shared by all three</div>
</div>

<!--
No virtual machine and no guest kernel: the container is the third process in the picture, and the dashed fence around it is namespaces and cgroups. Keep this to two minutes, the layers deep dive comes back to it.
-->

---

<!-- _class: split dive -->

###### Under the hood · minutes 0–5

## A container on the host

```bash
docker run -d --name hello -p 8080:8080 hello

# the server, seen from the host
docker top hello

# the namespaces it lives in
PID=$(docker inspect -f '{{.State.Pid}}' hello)
sudo ls -l /proc/$PID/ns

# same kernel inside and outside
docker run --rm alpine uname -r
```

- **Namespaces: what it sees**
  Its own PIDs, network, mounts and hostname.
- **Cgroups: what it uses**
  Try `--memory 64m` and `--cpus 0.5` on `docker run`.
- **One shared kernel**
  No guest OS boots. Startup is process startup.

<!--
Optional detail slide, about one minute. Run the commands live: the server shows up as an ordinary process on the host, and uname prints the host kernel version from inside Alpine. Test these in Cloud Shell before the session.
-->

---

<!-- _class: two -->
<!-- footer: 'Code › **Image** › Registry › Cloud Run' -->

###### Step 1 · minutes 5–15

## A first image and a first container

```dockerfile
# Dockerfile
FROM golang:1.27
WORKDIR /app
COPY . .
RUN go build -o server .
CMD ["./server"]
```

```bash
# Cloud Shell
docker build -t hello .
docker run -p 8080:8080 hello

# Web Preview → port 8080
```

<div class="flow mini wide">
<div class="box c-ink"><small>You write</small><b>Dockerfile</b></div>
<div class="arr"><code>docker build</code></div>
<div class="box c-ink"><small>Image</small><b>hello</b></div>
<div class="arr"><code>docker run</code></div>
<div class="box"><small>Container</small><b>./server on :8080</b></div>
<div class="arr"><code>-p 8080:8080</code></div>
<div class="box c-ink"><small>Your browser</small><b>Web Preview</b></div>
</div>

Five instructions, five layers. Their order decides how fast the next build is.

<!--
Attendees clone the starter repo, write the Dockerfile with you, then build and run. Checkpoint: everyone sees the app through Web Preview before moving on.
-->

---

<!-- _class: split dive -->

###### Under the hood · minutes 15–22

## Anatomy of an image

<div class="stack">
<small>One running container, as the overlay filesystem stacks it</small>
<div class="layer rw"><code>container layer</code><i>writable</i></div>
<div class="brace"><span>image</span>
<div class="layer"><code>RUN go build -o server .</code><i>read-only</i></div>
<div class="layer"><code>COPY . .</code><i>read-only</i></div>
<div class="layer"><code>RUN go mod download</code><i>read-only</i></div>
<div class="layer"><code>FROM golang:1.27</code><i>read-only</i></div>
</div>
</div>

- **Content-addressed**
  Each layer is a tar archive named by its sha256. Identical layers are stored and pulled once.
- **Copy-on-write**
  A container adds one thin writable layer. `docker diff` shows what it changed.
- **Deleting only hides**
  A file removed in a later layer is still in the image. So is a secret.

<!--
Optional detail slide. Read the stack bottom-up: the image is the four dark layers, and the container adds the dashed one on top. Demo: docker history hello, then docker diff hello on the running container. The secrets point is the one students remember: RUN rm does not take a file out of an earlier layer.
-->

---

<!-- _class: split dive -->

###### Deep dive · minutes 15–22

## Layers and the build cache

<div class="stack">
<small>A rebuild after editing main.go</small>
<div class="layer hit"><code>FROM golang:1.27</code><i>cached</i></div>
<div class="layer hit"><code>COPY go.* ./</code><i>cached</i></div>
<div class="layer hit"><code>RUN go mod download</code><i>cached</i></div>
<div class="cut">main.go changed: the cache stops here</div>
<div class="layer miss"><code>COPY . .</code><i>rebuilt</i></div>
<div class="layer miss"><code>RUN go build -o server .</code><i>rebuilt</i></div>
</div>

- **One instruction, one layer**
  Docker caches each layer by its inputs.
- **Changes cascade downward**
  Edit `main.go` and only the last two layers rebuild.
- **Dependencies first**
  Module downloads stay cached until `go.mod` changes.

<!--
Demo: run docker history, change one line in main.go and rebuild with the naive Dockerfile, then with this order. Let the room watch the CACHED lines in the build output. This app has no dependencies, so the download step is instant either way: the CACHED labels are what to point at, not the stopwatch.
-->

---

<!-- _class: split dive -->

###### Deep dive · minutes 15–22

## Multi-stage builds

```dockerfile
FROM golang:1.27 AS build
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server .

FROM gcr.io/distroless/static-debian12
COPY --from=build /server /server
CMD ["/server"]
```

<div class="side">
<div class="box c-red"><small>Stage 1 · build</small><b>golang:1.27</b>Compiler, source and module cache. Thrown away after the build.<span class="bar"></span><i>roughly 1 GB</i></div>
<div class="arr down"><code>COPY --from=build</code></div>
<div class="box c-green"><small>Stage 2 · runtime</small><b>distroless/static</b>One static binary. No shell, no package manager.<span class="bar tiny"></span><i>roughly 20 MB</i></div>
</div>

<!--
Build both versions with different tags and compare them with docker images. Let attendees read the two sizes out loud: the difference is the point of the slide, and the two bars are drawn to scale. In a test build the sizes were 1.44 GB and 20 MB; Cloud Shell can report somewhat different numbers.
-->

---

<!-- _class: two facts dive -->

###### Under the hood · minutes 15–22

## PID 1 and signals

```dockerfile
# Shell form: the signal is lost
CMD ./server
```

```dockerfile
# Exec form: the signal arrives
CMD ["./server"]
```

<div class="flow mini">
<div class="tag">SIGTERM</div>
<div class="arr short"></div>
<div class="box c-red"><small>PID 1</small><b>/bin/sh -c</b>does not pass it on</div>
<div class="arr short dead"></div>
<div class="box ghost"><small>PID 7</small><b>./server</b>never hears it</div>
</div>
<div class="flow mini">
<div class="tag">SIGTERM</div>
<div class="arr short"></div>
<div class="box c-green"><small>PID 1</small><b>./server</b>drains requests, says goodbye, exits</div>
</div>

- **SIGTERM goes to PID 1**
  The shell does not pass it on, so the server never hears it.
- **Ten seconds on Cloud Run**
  SIGTERM first, then a hard kill ten seconds later.
- **No shell in distroless**
  Shell form cannot even start there.

<!--
Optional detail slide. This is why the Dockerfiles in this deck use the JSON array form. Demo if time allows: docker stop on a shell-form container takes ten seconds, on an exec-form container it is instant when the server handles SIGTERM.
-->

---

<!-- footer: 'Code › Image › **Registry** › Cloud Run' -->

###### Step 2 · minutes 22–32

## From registry to running service

```bash
REPO=europe-west1-docker.pkg.dev/$GOOGLE_CLOUD_PROJECT/workshop

docker tag hello:slim $REPO/hello:v1
docker push $REPO/hello:v1

gcloud run deploy hello --image $REPO/hello:v1 \
  --region europe-west1 --allow-unauthenticated
```

<div class="flow">
<div class="zone"><small>Cloud Shell</small>
<div class="flow">
<div class="box c-ink"><small>Image</small><b>hello:slim</b>What you just built</div>
</div>
</div>
<div class="arr"><code>docker push</code></div>
<div class="zone wide"><small>Google Cloud <i>europe-west1</i></small>
<div class="flow">
<div class="box c-green"><small>Artifact Registry</small><b>hello:v1</b>A private home for your images</div>
<div class="arr"><code>gcloud run deploy</code></div>
<div class="box"><small>Cloud Run service</small><b>hello</b>Revision 1, an immutable snapshot</div>
</div>
</div>
<div class="arr back"><code>HTTPS</code></div>
<div class="box c-ink"><small>Anyone</small><b>Browser</b>Opens the service URL</div>
</div>

<!--
Read the picture left to right, one command per arrow. The image is copied twice: docker push sends it to the registry, and the deploy makes Cloud Run fetch it from there. Nothing runs in the registry. The URL comes with HTTPS, load balancing and autoscaling. The setup script has already created the workshop repository and run gcloud auth configure-docker for the region. It also prints the REPO line, so attendees can paste it. Checkpoint: everyone opens their own run.app URL.
-->

---

<!-- _class: split rows2 dive -->

###### Under the hood · minutes 22–32

## Tags, digests and revisions

```bash
# a tag is a pointer, a digest is the content
docker images --digests

# deploy v2 without sending it any traffic
gcloud run deploy hello --image $REPO/hello:v2 \
  --no-traffic --tag canary
```

- **Tags move, digests do not**
  Cloud Run resolves the tag once, at deploy. Pushing v1 again changes nothing that is running.
- **K_REVISION**
  Injected into every container. The app prints it, which makes a traffic split visible.
- **Tagged revisions**
  A tag gives a revision its own URL before it takes any traffic.

<div class="flow mini">
<div class="box c-ink"><small>Tag · can move</small><b>hello:v1</b></div>
<div class="arr short"><code>points to</code></div>
<div class="box c-green"><small>Digest · fixed</small><b>sha256:9f2c…</b></div>
<div class="arr short back"><code>pinned to</code></div>
<div class="box"><small>Revision</small><b>hello-00001</b></div>
</div>

<!--
Optional detail slide. The picture is the point: the revision holds on to the digest, not the tag, so moving the tag later changes nothing that is running. The starter app prints K_REVISION in its response, which makes the traffic split visible without anyone editing text. The canary tag sets up the split two slides later.
-->

---

<!-- _class: cards three dive -->
<!-- footer: 'Code › Image › Registry › **Cloud Run**' -->

###### Deep dive · minutes 32–40

## Inside Cloud Run

<div class="flow mini">
<div class="box c-ink slim"><small>Anyone</small><b>Browser</b></div>
<div class="arr short"><code>HTTPS</code></div>
<div class="zone"><small>Cloud Run service hello <i>picks a revision, scales it</i></small>
<div class="flow">
<div class="box"><small>Google front end</small><b>hello-….run.app</b>TLS and load balancing</div>
<div class="arr short"><code>$PORT</code></div>
<div class="group"><small>Revision hello-00001 · 0 to N containers</small><div class="insts"><span>./server</span><span>./server</span><span class="ghost">or none</span></div></div>
</div>
</div>
</div>

- **Scale to zero**
  No requests, no instances. The first request after idle pays a cold start. `--min-instances 0`
- **Revisions**
  Every deploy creates an immutable revision. Rolling back is a traffic switch. `gcloud run revisions list`
- **The contract**
  Listen on $PORT, keep no local state, start fast. `PORT=8080`

<!--
The app draws this same path live, with the real host name, revision and instance, under "The path of a request". Show the Metrics tab: instance count at zero, then send a few requests and watch it rise. Point out the latency of the first request. With request-based billing, an idle service costs nothing for compute.
-->

---

<!-- _class: contract dive -->

###### Under the hood · minutes 32–40

## The container contract

| Rule | What Cloud Run expects | How it bites |
| --- | --- | --- |
| Port | Listen on 0.0.0.0:$PORT, 8080 by default | Binding to 127.0.0.1 |
| Architecture | linux/amd64 | exec format error on ARM builds |
| Startup | Listening within 4 minutes | Slow init before the port opens |
| Filesystem | In memory, gone when the instance stops | Large writes eat your RAM |
| CPU | Only during requests, by default | Background work stalls |
| Shutdown | SIGTERM, then 10 seconds | Lost work, no cleanup |
| Concurrency | Up to 80 requests per instance by default | Data races on shared state |

<!--
Optional detail slide. Pick two rows to tell as stories: the 127.0.0.1 bind and the ARM laptop build are the failures students hit first. Cloud Shell builds amd64 images, so nobody hits the second one today.
-->

---

<!-- _class: dive -->

###### Under the hood · minutes 32–40

## The sandbox around your container

On your laptop a container shares the host kernel. With many tenants on one machine, that is not enough.

<div class="cols">
<div class="stack"><small>Your laptop</small><div class="layer app">your container</div><div class="layer">host kernel</div></div>
<div class="cap"><b>Plain Docker</b>The container talks to the host kernel directly.</div>
<div class="stack"><small>Cloud Run · first generation</small><div class="layer app">your container</div><div class="layer guard c-yellow">gVisor, a kernel in user space</div><div class="layer">host kernel</div></div>
<div class="cap"><b>gVisor</b>Intercepts system calls. Fast cold starts, a few calls missing. <code>--execution-environment gen1</code></div>
<div class="stack"><small>Cloud Run · second generation</small><div class="layer app">your container</div><div class="layer guard c-green">microVM with its own Linux kernel</div><div class="layer">host kernel</div></div>
<div class="cap"><b>MicroVM</b>Full compatibility, faster CPU and network, slower cold starts. <code>--execution-environment gen2</code></div>
</div>

<!--
Optional detail slide. This closes the loop with the mental model: a container is a process, and Cloud Run slides one more layer between that process and the host kernel. The coloured layer is the only difference between the three stacks. Leave the setting on default and Cloud Run picks one.
-->

---

<!-- _class: dive -->

###### Deep dive · minutes 32–40

## Two revisions, one URL

<div class="flow">
<div class="box c-ink"><small>Every request</small><b>One service URL</b><code>hello-….run.app</code></div>
<div class="arr join"><code>Cloud Run picks</code></div>
<div class="fork">
<div class="box"><em>50%</em><small>Revision 1</small><b>hello-00001</b>The version everyone has now</div>
<div class="box c-yellow"><em>50%</em><small>Revision 2 · tag canary</small><b>hello-00002</b>The change you just deployed. Also at its own URL: <code>canary---hello-….run.app</code></div>
</div>
</div>

```bash
gcloud run services update-traffic hello \
  --region europe-west1 --to-tags canary=50
```

<!--
Attendees change the message, deploy v2 with the canary tag, split traffic, then watch the page: "The path of a request" grows a second revision box and "Who answered" counts both. This is a canary release in one command. The tagged URL always reaches revision 2, whatever the split says.
-->

---

<!-- _class: split rev green -->
<!-- footer: '' -->

###### Before the workshop

## What you need to bring

- **A Google account**
  Any personal account works.
- **A project with billing enabled**
  Create it before the session. Ask the organizers about credits.
- **A laptop with a modern browser**
  Nothing to install. Everything runs in Cloud Shell.

```text
# preinstalled in Cloud Shell

docker
gcloud
git
go
code editor
```

<!--
Send this slide with the invitation. Billing is the step that blocks people on the day, so pair up anyone who could not enable it.
-->

---

<!-- _class: facts pair green -->

###### Wrap-up · minutes 40–45

## Cleanup and next steps

```bash
gcloud run services delete hello --region europe-west1
gcloud artifacts repositories delete workshop --location europe-west1
```

<div class="flow mini">
<div class="box c-ink"><small>Next time</small><b>Your code</b>A Dockerfile is optional</div>
<div class="arr long"><code>gcloud run deploy --source .</code></div>
<div class="zone wide"><small>Google Cloud <i>does the rest</i></small>
<div class="flow">
<div class="box c-ink"><b>Cloud Build</b>builds the image</div>
<div class="arr short"></div>
<div class="box c-green"><b>Registry</b>stores it</div>
<div class="arr short"></div>
<div class="box"><b>Cloud Run</b>serves it</div>
</div>
</div>
</div>

- **Automate the pipeline**
  Build and deploy on every git push with Cloud Build.
- **Add real dependencies**
  Secrets, a database, a custom domain.

<!--
The idle service costs nothing, but the stored image can, so run the cleanup together. End on the one-command deploy as the punchline: it does by itself what the room just did by hand.
-->
