<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="Design/logo/logo-dark.svg">
    <img src="Design/logo/logo-light.svg" alt="DockDeck" width="360">
  </picture>
</p>

<p align="center">A self-hosted web dashboard for the Docker containers on your machine.</p>

<p align="center">
  <img src="https://img.shields.io/badge/Vue-3-0A5A9C?style=flat-square&logo=vuedotjs&logoColor=white" alt="Vue 3">
  <img src="https://img.shields.io/badge/TypeScript-6-0A5A9C?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript 6">
  <img src="https://img.shields.io/badge/Go-1.27-0A5A9C?style=flat-square&logo=go&logoColor=white" alt="Go 1.27">
  <img src="https://img.shields.io/badge/MySQL-8.4-0A5A9C?style=flat-square&logo=mysql&logoColor=white" alt="MySQL 8.4">
  <img src="https://img.shields.io/badge/Docker-Compose-0A5A9C?style=flat-square&logo=docker&logoColor=white" alt="Docker Compose">
</p>

![DockDeck container list (design)](Design/screens/container-list.png)

<p align="center"><sub>Figma design. The app is still being built towards it.</sub></p>

## Status

DockDeck is in active development.

| Feature | State |
| :--- | :--- |
| Login with hashed passwords and JWT | Available |
| List of all containers with their state | Available |
| Start, stop and restart | Buttons in place, backend routes pending |
| Health status | Planned |
| CPU, RAM and log analysis | Planned |

## Getting started

You need Docker with Docker Compose.

**1. Clone and configure**

```bash
git clone https://github.com/AdyanMidzic08/DockDeck.git
cd DockDeck

cat > .env <<EOF
DB_NAME=dockdeck
DB_USER=dockdeck
DB_PASSWORD=$(openssl rand -hex 16)
JWT_SECRET=$(openssl rand -hex 32)
EOF
```

**2. Start**

```bash
docker compose up -d --build
```

**3. Create a user**

```bash
read -rs PASSWORD   # type a password, then press Enter
printf '%s' "$PASSWORD" | docker compose run --rm -T backend go run ./cmd/createuser admin
unset PASSWORD
```

Open [http://localhost:5173](http://localhost:5173) and sign in as `admin`. The interface is in German.

## Architecture

```mermaid
flowchart LR
  Browser --> Frontend["Frontend<br>Vue 3 · Vite"]
  Frontend -- /api --> Backend["Backend<br>Go"]
  Backend --> MySQL[(MySQL)]
  Backend --> Docker[Docker Engine]
```

Docker is the only source of container state. MySQL does not store the container list.

| Method | Route | Auth | Purpose |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/login` | none | Returns a token, valid for 24 hours |
| `GET` | `/api/containers` | Bearer token | Lists all containers |

## Security

> [!WARNING]
> The backend mounts `/var/run/docker.sock`, which is equivalent to root access on the host.
> The web interface is bound to `127.0.0.1`. Do not expose it to a network you do not trust.

## Development

| Directory | Commands |
| :--- | :--- |
| `Frontend/` | `npm ci`, `npm run dev`, `npm run build` |
| `Backend/` | `go vet ./...`, `go test ./...`, `go build ./...` |

`docker compose watch` syncs and rebuilds on changes.

## Design

The interface was designed in Figma, in light and dark. Colors, typography and components are
documented in [Design/README.md](Design/README.md).
