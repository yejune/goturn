# Goturn

Quick Cloudflare Tunnel manager for local development.

## Installation

```bash
# Requires cloudflared
brew install cloudflared

# Build & Install
cd ~/Work/goturn
make install
```

## Usage

1. Create `goturn.yaml` (or `~/.goturn.yaml`):

```yaml
tunnels:
  - name: hae
    url: https://hae.test

  - name: caniid
    url: https://caniid.test
```

2. Run:

```bash
goturn
```

3. Output:

```
Starting 2 tunnel(s)...

[hae] Tunnel ready: https://random-words.trycloudflare.com
[caniid] Tunnel ready: https://other-random.trycloudflare.com

============================================================
Tunnel URLs:
------------------------------------------------------------
  hae             https://random-words.trycloudflare.com
                  → https://hae.test
  caniid          https://other-random.trycloudflare.com
                  → https://caniid.test
============================================================

Press Ctrl+C to stop all tunnels
```

## Options

```bash
goturn -c /path/to/config.yaml  # Custom config file
goturn --version                # Show version
```
