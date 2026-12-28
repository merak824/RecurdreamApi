"""Build a candidate in a disposable checkout. Only publish from trusted main tooling."""
import hashlib
import json
import os
import re
import subprocess
import sys
import tarfile
from pathlib import Path

REPO = "merak824/RecurdreamApi"
UPSTREAM = "Wei-Shaw/sub2api"
BRANCH = "release/rd"
VERSION = "backend/cmd/server/VERSION"
MAIN = "refs/remotes/origin/main"
TIP = "refs/remotes/origin/" + BRANCH
CANDIDATE = "refs/heads/rd-candidate"
BASE = r"(?:0|[1-9]\d{0,8})\.(?:0|[1-9]\d{0,8})\.(?:0|[1-9]\d{0,8})"
RD = BASE + r"-rd\.[1-9]\d{0,8}"
SQL = "backend/migrations"
# Last systemd installation before the first rd/v* tag (0.2.32-rd.2).
FIRST_BASELINE = "65b79113c5ef25bc62e919280eb3d9a188fbd7e5"
# Only reviewed additions, keyed by full path and the SHA-256 of the Git blob contents.
# Record the compatibility evidence in the reviewing PR. Never approve edits/deletions here.
REVIEWED_ADDITIONS = {
    # PostgreSQL 16: 254 only widens the size constraint. Checked old writes,
    # upgrade with existing usage, 8K, video exemptions, rollback and fresh install.
    "backend/migrations/254_allow_8k_image_usage.sql":
        "98b5ea7a0c04d0186d6969432a425321ac02dfea9d3a39584b131552f02ac968",
}
MARKER = "<!-- rd-release-review:v1 "
BOT = "github-actions[bot]"
REPORT_LIMIT = 80


class ReviewRequired(RuntimeError):
    def __init__(self, conflicts, migrations):
        self.report = {"conflicts": conflicts, "migrations": migrations}
        super().__init__("Merge stopped. Review changed or potentially incompatible files: "
                         + repr(self.report))


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def git(*args):
    return subprocess.check_output(["git", *args], encoding="utf-8").strip()


def ref(name):
    result = subprocess.run(["git", "rev-parse", "--verify", "--quiet", name + "^{commit}"],
                            capture_output=True, text=True, check=False)
    require(result.returncode in (0, 1), "Cannot resolve " + name)
    return result.stdout.strip()


def ancestor(a, b):
    rc = subprocess.run(["git", "merge-base", "--is-ancestor", a, b]).returncode
    require(rc in (0, 1), "Cannot compare commits")
    return rc == 0


def api(path, *, method="POST", **body):
    cmd = ["gh", "api", "repos/" + REPO + "/" + path]
    if body:
        cmd += ["--method", method, "--input", "-"]
    return json.loads(subprocess.check_output(cmd, input=json.dumps(body).encode() if body else None))


def releases():
    pages = json.loads(subprocess.check_output(
        ["gh", "api", "--paginate", "--slurp", "repos/" + REPO + "/releases?per_page=100"]))
    return [r for page in pages for r in page if re.fullmatch("rd/v" + RD, r["tag_name"])]


def version_key(v):
    require(re.fullmatch(RD, v), "Invalid RD version " + v)
    return tuple(map(int, v.replace("-rd.", ".").split(".")))


def latest(items):
    return max((r["tag_name"][4:] for r in items if not r["draft"] and not r["prerelease"]),
               key=version_key, default="")


def upstream():
    r = json.loads(subprocess.check_output(["gh", "api", "repos/" + UPSTREAM + "/releases/latest"]))
    tag = r["tag_name"]
    require(not r["draft"] and not r["prerelease"] and re.fullmatch("v" + BASE, tag),
            "Expected a stable upstream release")
    git("fetch", "--no-tags", "https://github.com/" + UPSTREAM + ".git", "refs/tags/" + tag)
    sha = ref("FETCH_HEAD")
    require(git("show", sha + ":" + VERSION) == tag[1:], "Upstream VERSION mismatch")
    return tag[1:], sha


