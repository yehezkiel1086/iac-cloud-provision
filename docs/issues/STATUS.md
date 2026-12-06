# Issue Tracker

Statuses: `todo` | `in-progress` | `done` | `blocked`

| ID | Title | Phase | Depends on | Status | Notes |
|----|-------|-------|-----------|--------|-------|
| 01 | Bootstrap repository | 1 Infra | - | todo | |
| 02 | OpenTofu: libvirt network + 2 VMs | 1 Infra | 01 | todo | |
| 03 | Ansible base: inventory, common role | 1 Infra | 02 | todo | |
| 04 | Ansible: ufw firewall role | 1 Infra | 03 | todo | |
| 05 | Ansible: Docker role | 1 Infra | 03 | todo | |
| 06 | Ansible: data stack (Postgres/Redis/RabbitMQ) compose | 1 Infra | 04, 05 | todo | |
| 07 | Ansible: Node.js + pm2 frontend runtime | 1 Infra | 03 | todo | |
| 08 | Ansible: nginx reverse proxy | 1 Infra | 04, 07 | todo | |
| 09 | Backend scaffold (clean architecture) | 2 App | 01 | todo | |
| 10 | Backend: auth (register/login/JWT/roles) | 2 App | 09 | todo | |
| 11 | Backend: jobs + applications (user) | 2 App | 10 | todo | |
| 12 | Backend: admin (jobs CRUD, uploads, users+actions) + Redis + RabbitMQ | 2 App | 11 | todo | |
| 13 | Backend: Dockerfile + compose integration | 2 App | 12, 06 | todo | |
| 14 | Frontend scaffold (Next.js + TS + shadcn) | 2 App | 01 | todo | |
| 15 | Frontend: auth pages + route protection | 2 App | 14, 10 | todo | |
| 16 | Frontend: user job board + apply | 2 App | 15, 11 | todo | |
| 17 | Frontend: admin dashboard | 2 App | 16, 12 | todo | |
| 18 | End-to-end deploy (`site.yml`, Makefile, smoke tests) | 3 Release | 08, 13, 17 | todo | |
| 19 | Portfolio documentation | 3 Release | 18 | todo | |

Recommended order: 01 -> 02 -> 03 -> 09/14 (can run in parallel) -> 04..08 -> 10..13 -> 15..17 -> 18 -> 19.
