# ADR 003: Backend in Docker Compose vs Frontend on pm2

- **Status:** Accepted
- **Context:** The backend depends on PostgreSQL, Redis, and RabbitMQ, whereas the Next.js frontend is a standalone Node.js process behind Nginx.
- **Decision:** Run the Go backend alongside PostgreSQL, Redis, and RabbitMQ in **Docker Compose** on VM2 (`data`), and run the Next.js standalone build natively under **pm2** on VM1 (`edge`).
- **Consequences:**
  - Data services and the Go API share a private `jobboard_internal` Docker bridge network without exposing DB/cache/broker ports to the host.
  - Next.js runs with minimal overhead on VM1 (`127.0.0.1:3000`) and reloads cleanly via `pm2 startOrReload` with systemd startup persistence.
  - Demonstrates both container-based and host/systemd/pm2-based deployment patterns in one portfolio project.