def diff_fields(*args):
    raw = subprocess.check_output(["git", "diff", "-z", *args])
    return [name.decode("utf-8", errors="replace") for name in raw.split(b"\0") if name]


def merge(sha, baseline):
    if ancestor(sha, "HEAD"):
        return
    result = subprocess.run(["git", "merge", "--no-ff", "--no-commit", sha])
    conflicts = diff_fields("--name-only", "--diff-filter=U")
    if result.returncode != 0 and not (result.returncode == 1 and conflicts and ref("MERGE_HEAD")):
        result.check_returncode()  # Git/infrastructure errors must not be memoized as conflicts.
    if VERSION in conflicts:
        git("restore", "--source=HEAD", "--staged", "--worktree", "--", VERSION)
    # Apply only the two existing policies even when several files conflict together.
    git("restore", "--source=" + MAIN, "--staged", "--worktree", "--", ".github/workflows")
    remaining = diff_fields("--name-only", "--diff-filter=U")
    if remaining:
        try:
            # The index already contains cleanly merged migrations, even on a code conflict.
            raise ReviewRequired(remaining, migration_risks(baseline, None))
        finally:
            git("merge", "--abort")
    git("commit", "-m", "Merge " + sha + " into " + BRANCH)


def migration_risks(old, new):
    revisions = [old, new] if new else ["--cached", old]
    changes = diff_fields("--no-renames", "--name-status", *revisions, "--", SQL + "/*.sql")
    risks = {}
    # The runner keys migrations by full filename. Fork and upstream sequence numbers overlap.
    for action, name in zip(changes[::2], changes[1::2], strict=True):
        if action != "A":
            risks[name] = "已变更、删除或存在冲突"
            continue
        content = subprocess.check_output(["git", "show", (new or "") + ":" + name])
        sql = re.sub(r"(?m)^\s*--.*$", "", content.decode("utf-8"))
        match = re.search(r"\b(?:DROP|TRUNCATE|DELETE|RENAME|ALTER\s+COLUMN|SET\s+NOT\s+NULL)\b",
                          sql, re.IGNORECASE)
        if match and REVIEWED_ADDITIONS.get(name) != hashlib.sha256(content).hexdigest():
            risks[name] = " ".join(match[0].upper().split())
    return risks


def check_migrations(old, new):
    risks = migration_risks(old, new)
    if risks:
        raise ReviewRequired([], risks)


def plan(base, upstream_sha, items, bundle, initial_baseline=None):
    main, tip = ref(MAIN), ref(TIP)
    previous = latest(items)
    previous_sha = ref("refs/tags/rd/v" + previous) if previous else ""
    if previous:
        # A repository can automatically delete release/rd after the sync PR is merged.
        require(previous_sha and ancestor(previous_sha, tip or main), "Missing or divergent RD history")
    baseline = previous_sha or initial_baseline or main
    require(ancestor(baseline, tip or main), "Missing baseline for installed RD version")
    main_v = git("show", main + ":" + VERSION)
    floor = max([v for v in (previous, main_v) if v], key=version_key)
    base_key = tuple(map(int, base.split(".")))
    require(base_key >= version_key(floor)[:3], "Refusing to downgrade the upstream base")
    start = tip or main
    git("checkout", "--detach", start)
    merge(main, baseline)
    merge(upstream_sha, baseline)
    result = {"main": main, "tip": tip, "previous": previous, "baseline": baseline,
              "base": base, "build": "false", "sync": "false"}
    if (previous and base_key == version_key(previous)[:3] and
            not git("diff", "--name-only", previous_sha, "HEAD", "--", ".", ":(exclude)" + VERSION)):
        if tip and not ancestor(tip, main) and git("diff", "--name-only", main, tip):
            result["sync"] = "true"
        return result
    revision = version_key(floor)[3] + 1 if base_key == version_key(floor)[:3] else 1
    version = f"{base}-rd.{revision}"
    version_key(version)
    tag = "rd/v" + version
    # An interrupted upload may have left this exact tested commit on release/rd.
    if not (tip and ref("HEAD") == tip and git("show", tip + ":" + VERSION) == version):
        Path(VERSION).write_text(version + "\n", encoding="utf-8", newline="\n")
        git("add", "--", VERSION)
        git("commit", "--allow-empty", "-m", "Release " + tag)
    sha = ref("HEAD")
    require(ref("refs/tags/" + tag) in ("", sha), "Tag belongs to another commit")
    require(not any(r["tag_name"] == tag and not r["draft"] for r in items), "Tag already published")
    check_migrations(result["baseline"], sha)
    git("update-ref", CANDIDATE, sha)
    args = [CANDIDATE, "^" + main]
    if tip and tip != sha:
        args.append("^" + tip)
    git("bundle", "create", str(bundle), *args)
    result.update(build="true", sync="true", sha=sha, version=version)
    return result


