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


def api(path, **body):
    cmd = ["gh", "api", "repos/" + REPO + "/" + path]
    if body:
        cmd += ["--method", "POST", "--input", "-"]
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


def merge(sha):
    if ancestor(sha, "HEAD"):
        return
    result = subprocess.run(["git", "merge", "--no-ff", "--no-commit", sha])
    if result.returncode:
        conflicts = git("diff", "--name-only", "--diff-filter=U").splitlines()
        if conflicts != [VERSION]:
            subprocess.run(["git", "merge", "--abort"], check=False)
            raise RuntimeError("Merge stopped. Review conflicts in " + repr(conflicts))
        git("restore", "--source=HEAD", "--staged", "--worktree", "--", VERSION)
    # Upstream release automation must never replace main's trusted workflows.
    git("restore", "--source=" + MAIN, "--staged", "--worktree", "--", ".github/workflows")
    git("commit", "-m", "Merge " + sha + " into " + BRANCH)


def check_migrations(old, new):
    changes = git("diff", "--no-renames", "--name-status", old, new, "--", SQL + "/*.sql")
    # The runner keys migrations by full filename. Fork and upstream sequence numbers overlap.
    for entry in changes.splitlines():
        action, name = entry.split("\t", 1)
        require(action == "A", "Review changed or removed migration " + name)
        sql = git("show", new + ":" + name)
        sql = re.sub(r"(?m)^\s*--.*$", "", sql)
        require(not re.search(r"\b(?:DROP|TRUNCATE|DELETE|RENAME|ALTER\s+COLUMN|SET\s+NOT\s+NULL)\b",
                              sql, re.IGNORECASE), "Review potentially incompatible SQL in " + name)


def plan(base, upstream_sha, items, bundle):
    main, tip = ref(MAIN), ref(TIP)
    previous = latest(items)
    previous_sha = ref("refs/tags/rd/v" + previous) if previous else ""
    if previous:
        # A repository can automatically delete release/rd after the sync PR is merged.
        require(previous_sha and ancestor(previous_sha, tip or main), "Missing or divergent RD history")
    main_v = git("show", main + ":" + VERSION)
    floor = max([v for v in (previous, main_v) if v], key=version_key)
    base_key = tuple(map(int, base.split(".")))
    require(base_key >= version_key(floor)[:3], "Refusing to downgrade the upstream base")
    start = tip or main
    git("checkout", "--detach", start)
    merge(main)
    merge(upstream_sha)
    result = {"main": main, "tip": tip, "previous": previous, "baseline": previous_sha or main,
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
        result = plan(*upstream(), releases(), Path(sys.argv[2]))
        with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
            for key, value in result.items():
                print(f"{key}={value}", file=output)
    elif action == "publish":
        publish(os.environ)
    elif action == "sync":
        sync_pr()
    else:
        raise ValueError(action)
