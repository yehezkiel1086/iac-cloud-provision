# Architecture

## Backend Image Delivery (Without a Public Registry)

**Choice:** Build on the controller, export via `docker save | gzip`, copy to VM2 (`data`) with Ansible, and load into Docker via `community.docker.docker_image_load` (Option A).

### Why Option A
- **No external registry dependency:** The local KVM environment (`10.10.10.0/24`) stays self-contained without needing Docker Hub credentials or running a separate registry container.
- **Fast, reproducible builds:** `task backend-image` builds the static Go binary once on the controller, tags it with the git short SHA (`backend_image_tag`), and produces a small (~25–30 MB compressed) tarball at `infra/ansible/.artifacts/jobboard-backend.tar.gz`.
- **Clean target VM:** VM2 (`data`) does not need Go toolchains or source code synced to it; it only runs the minimal Alpine runtime image.
