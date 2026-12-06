# Operations Runbook

## Redeploy Applications

```bash
# Rebuild backend Docker image and redeploy on VM2 (data)
task redeploy-backend

# Rebuild Next.js standalone bundle and reload pm2 on VM1 (edge)
task redeploy-frontend

# Full Ansible converge across both VMs
task deploy
```

## View Logs

### Backend & Data Stack (VM2 `data`, `10.10.10.11`)

```bash
ssh ubuntu@10.10.10.11
cd /opt/jobboard
docker compose logs -f backend
docker compose logs -f --tail=100 postgres redis rabbitmq
```

### Frontend & Nginx (VM1 `edge`, `10.10.10.10`)

```bash
ssh ubuntu@10.10.10.10
pm2 status
pm2 logs jobboard-web --lines 100
sudo tail -f /var/log/nginx/access.log /var/log/nginx/error.log
```

## Common pm2 & Docker Compose Commands

```bash
# On edge (VM1)
pm2 reload jobboard-web --update-env
pm2 restart jobboard-web
pm2 save

# On data (VM2)
cd /opt/jobboard
docker compose ps
docker compose restart backend
```

## Backup & Restore PostgreSQL

### Manual Backup

```bash
ssh ubuntu@10.10.10.11 \
  "docker exec jobboard-postgres-1 pg_dump -U jobboard jobboard | gzip" > jobboard-backup-$(date +%F).sql.gz
```

*(Optional automated daily cron backups can be enabled by setting `data_stack_backup_enabled: true` in Ansible vars.)*

### Restore

```bash
gunzip -c jobboard-backup-YYYY-MM-DD.sql.gz | \
  ssh ubuntu@10.10.10.11 "docker exec -i jobboard-postgres-1 psql -U jobboard -d jobboard"
```

## Rotate Secrets

1. Edit the encrypted vault:
   ```bash
   ansible-vault edit infra/ansible/group_vars/all/vault.yml
   ```
2. Re-run `data_stack` to render `/opt/jobboard/.env` and restart containers:
   ```bash
   cd infra/ansible && ansible-playbook playbooks/site.yml --tags data_stack
   ```
3. Note: rotating `vault_db_password` after initial Postgres initialization requires running `ALTER USER jobboard WITH PASSWORD '...';` inside `jobboard-postgres-1` before updating `.env`.

## Destroy & Recreate From Scratch

```bash
# Prompts for confirmation before running tofu destroy
task down

# Provision fresh VMs, configure, deploy, and smoke test
task up
```
