# Screenshots Checklist

Capture the following screenshots from a live KVM deployment (`http://10.10.10.10`) and save them in `docs/screenshots/`:

| File | What to Capture |
|------|-----------------|
| `login.png` | `/login` page showing email/password form |
| `jobs.png` | `/jobs` page showing published job cards, search bar, and filters |
| `apply.png` | `/jobs/<id>` detail page with the Apply dialog open |
| `admin-jobs.png` | `/admin/jobs` table with publish toggle and actions |
| `admin-users.png` | `/admin/users` expanded row showing user applications and status selector |
| `virsh-list.png` | Terminal output of `virsh list --all` and `virsh net-list --all` |
| `ansible-recap.png` | Terminal output of `ansible-playbook playbooks/site.yml` PLAY RECAP (`changed=0` on second run) |
| `ufw-status.png` | Terminal output of `ansible all -b -m command -a "ufw status verbose"` |
