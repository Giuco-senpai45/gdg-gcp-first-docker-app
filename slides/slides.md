---
marp: true
title: First Docker app on Google Cloud in 45 minutes
description: GDG workshop. From source code to a public URL with Docker, Artifact Registry and Cloud Run.
size: 16:9
paginate: true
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
    padding: 20px 24px; margin: 0 8px 26px 0; font-size: 17px; line-height: 1.55;
    box-shadow: 7px 8px 0 0 var(--shadow, var(--blue));
  }
  pre code { background: none; color: #ffffff; }
  pre code .hljs-keyword, pre code .hljs-built_in, pre code .hljs-type, pre code .hljs-attr { color: var(--blue-soft); }
  pre code .hljs-string, pre code .hljs-number, pre code .hljs-literal { color: var(--green-soft); }
  pre code .hljs-comment, pre code .hljs-meta { color: var(--fog); }
  pre code .hljs-variable, pre code .hljs-subst, pre code .hljs-title, pre code .hljs-name,
  pre code .hljs-params, pre code .hljs-section, pre code .hljs-symbol, pre code .hljs-property { color: #ffffff; }

  /* pill colours */
  section.dive { --pill: var(--red-ink); --shadow: var(--red); }
  section.green { --pill: var(--green-ink); --shadow: var(--green); }

  /* callout strip */
  blockquote {
    margin: 4px 8px 0 0; padding: 14px 24px; border: 0; border-radius: 14px;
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

  /* point lists: a bold lead line, then one line of detail */
  ul, ol { margin: 0; padding: 0; list-style: none; }
  li { color: var(--soft); margin: 0 0 20px; }
  li strong { display: block; color: var(--ink); font-size: 25px; line-height: 1.2; margin-bottom: 4px; }
  li strong + br { display: none; }
  li code { font-size: 0.86em; }

  /* cover */
  section.lead { justify-content: space-between; padding-top: 64px; }
  section.lead pre { align-self: flex-start; --shadow: var(--red); margin-bottom: 0; }
  section.lead p { color: var(--soft); margin: 0; }

  /* statement */
  section.statement { background: var(--blue-ink); color: #ffffff; justify-content: center; }
  section.statement h6 { background: #ffffff; color: var(--blue-ink); margin-bottom: 24px; }
  section.statement h2 { color: #ffffff; font-size: 78px; font-weight: 800; line-height: 1.05; margin-bottom: 28px; }
  section.statement p { font-size: 28px; line-height: 1.4; max-width: 900px; }

  /* code beside points */
  section.split, section.two {
    display: grid; align-content: start; column-gap: 36px;
    grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  }
  section.two { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
  section.split > h6, section.split > h2, section.two > h6, section.two > h2,
  section.two > p, section.two > ul { grid-column: 1 / -1; }
  section.split > pre { grid-column: 1; align-self: start; }
  section.split > ul { grid-column: 2; align-self: center; }
  section.split.rev > ul { grid-column: 1; }
  section.split.rev > pre { grid-column: 2; align-self: start; }
  section.two > pre:nth-of-type(2) { --shadow: var(--green); }
  section.two > p { color: var(--soft); }

  /* cards and fact rows */
  section.cards ul, section.cards ol, section.facts ul {
    display: grid; gap: 30px; grid-template-columns: repeat(4, minmax(0, 1fr)); margin: 0 8px 30px 0;
  }
  section.three ul, section.facts ul { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  section.pair ul { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  section.cards li {
    margin: 0; padding: 18px 20px 16px; border: 3px solid var(--card, var(--blue)); border-radius: 16px;
    box-shadow: 7px 8px 0 0 var(--card, var(--blue)); background: #ffffff; font-size: 20px;
  }
  section.cards li:nth-child(4n+2) { --card: var(--red); --cmd: var(--red-ink); }
  section.cards li:nth-child(4n+3) { --card: var(--green); --cmd: var(--green-ink); }
  section.cards li code { display: block; margin-top: 12px; padding: 0; background: none; color: var(--cmd, var(--blue-ink)); font-size: 16px; }
  section.cards ol { counter-reset: step; }
  section.cards ol li::before {
    counter-increment: step; content: counter(step, decimal-leading-zero); display: block;
    font-family: 'Outfit', sans-serif; font-weight: 800; font-size: 25px; color: var(--cmd, var(--blue-ink));
  }
  section.facts li { margin: 0; font-size: 20px; }
  section.facts ul { margin-top: 6px; }
---

<!-- _class: lead -->
<!-- _paginate: false -->

###### GDG workshop · hands-on

# First Docker app<br>on Google Cloud<br>*in 45 minutes*

```bash
$ docker build
$ docker push
$ gcloud run deploy
```

[GDG chapter] · [Date] · [Speaker]

<!--
Open with the finished service already running in a browser tab. Everyone will have their own URL like this one by minute 32.
-->

---

<!-- _class: cards pipeline -->

###### The goal

## From source code to a public URL

1. **Code**
   A small Go web server and a Dockerfile `main.go`
2. **Image**
   Layers built and tested in Cloud Shell `docker build`
3. **Registry**
   Stored and versioned in Artifact Registry `docker push`
4. **Cloud Run**
   Running behind a public HTTPS URL `gcloud run deploy`

> **Result:** an HTTPS endpoint that autoscales and drops to zero when idle.

<!--
This is the whole workshop on one slide. Each box is one command. The two deep dives sit between boxes 2 and 3 (layers) and after box 4 (Cloud Run internals).
-->

---

<!-- _class: cards -->

###### The app

## A service that describes itself

- **Identity**
  Revision, instance and uptime in every answer `GET /stats`
- **Goroutines**
  Thousands released at once, collected over one channel `GET /burst?n=10000`
- **One binary**
  The web page is compiled into the Go executable `//go:embed`
- **Clean exit**
  Drains requests and logs a goodbye on shutdown `SIGTERM`

> One Go file, standard library only, about 150 lines.

<!--
Show the running page here. Each card pays off later: identity in the traffic split, the binary in the multi-stage build, the clean exit in PID 1. On a one-CPU test machine 10,000 goroutines finished in 12 to 40 ms, and each parked goroutine cost about 3 kB, which is why the endpoint caps n at 50,000.
-->

---

###### The plan

## 45 minutes at a glance

| Minutes | Block | What happens |
| --- | --- | --- |
| 0–5 | Mental model | The finished URL, then a container as a host process |
| 5–15 | Build and run | Write the Dockerfile, run the container in Cloud Shell |
| 15–22 | Deep dive: layers | Overlay filesystem, build cache, multi-stage, PID 1 |
| 22–32 | Ship it | Push to Artifact Registry, deploy, tags versus digests |
| 32–40 | Deep dive: Cloud Run | Contract, sandbox, revisions, traffic splitting |
| 40–45 | Wrap-up | Cleanup, next steps, questions |

<!--
The two deep dives are where the optional detail slides sit. If the room runs late, shorten the Cloud Run deep dive to the traffic split only.
-->

---

<!-- _class: statement -->
<!-- _paginate: false -->

###### Mental model · minutes 0–5

## A container is an isolated process.

Namespaces isolate it, cgroups limit it, and an image is the stack of read-only layers it starts from.

<!--
No virtual machine and no guest kernel: the container shares the host kernel. Keep this to two minutes, the layers deep dive comes back to it.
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

Five instructions, five layers. Their order decides how fast the next build is.

<!--
Attendees clone the starter repo, write the Dockerfile with you, then build and run. Checkpoint: everyone sees the app through Web Preview before moving on.
-->

---

<!-- _class: split dive -->

###### Under the hood · minutes 15–22

## Anatomy of an image

```text
# one running container, as the overlay
# filesystem stacks it

container layer              writable
RUN go build -o server .     read-only
COPY . .                     read-only
RUN go mod download          read-only
FROM golang:1.27             read-only
```

- **Content-addressed**
  Each layer is a tar archive named by its sha256. Identical layers are stored and pulled once.
- **Copy-on-write**
  A container adds one thin writable layer. `docker diff` shows what it changed.
- **Deleting only hides**
  A file removed in a later layer is still in the image. So is a secret.

<!--
Optional detail slide. Demo: docker history hello, then docker diff hello on the running container. The secrets point is the one students remember: RUN rm does not take a file out of an earlier layer.
-->

---

<!-- _class: split dive -->

###### Deep dive · minutes 15–22

## Layers and the build cache

```text
# rebuild after editing main.go

FROM golang:1.27             cached
COPY go.* ./                 cached
RUN go mod download          cached
COPY . .                     rebuilt
RUN go build -o server .     rebuilt
```

- **One instruction, one layer**
  Docker caches each layer by its inputs.
- **Changes cascade downward**
  Edit `main.go` and only the last two layers rebuild.
- **Dependencies first**
  Module downloads stay cached until `go.mod` changes.

<!--
Demo: run docker history, change one line in main.go and rebuild with the naive Dockerfile, then with this order. Let the room watch the CACHED lines in the build output.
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

- **Stage 1: build**
  Compiler, source and module cache. Thrown away after the build.
- **Stage 2: runtime**
  One static binary. No shell, no package manager.

<!--
Build both versions with different tags and compare them with docker images. Let attendees read the two sizes out loud: the difference is the point of the slide.
-->

---

<!-- _class: two facts dive -->

###### Under the hood · minutes 15–22

## PID 1 and signals

```dockerfile
# Shell form: the signal is lost
CMD ./server

# PID 1  /bin/sh -c ./server
# PID 7  ./server
```

```dockerfile
# Exec form: the signal arrives
CMD ["./server"]

# PID 1  ./server
#
```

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

<!-- _class: facts -->

###### Step 2 · minutes 22–32

## From registry to running service

```bash
REPO=europe-west1-docker.pkg.dev/$GOOGLE_CLOUD_PROJECT/workshop

docker tag hello $REPO/hello:v1
docker push $REPO/hello:v1

gcloud run deploy hello --image $REPO/hello:v1 \
  --region europe-west1 --allow-unauthenticated
```

- **Artifact Registry**
  A private home for your images, per region.
- **Revision**
  Every deploy is an immutable snapshot.
- **Service URL**
  HTTPS, load balancing and autoscaling included.

<!--
The setup script has already created the workshop repository and run gcloud auth configure-docker for the region. Checkpoint: everyone opens their own run.app URL.
-->

---

<!-- _class: split dive -->

###### Under the hood · minutes 22–32

## Tags, digests and revisions

```bash
# a tag is a pointer, a digest is the content
docker images --digests

# deploy v2 without sending it any traffic
gcloud run deploy hello --image $REPO/hello:v2 \
  --no-traffic --tag canary

# in main.go: say which revision is answering
os.Getenv("K_REVISION")
```

- **Tags move, digests do not**
  Cloud Run resolves the tag once, at deploy. Pushing v1 again changes nothing that is running.
- **K_REVISION**
  Injected into every container. Print it in the response to watch a traffic split.
- **Tagged revisions**
  A tag gives a revision its own URL before it takes any traffic.

<!--
Optional detail slide. The starter app prints K_REVISION in its response: it makes the traffic split visible without anyone editing text. The canary tag sets up the split two slides later.
-->

---

<!-- _class: cards three dive -->

###### Deep dive · minutes 32–40

## Inside Cloud Run

- **Scale to zero**
  No requests, no instances. The first request after idle pays a cold start. `--min-instances 0`
- **Revisions**
  Every deploy creates an immutable revision. Rolling back is a traffic switch. `gcloud run revisions list`
- **The contract**
  Listen on $PORT, keep no local state, start fast. `PORT=8080`

> With request-based billing, an idle service costs nothing for compute.

<!--
Show the Metrics tab: instance count at zero, then send a few requests and watch it rise. Point out the latency of the first request.
-->

---

<!-- _class: dive -->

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

<!-- _class: cards pair dive -->

###### Under the hood · minutes 32–40

## The sandbox around your container

On your laptop a container shares the host kernel. With many tenants on one machine, that is not enough.

- **First generation**
  gVisor, a user-space kernel that intercepts system calls. Fast cold starts, a few system calls missing. `--execution-environment gen1`
- **Second generation**
  A microVM with a real Linux kernel. Full compatibility, faster CPU and network, slower cold starts. `--execution-environment gen2`

> Either way, a sandbox sits between your container and the host kernel.

<!--
Optional detail slide. This closes the loop with the mental model: a container is a process, and Cloud Run wraps that process in one more isolation layer. Leave the setting on default and Cloud Run picks one.
-->

---

<!-- _class: cards pair dive -->

###### Deep dive · minutes 32–40

## Two revisions, one URL

Every request enters through one service URL. Cloud Run decides which revision answers it.

- **50% → Revision v1**
  The version everyone has now
- **50% → Revision v2**
  The change you just deployed

```bash
gcloud run services update-traffic hello \
  --to-revisions REV_1=50,REV_2=50
```

<!--
Attendees change the message, deploy v2, split traffic, then watch the "Who answered" panel on the page show both revisions. This is a canary release in one command.
-->

---

<!-- _class: split rev green -->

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

<!-- _class: facts green -->

###### Wrap-up · minutes 40–45

## Cleanup and next steps

```bash
gcloud run services delete hello --region europe-west1
gcloud artifacts repositories delete workshop --location europe-west1
```

- **Deploy from source**
  Let Cloud Run build the image for you. `gcloud run deploy --source .`
- **Automate the pipeline**
  Build and deploy on every git push with Cloud Build.
- **Add real dependencies**
  Secrets, a database, a custom domain.

<!--
The idle service costs nothing, but the stored image can, so run the cleanup together. End on the one-command deploy as the punchline: it does by itself what the room just did by hand.
-->
