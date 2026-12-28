import hashlib
import io
import os
import subprocess
from pathlib import Path
import tarfile
import tempfile
import unittest
from unittest.mock import patch

import rd_release as rd


class ReleaseTest(unittest.TestCase):
    def setUp(self):
        old = Path.cwd()
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.addCleanup(os.chdir, old)
        os.chdir(tmp.name)
        rd.git("init", "-q", "-b", "main")
        rd.git("config", "user.name", "Tester")
        rd.git("config", "user.email", "test@example.invalid")
        rd.git("config", "core.autocrlf", "false")
        rd.git("config", "commit.gpgsign", "false")
        self.write(rd.VERSION, "0.2.32\n")
        self.write("app", "base")
        self.write(rd.SQL + "/001.sql", "CREATE TABLE old (id int)")
        self.upstream = self.commit()
        self.write(rd.VERSION, "0.2.32-rd.1\n")
        self.write(".github/workflows/local.yml", "trusted")
        self.write("app", "custom")
        self.main = self.commit()
        rd.git("update-ref", rd.MAIN, self.main)
        self.bundle = Path(tmp.name).parent / (Path(tmp.name).name + ".bundle")
        self.addCleanup(self.bundle.unlink, missing_ok=True)

    def write(self, path, data):
        p = Path(path)
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(data, encoding="utf-8")
        rd.git("add", path)

    def commit(self):
        rd.git("commit", "-qm", "test")
        return rd.ref("HEAD")

    def release(self):
        result = rd.plan("0.2.32", self.upstream, [], self.bundle)
        self.assertEqual(result["version"], "0.2.32-rd.2")
        rd.git("bundle", "verify", str(self.bundle))
        rd.git("update-ref", rd.TIP, result["sha"])
        rd.git("tag", "rd/v" + result["version"])
        return [{"tag_name": "rd/v" + result["version"], "draft": False, "prerelease": False}]

    def test_skip_repeat_and_sync_merge(self):
        items = self.release()
        same = rd.plan("0.2.32", self.upstream, items, self.bundle)
        self.assertEqual((same["build"], same["sync"]), ("false", "true"))
        rd.git("update-ref", rd.MAIN, rd.ref(rd.TIP))
        merged = rd.plan("0.2.32", self.upstream, items, self.bundle)
        self.assertEqual((merged["build"], merged["sync"]), ("false", "false"))

    def test_resume_after_auto_delete_of_merged_branch(self):
        items = self.release()
        rd.git("update-ref", rd.MAIN, rd.ref(rd.TIP))
        rd.git("update-ref", "-d", rd.TIP)
        same = rd.plan("0.2.32", self.upstream, items, self.bundle)
        self.assertEqual((same["build"], same["sync"]), ("false", "false"))
        self.write("another-feature", "changed")
        rd.git("update-ref", rd.MAIN, self.commit())
        result = rd.plan("0.2.32", self.upstream, items, self.bundle)
        self.assertEqual(result["version"], "0.2.32-rd.3")

    def test_increment_main_and_retry_unpublished_commit(self):
        items = self.release()
        rd.git("checkout", "--detach", self.main)
        self.write("feature", "new")
        rd.git("update-ref", rd.MAIN, self.commit())
        result = rd.plan("0.2.32", self.upstream, items, self.bundle)
        self.assertEqual(result["version"], "0.2.32-rd.3")
        rd.git("update-ref", rd.TIP, result["sha"])
        retry = rd.plan("0.2.32", self.upstream, items, self.bundle)
        self.assertEqual(retry["sha"], result["sha"])
        rd.git("bundle", "verify", str(self.bundle))

    def test_upstream_merge_version_conflict_and_workflow_preservation(self):
        items = self.release()
        rd.git("checkout", "--detach", self.upstream)
        self.write(rd.VERSION, "0.2.33\n")
        self.write(".github/workflows/new.yml", "upstream")
        self.write("upstream", "change")
        self.write(rd.SQL + "/002.sql", "ALTER TABLE old ADD COLUMN label text")
        sha = self.commit()
        result = rd.plan("0.2.33", sha, items, self.bundle)
        self.assertEqual(result["version"], "0.2.33-rd.1")
        self.assertEqual(Path("app").read_text(), "custom")
        self.assertTrue(Path("upstream").exists())
        self.assertFalse(Path(".github/workflows/new.yml").exists())
        self.assertTrue(rd.ancestor(sha, result["sha"]))
        self.assertEqual(rd.ref(rd.MAIN), self.main)

    def test_conflict_stops_without_writing_remote_refs(self):
        rd.git("checkout", "--detach", self.upstream)
        self.write("app", "conflicting")
        with self.assertRaisesRegex(RuntimeError, "Merge stopped"):
            rd.plan("0.2.33", self.commit(), [], self.bundle)
        self.assertEqual(rd.ref(rd.MAIN), self.main)
        self.assertFalse(rd.ref(rd.TIP))
        self.assertFalse(self.bundle.exists())

    def test_interleaved_migrations_use_the_full_filename(self):
        self.write(rd.SQL + "/001_fork.sql", "SELECT 1")
        old = self.commit()
        self.write(rd.SQL + "/001_another.sql", "-- Never drop old data\nSELECT 2")
        rd.check_migrations(old, self.commit())

    def test_unsafe_migrations_stop(self):
        self.write(rd.SQL + "/002.sql", "ALTER TABLE old DROP COLUMN id")
        with self.assertRaisesRegex(RuntimeError, "incompatible"):
            rd.check_migrations(self.main, self.commit())
        self.write(rd.SQL + "/001.sql", "SELECT 1")
        with self.assertRaisesRegex(RuntimeError, "changed"):
            rd.check_migrations(self.main, self.commit())

    def test_duplicate_tag_and_downgrade_stop(self):
        rd.git("tag", "rd/v0.2.32-rd.2", self.main)
        with self.assertRaisesRegex(RuntimeError, "another commit"):
            rd.plan("0.2.32", self.upstream, [], self.bundle)
        with self.assertRaisesRegex(RuntimeError, "downgrade"):
            rd.plan("0.2.31", self.upstream, [], self.bundle)

    def test_packages_and_corruption(self):
        lines = ["# commit " + self.main]
        version = "0.2.32-rd.2"
        for arch, machine in (("amd64", 62), ("arm64", 183)):
            path = Path(f"sub2api_{version}_linux_{arch}.tar.gz")
            with tarfile.open(path, "w:gz") as package:
                entry = tarfile.TarInfo("sub2api")
                entry.mode, entry.size = 0o755, 64
                package.addfile(entry, io.BytesIO(b"\x7fELF\x02\x01" + bytes(12) + bytes([machine]) + bytes(45)))
            lines.append(hashlib.sha256(path.read_bytes()).hexdigest() + "  " + path.name)
        checks = Path("checksums.txt")
        checks.write_text("\n".join(lines))
        self.assertEqual(len(rd.verify_packages(Path.cwd(), version, self.main)), 3)
        checks.write_text("bad")
        with self.assertRaisesRegex(RuntimeError, "Checksum"):
            rd.verify_packages(Path.cwd(), version, self.main)

    def test_publish_gate_and_remote_branch(self):
        # Exercise real git push against a throwaway bare repository. Only GitHub HTTP is mocked.
        remote = Path.cwd() / "remote.git"
        rd.git("init", "--bare", "-q", str(remote))
        rd.git("remote", "add", "origin", str(remote))
        rd.git("push", "origin", "main")
        plan = rd.plan("0.2.32", self.upstream, [], self.bundle)
        config = {"RD_" + k.upper(): v for k, v in plan.items()}
        config["RD_PACKAGES"] = str(Path.cwd())
        files = [Path(name) for name in ("linux-amd64", "linux-arm64", "checksums.txt")]
        for f in files:
            f.write_text(f.name)
        initial = {"draft": True, "prerelease": False, "id": 20, "tag_name": "rd/v" + plan["version"],
                   "target_commitish": plan["sha"], "assets": []}
        ready = dict(initial, assets=[{"name": f.name, "state": "uploaded",
                     "digest": "sha256:" + rd.digest(f)} for f in files])
        run = subprocess.run
        calls = []

        def local_run(cmd, *args, **kwargs):
            if cmd[0] == "gh":
                calls.append(cmd)
                return
            return run(cmd, *args, **kwargs)

        with (patch.object(rd, "verify_packages", return_value=files),
              patch.object(rd, "releases", return_value=[]), patch.object(rd, "api", side_effect=[initial, initial]),
              patch.object(subprocess, "run", side_effect=local_run)):
            with self.assertRaisesRegex(RuntimeError, "failed verification"):
                rd.publish(config)
        self.assertFalse(any("PATCH" in cmd for cmd in calls))
        self.assertEqual(rd.git("--git-dir", str(remote), "rev-parse", "refs/heads/main"), self.main)
        self.assertEqual(rd.git("--git-dir", str(remote), "rev-parse", "refs/heads/release/rd"), plan["sha"])
        config["RD_TIP"] = plan["sha"]
        calls.clear()
        with (patch.object(rd, "verify_packages", return_value=files),
              patch.object(rd, "releases", return_value=[ready]), patch.object(rd, "api", return_value=ready),
              patch.object(subprocess, "run", side_effect=local_run)):
            rd.publish(config)
        self.assertEqual(len(calls), 1)
        self.assertIn("PATCH", calls[0])
        published = dict(ready, draft=False)
        with (patch.object(rd, "verify_packages", return_value=files),
              patch.object(rd, "releases", return_value=[published])):
            with self.assertRaisesRegex(RuntimeError, "Published versions changed"):
                rd.publish(config)

    def test_only_create_missing_pr(self):
        with patch.object(rd, "api", side_effect=[[{"number": 1}], [], {}]) as api:
            rd.sync_pr()
            self.assertEqual(api.call_count, 1)
            rd.sync_pr()
            self.assertEqual(api.call_count, 3)
            self.assertEqual(api.call_args.kwargs["head"], rd.BRANCH)


if __name__ == "__main__":
    unittest.main()
