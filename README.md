<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/logo.svg">
    <img src="docs/assets/logo.svg" alt="Kubin" width="380">
  </picture>
</p>

<p align="center">Capture a broken Kubernetes cluster with one command and put the link in a ticket, instead of pasting a log dump.</p>

<p align="center"><a href="https://kubin.ender.fi"><strong>Try it live at kubin.ender.fi &rarr;</strong></a></p>

## Demo

![kubin create prints a link; the page lists what is broken first, then the failing api pod's logs and a sidebar of every kind in the cluster](demo/kubin-demo.gif)

## Video

A 3-minute walkthrough on YouTube: [watch it here](https://www.youtube.com/watch?v=4R4l0JQBz2E).

[![Watch the 3-minute Kubin demo on YouTube: one command, kubin create, turns a broken cluster into a link](docs/assets/thumb-demo.jpeg)](https://www.youtube.com/watch?v=4R4l0JQBz2E)

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/3nd3r1/kubin/main/install.sh | sh
```

This installs the `kubin` CLI from the latest release into `/usr/local/bin` (set `KUBIN_INSTALL_DIR` to change it, `KUBIN_VERSION` to pin a version). Or run it directly with Nix:

```sh
nix run github:3nd3r1/kubin -- create
```

The server image is `ghcr.io/3nd3r1/kubin` (see [docs/self-hosting.md](docs/self-hosting.md)).

## Usage

```sh
kubin create
kubin delete <url>
```

- Captures cluster resources, events, and container logs. Kinds without RBAC access are skipped with a warning.
- Secrets and container env var values are excluded.
- Uploads to `https://kubin.ender.fi` by default (prompts before the first upload). Set `--server` or `KUBIN_SERVER` to use your own server.
- Run `kubin create --help` for filtering, size limit, and expiry flags.

## Try it

Run a local demo with a broken sample app (needs Docker, kind, kubectl, Go, and curl):

```sh
git clone https://github.com/3nd3r1/kubin.git
cd kubin
./demo/run.sh
```

This starts Kubin on port 8080 (`KUBIN_PORT` to override), creates a local kind cluster, and runs `kubin create`. Use `./demo/setup.sh` instead if you want to run `kubin create` yourself. Both scripts print cleanup commands at the end.

## Development

```sh
nix-shell
backlog board
```

More in [docs/development.md](docs/development.md). The system design is in [docs/architecture.md](docs/architecture.md).

## License

MIT
