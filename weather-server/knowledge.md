# Cross-Compose Networking: MCP Server ↔ kafka-go services

## The Problem

The MCP server (`mcp-server`, defined in this repo's `docker-compose.yml`) needed
to call HTTP services that live in a **separate** docker compose project located
at `/home/gatto/src/kafka-go/docker-compose.yml`:

- `go-producer` on port `3000` (publishes coffee orders to Kafka)
- `go-read-redis` on port `3001` (reads stored orders from Redis)

When the MCP server tried to reach them by hostname, it failed with:

> **Erro de conexão:** Não foi possível conectar ao serviço `kafka-go-go-read-redis`
> — o servidor DNS interno não respondeu corretamente (`server misbehaving`)

## Why It Failed

Docker's embedded DNS resolver (`127.0.0.11` inside containers) only resolves
service / container names **for containers that share at least one network**.

Each `docker compose up` creates its own default bridge network, named after the
project directory:

| Compose project | Network            | Containers on it                                              |
| --------------- | ------------------ | ------------------------------------------------------------- |
| `kafka-go`      | `kafka-go_default` | `kafka-go-go-read-redis-1`, `kafka-go-go-producer-1`, kafka, redis, ... |
| `weather-server`| `kong-net`, `shared-services` | `mcp-server`, kong, kong-db, ...                              |

`mcp-server` was not attached to `kafka-go_default`, so the internal DNS had no
record for any kafka-go service. The lookup failed → "server misbehaving".

There was also a small typo in `.env` (`http:` instead of `http://` for the
producer URL), but the root cause was the missing network membership.

## How Docker Compose Networking Works (short version)

- Each compose project gets a default bridge network: `<project>_default`.
- Inside that network, Docker registers every service under several names you
  can use as a hostname:
  - the **service name** from `docker-compose.yml` (e.g. `go-read-redis`)
  - the **container name** (e.g. `kafka-go-go-read-redis-1`)
  - any explicit `aliases:` you define
- A container can be attached to **multiple networks**. It will resolve names
  from all of them.
- To reference a network created by another compose project, declare it as
  `external: true` and point to the actual docker network name.

## The Fix

We attached `mcp-server` to the kafka-go project's network as an external
network, and switched the URLs to use the compose **service names**.

### 1. `docker-compose.yml` — declare the external network

```yaml
networks:
  kong-net:
    driver: bridge
  shared-services:
    external: true
  kafka-go-net:
    external: true
    name: kafka-go_default   # actual network name from `docker network ls`
```

### 2. `docker-compose.yml` — attach `mcp-server` to it

```yaml
services:
  mcp-server:
    # ...
    networks:
      - kong-net
      - shared-services
      - kafka-go-net
```

### 3. `.env` — use compose service names, not container names

```env
COFFEE_PRODUCER_URL=http://go-producer:3000
COFFEE_REDIS_URL=http://go-read-redis:3001
```

Service names work because Docker auto-creates an alias for them on the
network. Container names (with the `-1` suffix added by compose) would also
work, but service names are stabler — they don't depend on replica indexes.

### 4. Apply the change

```bash
docker compose up -d --force-recreate mcp-server
```

`--force-recreate` is needed so the container is recreated with the new network
attachments; a plain `up -d` will see the service definition unchanged at the
image level and skip it.

## Verification

From inside the MCP container:

```bash
docker exec mcp-server nslookup go-read-redis
docker exec mcp-server wget -qO- http://go-read-redis:3001/
```

A `404 Not Found` from `wget` is a **success signal** here — it means DNS
resolved, TCP connected, and the service responded. The 404 only says `/` is
not a registered route on that service.

## Prerequisites & Gotchas

- The kafka-go compose project must be **up** before the weather-server compose
  starts, otherwise the external network `kafka-go_default` won't exist and
  `docker compose up` will error out.
- If kafka-go is renamed or moved to a different directory, the auto-generated
  network name changes (`<dir>_default`). Update the `name:` field
  accordingly, or pin a fixed network name in kafka-go's compose file.
- The reverse direction (kafka-go services calling `mcp-server`) is **not**
  enabled by this change. To allow that, attach the kafka-go services to a
  shared network as well, or define one neutral external network that both
  projects join.

## Alternative Approaches Considered

1. **`host.docker.internal` + published ports** — works because kafka-go
   publishes `3000:3000` and `3001:3001`. Requires
   `extra_hosts: ["host.docker.internal:host-gateway"]` on Linux. Routes
   traffic out to the host and back in, which is wasteful for container-to-
   container calls on the same machine.
2. **One shared external network for both projects** — cleanest long-term, but
   requires editing the kafka-go compose file too. We didn't want to touch
   that project.

We picked the chosen approach because it keeps traffic on the docker bridge
and required changes only in this repo.