def open_review():
    page = 1
    while True:
        issues = api("issues?state=open&creator=github-actions%5Bbot%5D&per_page=100&page=" + str(page))
        for issue in issues:
            if ("pull_request" not in issue and issue["user"]["login"] == BOT
                    and (issue.get("body") or "").startswith(MARKER)):
                return issue
        if len(issues) < 100:
            return None
        page += 1


def summary(message):
    print(message)
    if "GITHUB_STEP_SUMMARY" in os.environ:
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as output:
            print(message, file=output)


def prepare(base, upstream_sha, items, bundle, *, retry, initial_baseline=FIRST_BASELINE):
    previous = latest(items)
    baseline = ref("refs/tags/rd/v" + previous) if previous else initial_baseline
    inputs = [base, upstream_sha, ref(MAIN), ref(TIP), previous, baseline]
    key = hashlib.sha256(json.dumps(inputs).encode()).hexdigest()
    issue = open_review()
    result = {"base": base, "key": key, "review": "true" if issue else "false",
              "build": "false", "sync": "false"}
    if not retry and issue and issue["body"].startswith(MARKER + key + " -->"):
        number = issue["number"]
        summary(f"上游 v{base} 及源码未变，继续暂停发布。"
                f"[查看待处理事项 #{number}](https://github.com/{REPO}/issues/{number})")
        return dict(result, paused="true")
    try:
        return {**result, **plan(base, upstream_sha, items, bundle, initial_baseline)}
    except ReviewRequired as exc:
        print("::warning::合并或数据库兼容性需要审核，已暂停发布。")
        conflicts, migrations = exc.report["conflicts"], exc.report["migrations"]
        # Bound the job output before passing it through the review job's environment.
        report = {"conflicts": [display_path(path) for path in conflicts[:REPORT_LIMIT]],
                  "migrations": {display_path(path): reason
                                 for path, reason in list(migrations.items())[:REPORT_LIMIT]}}
        if max(len(conflicts), len(migrations)) > REPORT_LIMIT:
            report["truncated"] = True
        return dict(result, paused="true", report=json.dumps(report, ensure_ascii=False, separators=(",", ":")))


def display_path(name):
    # Only show paths, never SQL/source text, Markdown mentions or workflow commands.
    return re.sub(r"[^\w./ -]", "?", name).encode("utf-8")[:300].decode("utf-8", errors="ignore")


def review_content(base, key, report, run):
    lines = [MARKER + key + " -->", "", f"上游 **v{base}** 的二开发布已暂停。线上程序未变更。",
             "", f"[查看发布检查]({run})"]
    conflicts, migrations = report["conflicts"], report["migrations"]
    if conflicts:
        lines += ["", f"### 待人工合并的文件（列出 {len(conflicts)} 项）"]
        lines += [f"- `{display_path(path)}`" for path in conflicts]
    if migrations or report.get("schema"):
        lines += ["", "### 数据库兼容性待审核"]
        lines += [f"- `{display_path(path)}` — {reason}" for path, reason in migrations.items()]
        if report.get("schema"):
            lines += ["- 临时 PostgreSQL 实测发现表结构与旧版不兼容，详见迁移检查。"]
        lines += ["", "核对旧版读写、存量数据和回退。修改不兼容的迁移方案，"
                  "仅对已确认兼容的新增脚本按内容摘要单独审核。"]
    if report.get("truncated"):
        lines += ["", f"每类最多展示 {REPORT_LIMIT} 项，完整列表请在本地复核。"]
    lines += ["", "### 恢复发布", "", "1. 在独立分支处理冲突并审查，保留二开功能和主分支工作流。",
              "2. 合入 `main` 后自动重试。原样复查可在 Actions 中手动运行 Recurdream Linux release。",
              "3. 发布成功或确认已有相同正式包后自动关闭。关闭此 Issue 不会绕过审核或安装程序。",
              "", "[发布与恢复说明](https://github.com/" + REPO + "/blob/main/deploy/RD_RELEASE_CN.md)"]
    return f"[RD 发布暂停] 上游 v{base} 需要人工审核", "\n".join(lines)


