#!/usr/bin/env python3
"""Create the project's GitHub issues, labels and milestones from docs/issues/*.md.

Requirements: GitHub CLI (`gh`) authenticated (`gh auth login`), run inside the repo clone
(or pass --repo OWNER/NAME). Python 3.8+, no third-party packages.

Idempotent: issues are matched by the "[ISSUE-NN]" title prefix, so re-running only
creates what is missing. Dependencies are rewritten to real issue numbers (#N).

Usage:
  python3 scripts/create-github-issues.py --dry-run
  python3 scripts/create-github-issues.py
  python3 scripts/create-github-issues.py --repo me/jobboard --assignee @me
"""
import argparse, json, re, subprocess, sys, tempfile
from pathlib import Path

ISSUES_DIR = Path(__file__).resolve().parent.parent / "docs" / "issues"

LABEL_COLORS = {
    "setup": "6f42c1", "infra": "0e8a16", "opentofu": "5319e7", "ansible": "ee0000",
    "security": "b60205", "docker": "0db7ed", "nginx": "009639", "backend": "00add8",
    "go": "00add8", "auth": "fbca04", "admin": "d93f0b", "frontend": "1d76db",
    "integration": "c5def5", "docs": "0075ca",
}
MILESTONE_DESC = {
    "Phase 1: Infra": "OpenTofu + Ansible provisioning of 2 KVM VMs",
    "Phase 2: App": "Go/Gin backend and Next.js frontend",
    "Phase 3: Release": "End-to-end deploy and portfolio docs",
}


def gh(args, check=True):
    cmd = ["gh"] + args
    res = subprocess.run(cmd, capture_output=True, text=True)
    if check and res.returncode != 0:
        sys.exit(f"gh failed: {' '.join(cmd)}\n{res.stderr}")
    return res.stdout.strip()


def parse(path):
    text = path.read_text()
    m = re.match(r"---\n(.*?)\n---\n(.*)", text, re.S)
    if not m:
        sys.exit(f"{path}: missing frontmatter")
    meta = {}
    for line in m.group(1).splitlines():
        k, _, v = line.partition(":")
        meta[k.strip()] = v.strip().strip('"')
    meta["labels"] = [x.strip() for x in meta.get("labels", "").split(",") if x.strip()]
    meta["depends"] = [x.strip() for x in meta.get("depends", "").split(",") if x.strip()]
    meta["body"] = m.group(2).strip()
    return meta


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--repo", help="OWNER/NAME (default: repo of the current directory)")
    ap.add_argument("--assignee", help="assign every issue, e.g. @me")
    ap.add_argument("--dry-run", action="store_true")
    a = ap.parse_args()

    issues = [parse(p) for p in sorted(ISSUES_DIR.glob("[0-9][0-9]-*.md"))]
    if not issues:
        sys.exit(f"no issue files in {ISSUES_DIR}")

    if not a.dry_run:
        gh(["auth", "status"])
    repo = a.repo or (gh(["repo", "view", "--json", "nameWithOwner", "-q", ".nameWithOwner"])
                      if not a.dry_run else "OWNER/REPO")
    print(f"Repository: {repo}{'  (dry run)' if a.dry_run else ''}")

    # labels
    labels = sorted({l for i in issues for l in i["labels"]})
    for l in labels:
        print(f"label     {l}")
        if not a.dry_run:
            gh(["label", "create", l, "--color", LABEL_COLORS.get(l, "ededed"), "--force",
                "--repo", repo])

    # milestones
    milestones = sorted({i["milestone"] for i in issues})
    existing_ms = set()
    if not a.dry_run:
        out = gh(["api", f"repos/{repo}/milestones?state=all&per_page=100", "--paginate"])
        existing_ms = {m["title"] for m in json.loads(out)} if out else set()
    for ms in milestones:
        print(f"milestone {ms}{'  (exists)' if ms in existing_ms else ''}")
        if not a.dry_run and ms not in existing_ms:
            gh(["api", f"repos/{repo}/milestones", "-X", "POST", "-f", f"title={ms}",
                "-f", f"description={MILESTONE_DESC.get(ms, '')}"])

    # existing issues -> number map by [ISSUE-NN] prefix
    numbers = {}
    if not a.dry_run:
        out = gh(["issue", "list", "--state", "all", "--limit", "500", "--json", "number,title",
                  "--repo", repo])
        for it in json.loads(out or "[]"):
            m = re.match(r"\[ISSUE-(\d\d)\]", it["title"])
            if m:
                numbers[m.group(1)] = it["number"]

    fake = 0
    for i in sorted(issues, key=lambda x: x["id"]):
        iid, title = i["id"], f"[ISSUE-{i['id']}] {i['title']}"
        if iid in numbers:
            print(f"skip      {title} (#{numbers[iid]} exists)")
            continue
        missing = [d for d in i["depends"] if d not in numbers and not a.dry_run]
        if missing:
            sys.exit(f"{title}: dependency {missing} has no issue yet (check ordering)")
        if a.dry_run:
            fake += 1
            numbers[iid] = fake
        dep_txt = ", ".join(f"#{numbers[d]}" for d in i["depends"]) or "none"
        header = (f"**Depends on:** {dep_txt}  \n**Milestone:** {i['milestone']}\n\n"
                  f"> Agent: run `/work-issue {{number}}` in Antigravity to implement this issue.\n\n")
        print(f"create    {title}  labels={i['labels']}  depends={dep_txt}")
        if a.dry_run:
            continue
        body = header + i["body"]
        with tempfile.NamedTemporaryFile("w", suffix=".md", delete=False) as tf:
            tf.write(body)
            tmp = tf.name
        cmd = ["issue", "create", "--repo", repo, "--title", title, "--body-file", tmp,
               "--milestone", i["milestone"]]
        for l in i["labels"]:
            cmd += ["--label", l]
        if a.assignee:
            cmd += ["--assignee", a.assignee]
        url = gh(cmd)
        num = int(url.rstrip("/").split("/")[-1])
        numbers[iid] = num
        # replace the {number} placeholder now that the number is known
        with open(tmp, "w") as tf:
            tf.write(body.replace("{number}", str(num)))
        gh(["issue", "edit", str(num), "--repo", repo, "--body-file", tmp])
        print(f"          -> {url}")

    print("\nDone. Suggested next step: create a GitHub Project board and add these issues,")
    print("or just run `/next-issue` in Antigravity.")


if __name__ == "__main__":
    main()
