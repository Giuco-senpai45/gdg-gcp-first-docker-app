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

## Step 0: setup

Open [Cloud Shell](https://shell.cloud.google.com), then:

```bash
git clone https://github.com/Giuco-senpai45/gdg-gcp-first-docker-app
cd gdg-gcp-first-docker-app
gcloud config set project YOUR_PROJECT_ID
./setup.sh
export REPO=europe-west1-docker.pkg.dev/$GOOGLE_CLOUD_PROJECT/workshop
```

`setup.sh` enables Cloud Run, Artifact Registry and Cloud Build, creates an
image repository called `workshop`, and lets Docker push to it. Cloud Build is
the plan B for Step 2.

Would you rather keep the settings in a file? `.env.example` holds the
project, the region and `$REPO`. Use it in place of the `gcloud config set
project` and `export REPO` lines above, before `./setup.sh`:

```bash
cp .env.example .env
nano .env        # put your project ID in
source .env
```

Run `source .env` again in every new Cloud Shell tab.

## Step 1: an image and a container

Create a file named `Dockerfile`:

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

Build it and run it:

```bash
docker build -t hello .
docker run -d --name hello -p 8080:8080 hello
```

Click **Web Preview → Preview on port 8080** in the Cloud Shell toolbar.

Stuck? `git checkout origin/step-3-multi-stage -- Dockerfile` gives you this
file.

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

### Why the Dockerfile looks like this

- **Two stages.** The first `FROM` brings the Go compiler and weighs about
  1 GB. The second one is what ships. `COPY --from=build` carries one file
  across, the compiled binary, and the rest of the first stage is left behind.
- **`go.mod` before the rest.** Each instruction is a layer, and Docker reuses
  a layer until its input changes. Dependencies change rarely and code changes
  often, so the dependencies are copied and downloaded first.

```bash
docker images hello       # about 20 MB
docker history hello      # the layers of the image that ships
```

Change one line in `main.go`, build again and look for `CACHED` in the output.

## Step 2: ship it

```bash
docker tag hello $REPO/hello:v1
docker push $REPO/hello:v1

gcloud run deploy hello --image $REPO/hello:v1 \
  --region europe-west1 --allow-unauthenticated
```

Open the URL that `gcloud` prints. The page now shows a real revision name.

Does `docker push` stop with `connect: connection refused`? Cloud Shell could
not reach the registry; your login and project are fine. Plan B: Cloud Build
builds the image from this folder and pushes it from inside Google Cloud.

```bash
gcloud builds submit --tag $REPO/hello:v1
```

Wait for `STATUS: SUCCESS`, then run the same `gcloud run deploy`. Without a
pushed image the deploy fails with `Image ... not found`.

## Step 3: two revisions, one URL

Change the `message` constant in `main.go`, then build and push version 2:

```bash
docker build -t $REPO/hello:v2 .
docker push $REPO/hello:v2
```

Push refused again? Plan B: `gcloud builds submit --tag $REPO/hello:v2`.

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

Stuck? `git checkout origin/step-4-second-revision -- main.go` changes the
message for you.

## Cleanup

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
| `docker push` says `connect: connection refused` | Cloud Shell cannot reach the registry. Use plan B from Step 2: `gcloud builds submit --tag $REPO/hello:v1`. |
| Deploy fails: `Image ... not found` | The image never reached the registry. Push it, or run plan B, before you deploy. |
| `gcloud builds submit` says `PERMISSION_DENIED` | Cloud Build was enabled moments ago. Wait two minutes and run it again. |
| The page never changes revision | No traffic split is active. Check `gcloud run services describe hello`. |
| `docker stop` takes 10 seconds | The Dockerfile uses shell form (`CMD ./server`), so the server is not PID 1 and never receives `SIGTERM`. |