def update_review(env):
    base, key = env["RD_BASE"], env["RD_KEY"]
    require(re.fullmatch(BASE, base) and re.fullmatch("[0-9a-f]{64}", key), "Invalid review metadata")
    if api("git/ref/heads/main")["object"]["sha"] != env["GITHUB_SHA"]:
        summary("main 已更新，交由最新一轮检查处理。")
        return
    issue = open_review()
    run = "https://github.com/" + REPO + "/actions/runs/" + env["GITHUB_RUN_ID"]
    if env.get("RD_REPORT") or env.get("RD_SCHEMA") == "true":
        report = (json.loads(env["RD_REPORT"]) if env.get("RD_REPORT") else
                  {"conflicts": [], "migrations": {}, "schema": True})
        title, body = review_content(base, key, report, run)
        if not issue:
            issue = api("issues", title=title, body=body)
        elif not issue["body"].startswith(MARKER + key + " -->"):
            api("issues/" + str(issue["number"]), method="PATCH", title=title, body=body)
        summary(f"[发布暂停，查看审核单 #{issue['number']}](https://github.com/{REPO}/issues/{issue['number']})")
    elif env.get("RD_RESOLVED") == "true" and issue:
        api("issues/" + str(issue["number"]), method="PATCH", state="closed", state_reason="completed",
            body=issue["body"] + f"\n\n已恢复发布或确认已有相同正式包。[查看结果]({run})")
        summary(f"已关闭发布审核单 #{issue['number']}。")


def digest(path):
    with path.open("rb") as src:
        return hashlib.file_digest(src, "sha256").hexdigest()


def verify_packages(directory, version, sha):
    version_key(version)
    require(re.fullmatch("[0-9a-f]{40}", sha), "Invalid commit")
    lines = ["# commit " + sha]
    files = []
    for arch, machine in (("amd64", 62), ("arm64", 183)):
        archive = directory / f"sub2api_{version}_linux_{arch}.tar.gz"
        require(0 < archive.stat().st_size <= 500 * 1024**2, "Invalid archive size")
        with tarfile.open(archive, "r:gz") as package:
            entry = package.next()
            require(entry and entry.name == "sub2api" and entry.isfile() and entry.mode & 0o111
                    and 64 <= entry.size <= 500 * 1024**2, "Invalid archive member")
            header = package.extractfile(entry).read(20)
            require(header[:6] == b"\x7fELF\x02\x01" and int.from_bytes(header[18:20], "little") == machine,
                    "Wrong Linux architecture")
            require(package.next() is None, "Unexpected archive member")
        lines.append(digest(archive) + "  " + archive.name)
        files.append(archive)
    checks = directory / "checksums.txt"
    require(checks.read_text(encoding="ascii").splitlines() == lines, "Checksum manifest mismatch")
    return [*files, checks]


def sync_pr():
    path = "pulls?state=open&base=main&head=merak824:" + BRANCH
    if not api(path):
        api("pulls", title="同步二开发布分支到 main", base="main", head=BRANCH,
            body="保留合并历史，使用 merge commit。此 PR 不会触发线上安装。")


