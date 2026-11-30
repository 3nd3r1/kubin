<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/logo.svg">
    <img src="docs/assets/logo.svg" alt="Kubin" width="380">
  </picture>
</p>

<p align="center">Capture a broken Kubernetes cluster with one command and put the link in a ticket, instead of pasting a log dump.</p>

<p align="center"><a href="https://kubin.ender.fi/s/lzzaqohryjoyhxykkjigic5p"><strong>Open a live demo snapshot &rarr;</strong></a></p>

## Demo

![kubin create prints a link; the page lists what is broken first, then the failing api pod's logs and a sidebar of every kind in the cluster](demo/kubin-demo.gif)

## Video

A 3-minute walkthrough on YouTube: [watch it here](https://www.youtube.com/watch?v=4R4l0JQBz2E).

[![Watch the 3-minute Kubin demo on YouTube: one command, kubin create, turns a broken cluster into a link](docs/assets/thumb-demo.jpeg)](https://www.youtube.com/watch?v=4R4l0JQBz2E)

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/3nd3r1/kubin/main/install.sh | sh
```

This installs the `kubin` CLI from the latest release into `/usr/local/bin` (set `KUBIN_INSTALL_DIR` to change it, `KUBIN_VERSION` to pin a version). The server image is `ghcr.io/3nd3r1/kubin`.

## Try it

```sh
git clone https://github.com/3nd3r1/kubin.git
cd kubin
./demo/run.sh
```

The demo needs Docker, kind, kubectl, Go, and curl. It builds and starts Kubin, creates a local cluster with a broken checkout app, and runs `kubin create` for you. Open the URL printed by the script. Kubin listens on port 8080; set `KUBIN_PORT` to use another. To run `kubin create` yourself, use `./demo/setup.sh` instead: it does everything but the snapshot and prints the `export` line that puts `kubin` on your path. `k9s` comes with `nix-shell`. The cluster and server stay running until you remove them with the commands printed at the end.

## What works

`kubin create` captures namespaces, nodes, pods, workloads (Deployments, ReplicaSets, StatefulSets, DaemonSets, Jobs, CronJobs), Services, EndpointSlices, Ingresses, ConfigMaps, volumes and claims, events, and container logs. Kinds you have no RBAC for are skipped with a warning. With no `--server` and no `KUBIN_SERVER`, it uploads to the public instance at `https://kubin.ender.fi`: the first time it prints a summary of what was collected and asks `[y/N]` before uploading, remembering a yes in `<user config dir>/kubin/config.json` (delete that file to be asked again); in non-interactive shells pass `--yes` (which does not save the answer) or set `--server` / `KUBIN_SERVER`. `--namespace` and `--exclude-namespace` narrow the capture, `--no-logs` leaves logs out, `--context` picks the kubeconfig context, `--max-size` (64Mi by default) stops an oversized upload, and `--expire` sets how long the snapshot lives. `kubin delete <url>` removes a snapshot early using the delete token saved locally on upload. Secrets are not collected, and env var values stay out of the snapshot. The snapshot link opens a read-only page. It shows the problems first (pods that need attention, failing workloads, recent warning events), a sidebar with a list per kind and namespace, and detail pages with status, events, logs and YAML.

## What does not

There is no authentication. See [the roadmap](backlog/docs/doc-1%20-%20Direction.md) for planned work and [self-hosting](docs/self-hosting.md) for running the server yourself.

## Development

```sh
nix-shell
backlog board
```

More in [docs/development.md](docs/development.md). The system design is in [docs/architecture.md](docs/architecture.md).

## License

MIT
