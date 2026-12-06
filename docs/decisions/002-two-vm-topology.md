# ADR 002: Two-VM Topology (`edge` and `data`)

- **Status:** Accepted
- **Context:** A single VM running everything works for toy demos but does not exercise network segmentation or inter-host firewalling.
- **Decision:** Split the stack across two VMs on an isolated NAT network (`10.10.10.0/24`):
  - **VM1 (`edge`, `10.10.10.10`):** Public entrypoint (Nginx + Next.js).
  - **VM2 (`data`, `10.10.10.11`):** Private application & data tier (Go API, PostgreSQL, Redis, RabbitMQ).
- **Consequences:**
  - Realistic DMZ-to-private-tier `ufw` rules: port `8080` on `data` is open only to `10.10.10.10`, and SSH on `data` is restricted to the host (`10.10.10.1`) and `edge`.
  - Slightly higher host RAM requirement (~6 GB combined) than a single VM.