def publish(env):
    get = env.__getitem__
    version, sha, base = get("RD_VERSION"), get("RD_SHA"), get("RD_BASE")
    tag = "rd/v" + version
    files = verify_packages(Path(get("RD_PACKAGES")), version, sha)
    require(ref(CANDIDATE) == sha and git("show", sha + ":" + VERSION) == version, "Source mismatch")
    require(ancestor(get("RD_MAIN"), sha) and not git("diff", "--name-only", get("RD_MAIN"), sha,
            "--", ".github/workflows"), "Unexpected workflow changes")
    remote = dict((line.split()[1], line.split()[0]) for line in
                  git("ls-remote", "origin", "refs/heads/main", "refs/heads/" + BRANCH,
                      "refs/tags/" + tag).splitlines())
    require(remote.get("refs/heads/main") == get("RD_MAIN")
            and remote.get("refs/heads/" + BRANCH, "") == get("RD_TIP"), "Branches changed. Retry.")
    require(remote.get("refs/tags/" + tag, sha) == sha, "Tag already used")
    require(not get("RD_TIP") or ancestor(get("RD_TIP"), sha), "Release branch diverged")
    items = releases()
    require(latest(items) == get("RD_PREVIOUS"), "Published versions changed")
    existing = [r for r in items if r["tag_name"] == tag]
    require(len(existing) <= 1 and all(r["draft"] and r["target_commitish"] == sha for r in existing),
            "Release already exists or draft target changed")
    # No force push. Only a tested descendant can advance the branch.
    git("push", "origin", sha + ":refs/heads/" + BRANCH)
    if existing:
        draft = existing[0]
    else:
        notes = "· 同步上游 v" + base
        start = "refs/tags/rd/v" + get("RD_PREVIOUS") if get("RD_PREVIOUS") else get("RD_MAIN")
        subjects = git("log", "--no-merges", "--format=%s", "-6", start + ".." + sha + "^")
        if subjects:
            notes += "".join("\n· " + line[:160] for line in subjects.splitlines() if line)
        else:
            notes += "\n· 合并二开主分支 " + get("RD_MAIN")[:10]
        draft = api("releases", tag_name=tag, name="v" + version, target_commitish=sha,
                    body=notes, draft=True, prerelease=False)
    path = "releases/" + str(draft["id"])
    assets = {a["name"]: a for a in draft["assets"]}
    expected = {f.name: "sha256:" + digest(f) for f in files}
    require(assets.keys() <= expected.keys(), "Unexpected draft assets")
    for file in files:
        old = assets.get(file.name)
        if old:
            require(old["digest"] == expected[file.name] and old["state"] == "uploaded",
                    "Draft asset differs. Inspect the draft before retrying.")
        else:
            subprocess.run(["gh", "release", "upload", tag, str(file), "--repo", REPO], check=True)
    ready = api(path)
    require(ready["draft"] and ready["tag_name"] == tag and ready["target_commitish"] == sha
            and len(ready["assets"]) == len(files)
            and {a["name"]: a["digest"] for a in ready["assets"] if a["state"] == "uploaded"} == expected,
            "Uploaded assets failed verification")
    subprocess.run(["gh", "api", "--method", "PATCH", "repos/" + REPO + "/" + path,
                    "-F", "draft=false", "-F", "prerelease=false", "--silent"], check=True)


if __name__ == "__main__":
    action = sys.argv[1]
    if action == "verify":
        verify_packages(Path(sys.argv[2]), sys.argv[3], sys.argv[4])
        sys.exit()
    require(os.environ["GITHUB_REPOSITORY"] == REPO and os.environ["GITHUB_REF"] == "refs/heads/main",
            "Run from trusted main only")
    if action == "prepare":
        require(ref(MAIN) == os.environ["GITHUB_SHA"], "Stale main checkout")
        git("config", "user.name", "github-actions[bot]")
        git("config", "user.email", "41898282+github-actions[bot]@users.noreply.github.com")
        result = prepare(*upstream(), releases(), Path(sys.argv[2]),
                         retry=os.environ["GITHUB_EVENT_NAME"] == "workflow_dispatch")
        with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
            for key, value in result.items():
                print(f"{key}={value}", file=output)
    elif action == "review":
        update_review(os.environ)
    elif action == "publish":
        publish(os.environ)
    elif action == "sync":
        sync_pr()
    else:
        raise ValueError(action)
