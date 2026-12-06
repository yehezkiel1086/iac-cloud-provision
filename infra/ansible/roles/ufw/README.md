# Role: `ufw`

Configures `ufw` with a deny-by-default incoming policy, applies data-driven firewall rules (`ufw_rules`), enables logging, and enables `ufw` last (after SSH rules are in place).

## Variables

- `ufw_default_incoming` (default: `deny`)
- `ufw_default_outgoing` (default: `allow`)
- `ufw_logging` (default: `low`)
- `ufw_rules`: list of `{ port, proto, from_ip, comment, rule }`
- `ufw_manage_docker_user_chain` (default: `false`): when `true`, templates `/etc/ufw/after.rules` with `DOCKER-USER` chain rules.
- `ufw_docker_user_rules`: list of `{ port, proto, from_ip }` used when `ufw_manage_docker_user_chain` is `true`.

## Docker-bypasses-ufw Caveat & Mitigation

Docker manipulates `iptables` directly (`DOCKER` chain in the `nat` and `filter` tables), which is evaluated before `ufw`'s `INPUT` chain. As a result, **any container port published to `0.0.0.0` bypasses `ufw` rules**.

This project mitigates that risk in two ways:
1. **Bind only required ports to a specific IP:** Only the Go backend (`8080`) is published on the `data` VM, and it is bound strictly to `10.10.10.11:8080` (never `0.0.0.0:8080`).
2. **Keep internal services unexposed:** PostgreSQL (`5432`), Redis (`6379`), and RabbitMQ (`5672`, `15672`) do not publish ports to the host at all; they communicate only over the internal Docker bridge network.

For defense-in-depth, you can optionally set `ufw_manage_docker_user_chain: true` to filter published container traffic in the `DOCKER-USER` chain via `/etc/ufw/after.rules`.
