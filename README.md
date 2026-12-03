# First Docker app on Google Cloud in 45 minutes

A hands-on workshop. You put a small Go web service in a container, push the
image to Artifact Registry, run it on Cloud Run, and split traffic between two
versions of it. Everything happens in Cloud Shell, so there is nothing to
install.

## What you need

- A Google account.
- A Google Cloud project with billing enabled. Create it before the session.
- A laptop with a modern browser.

## The app

`main.go` is one file of Go, standard library only. It describes the
container it runs in:

| Route | What it does |
| --- | --- |
| `/` | A page, compiled into the binary with `//go:embed`. |
| `/stats` | Revision, instance ID, uptime and how the Go runtime sees its CPUs. |
| `/burst?n=10000` | Starts `n` goroutines, releases them at once, sums their results over a channel. |

On `SIGTERM` it finishes the requests in flight, logs a goodbye and exits.

## Step 0: setup (before minute 0)

Open [Cloud Shell](https://shell.cloud.google.com), then:

```bash
git clone https://github.com/Giuco-senpai45/gdg-gcp-first-docker-app
cd gdg-gcp-first-docker-app
gcloud config set project YOUR_PROJECT_ID
./setup.sh
export REPO=europe-west1-docker.pkg.dev/$GOOGLE_CLOUD_PROJECT/workshop
```

`setup.sh` enables Cloud Run and Artifact Registry, creates an image
repository called `workshop`, and lets Docker push to it.

Would you rather keep the settings in a file? `.env.example` holds the
project, the region and `$REPO`. Use it in place of the `gcloud config set
project` and `export REPO` lines above, before `./setup.sh`:

```bash
cp .env.example .env
nano .env        # put your project ID in
source .env
```

Run `source .env` again in every new Cloud Shell tab.

## Step 1: a first image and a first container (minutes 5–15)

Create a file named `Dockerfile`:

```dockerfile
FROM golang:1.27
WORKDIR /app
COPY . .
RUN go build -o server .
CMD ["./server"]
```

Build it and run it:

```bash
docker build -t hello .
docker run -d --name hello -p 8080:8080 hello
```

Click **Web Preview → Preview on port 8080** in the Cloud Shell toolbar.

Stuck? `git checkout step-1-first-image`

### Under the hood: a container is a process

```bash
docker top hello                                  # the server, seen from the host
PID=$(docker inspect -f '{{.State.Pid}}' hello)
sudo ls -l /proc/$PID/ns                          # the namespaces it lives in
docker run --rm alpine uname -r                   # same kernel inside and outside
docker stop hello                                 # sends SIGTERM: read the logs
docker logs hello
docker rm hello
```

## Step 2: layers and the build cache (minutes 15–22)

```bash
docker history hello
```

Each instruction is a layer. Change one line in `main.go` and build again:
`go build` runs from scratch, because `COPY . .` changed and everything after
it is rebuilt. Put what changes least first:

```dockerfile
FROM golang:1.27
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go build -o server .
CMD ["./server"]
```

Build twice and watch for `CACHED` in the output.

Stuck? `git checkout step-2-layer-cache`

## Step 3: multi-stage build (minutes 15–22)

Build with the toolchain, ship without it:

```dockerfile
# Stage 1: build with the full Go toolchain
FROM golang:1.27 AS build
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server .

# Stage 2: ship only the static binary
FROM gcr.io/distroless/static-debian12
COPY --from=build /server /server
CMD ["/server"]
```

```bash
docker build -t hello:slim .
docker images hello
```

Compare the two sizes.

Stuck? `git checkout step-3-multi-stage`

## Step 4: ship it (minutes 22–32)

```bash
docker tag hello:slim $REPO/hello:v1
docker push $REPO/hello:v1

gcloud run deploy hello --image $REPO/hello:v1 \
  --region europe-west1 --allow-unauthenticated
```

Open the URL that `gcloud` prints. The page now shows a real revision name.

## Step 5: two revisions, one URL (minutes 32–40)

Change the `message` constant in `main.go`, then build and push version 2:

```bash
docker build -t $REPO/hello:v2 .
docker push $REPO/hello:v2
```

Deploy it without sending it any traffic. The tag gives it a URL of its own:

```bash
gcloud run deploy hello --image $REPO/hello:v2 \
  --region europe-west1 --no-traffic --tag canary
```

Now send half of the traffic to it and watch the **Who answered** panel on
the page:

```bash
gcloud run services update-traffic hello \
  --region europe-west1 --to-tags canary=50
```

When you are happy with version 2:

```bash
gcloud run services update-traffic hello --region europe-west1 --to-latest
```

Stuck? `git checkout step-4-second-revision` has the changed message.

## Cleanup (minutes 40–45)

An idle Cloud Run service costs nothing for compute, but stored images can.

```bash
./cleanup.sh
```

## When it does not work

| Symptom | Likely cause |
| --- | --- |
| Deploy fails: the container did not listen on the port | The server binds to `127.0.0.1` or ignores `$PORT`. Listen on `0.0.0.0:$PORT`. |
| `exec format error` in the Cloud Run logs | The image was built on an ARM laptop. Cloud Run needs `linux/amd64`. Build in Cloud Shell or pass `--platform linux/amd64`. |
| `docker push` is denied | `setup.sh` did not run, or `$REPO` is not set in this shell. Run `source .env`, or paste the `export REPO` line again. |
| The page never changes revision | No traffic split is active. Check `gcloud run services describe hello`. |
| `docker stop` takes 10 seconds | The Dockerfile uses shell form (`CMD ./server`), so the server is not PID 1 and never receives `SIGTERM`. |

## For the instructor

- **Branches.** `main` is the starting point and has no Dockerfile. Each
  `step-*` branch adds one commit on top of the previous one, so anyone who
  falls behind can check out the next checkpoint.
- **Slides.** `slides/slides.md` is a [Marp](https://marp.app) deck. Open it
  in VS Code with the Marp extension, or export it:

  ```bash
  npx @marp-team/marp-cli slides/slides.md --pdf --allow-local-files
  ```

  The diagrams are plain HTML and CSS inside the Markdown, so they need no
  extra files. The two logos are images: put `gdg-mark.png` and
  `gdg-on-campus-ubb.png` in `slides/assets/`. Without `--allow-local-files`
  the export leaves them out.

- **Timing.** The slides marked *Under the hood* are optional. Pick two or
  three; all of them do not fit in 45 minutes.
- **Before the session.** Run every command in this file in a fresh Cloud
  Shell. The `/proc/$PID/ns` commands and `GOMAXPROCS` under `--cpus` in
  particular were not tested in Cloud Shell when this repo was written.
