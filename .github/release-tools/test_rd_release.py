import hashlib
import io
import json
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

    def prepare(self, upstream, issue=None, retry=False, base="0.2.33"):
        with (patch.object(rd, "open_review", return_value=issue), patch.object(rd, "summary"),
              patch("builtins.print")):
            return rd.prepare(base, upstream, [], self.bundle, retry=retry, initial_baseline=self.main)

    def conflicting_upstream(self):
        rd.git("checkout", "--detach", self.upstream)
        self.write(rd.VERSION, "0.2.33\n")
        self.write("app", "upstream")
        self.write(".github/workflows/local.yml", "untrusted")
        self.write(rd.SQL + "/002.sql", "ALTER TABLE old DROP CONSTRAINT old_check")
        return self.commit()

    def test_mixed_conflict_also_reports_pending_sql_and_aborts(self):
        result = self.prepare(self.conflicting_upstream())
        self.assertEqual(json.loads(result["report"]), {
            "conflicts": ["app"], "migrations": {rd.SQL + "/002.sql": "DROP"}})
        self.assertEqual((result["paused"], result["build"], result["sync"]), ("true", "false", "false"))
        self.assertEqual(rd.git("status", "--porcelain"), "")
        self.assertFalse(rd.ref("MERGE_HEAD") or rd.ref(rd.CANDIDATE) or self.bundle.exists())
        self.assertEqual(Path("app").read_text(), "custom")

    def test_only_version_and_trusted_workflow_conflicts_resume(self):
        rd.git("checkout", "--detach", self.upstream)
        self.write(rd.VERSION, "0.2.33\n")
        self.write(".github/workflows/local.yml", "untrusted")
        result = self.prepare(self.commit())
        self.assertEqual(result["version"], "0.2.33-rd.1")
        self.assertEqual(Path(".github/workflows/local.yml").read_text(), "trusted")
        self.assertEqual(Path("app").read_text(), "custom")

    def test_paused_inputs_and_manual_retry(self):
        upstream = self.conflicting_upstream()
        blocked = self.prepare(upstream)
        issue = {"body": rd.MARKER + blocked["key"] + " -->", "number": 7}
        with patch.object(rd, "plan") as plan:
            skipped = self.prepare(upstream, issue)
            self.assertEqual(skipped["paused"], "true")
            self.assertNotIn("report", skipped)
            plan.assert_not_called()
            plan.return_value = {"build": "true"}
            self.assertEqual(self.prepare(upstream, issue, retry=True)["build"], "true")
            self.prepare(self.upstream, issue)
            self.prepare(upstream, issue, base="0.2.34")
            rd.git("update-ref", rd.TIP, self.main)
            self.prepare(upstream, issue)
            self.assertEqual(plan.call_count, 4)

    def test_reviewed_resolution_on_main_resumes_against_installed_baseline(self):
        upstream = self.conflicting_upstream()
        blocked = self.prepare(upstream)
        issue = {"body": rd.MARKER + blocked["key"] + " -->", "number": 7}
        # Simulate an independently reviewed merge into main, including the risky SQL.
        rd.git("checkout", "--detach", self.main)
        with self.assertRaises(subprocess.CalledProcessError):
            rd.git("merge", "--no-commit", upstream)
        rd.git("restore", "--source=HEAD", "--staged", "--worktree", "--", rd.VERSION, ".github/workflows")
        self.write("app", "custom and upstream")
        name = rd.SQL + "/002.sql"
        rd.git("update-ref", rd.MAIN, self.commit())
        sql_review = self.prepare(upstream, issue)
        self.assertNotEqual(sql_review["key"], blocked["key"])
        self.assertEqual(json.loads(sql_review["report"]), {"conflicts": [], "migrations": {name: "DROP"}})
        with patch.dict(rd.REVIEWED_ADDITIONS, {name: rd.digest(Path(name))}):
            ready = self.prepare(upstream, issue)
            self.assertEqual((ready["build"], ready["baseline"]), ("true", self.main))
            self.assertEqual(Path("app").read_text(), "custom and upstream")
            self.assertTrue(self.bundle.exists())
            self.write(name, "ALTER TABLE old DROP COLUMN id")
            with self.assertRaises(rd.ReviewRequired):
                rd.check_migrations(self.main, self.commit())

    def test_errors_do_not_turn_into_sticky_reviews(self):
        failure = subprocess.CalledProcessError(1, ["gh"])
        with patch.object(rd, "api", side_effect=failure), self.assertRaises(subprocess.CalledProcessError):
            rd.prepare("0.2.32", self.upstream, [], self.bundle, retry=False)
        with patch.object(rd, "plan", side_effect=RuntimeError("bad tag")), self.assertRaisesRegex(
                RuntimeError, "bad tag"):
            self.prepare(self.upstream)

    def test_report_size_is_bounded_before_job_output(self):
        files = [f"dir/{i}/" + "新" * 500 for i in range(200)]
        with patch.object(rd, "plan", side_effect=rd.ReviewRequired(files, {p: "DROP" for p in files})):
            data = self.prepare(self.upstream)["report"]
        self.assertLess(len(data.encode("utf-8")), 60000)
        self.assertTrue(json.loads(data)["truncated"])
        self.assertNotIn("\n", data)

    def test_previously_applied_sql_cannot_be_approved_as_an_addition(self):
        name = rd.SQL + "/001.sql"
        self.write(name, "SELECT 1")
        with patch.dict(rd.REVIEWED_ADDITIONS, {name: rd.digest(Path(name))}):
            with self.assertRaises(rd.ReviewRequired):
                rd.check_migrations(self.main, self.commit())
            rd.git("rm", name)
            with self.assertRaises(rd.ReviewRequired):
                rd.check_migrations(self.main, self.commit())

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


class IssueTest(unittest.TestCase):
    def setUp(self):
        self.env = {"RD_BASE": "0.2.33", "RD_KEY": "a" * 64, "GITHUB_SHA": "b" * 40,
                    "GITHUB_RUN_ID": "101", "RD_REPORT": json.dumps({
                        "conflicts": ["app", "unsafe\n@user`"], "migrations": {"test.sql": "DROP"}})}
        self.main = {"object": {"sha": self.env["GITHUB_SHA"]}}
        self.issue = {"number": 9, "user": {"login": rd.BOT}, "body": rd.MARKER + "a" * 64 + " -->"}
        self.enterContext(patch.object(rd, "summary"))

    def test_open_review_checks_bot_marker_and_skips_pull_requests(self):
        others = [dict(self.issue, user={"login": "someone"}), dict(self.issue, pull_request={}),
                  dict(self.issue, body=None), dict(self.issue, body="unrelated")] * 25
        with patch.object(rd, "api", side_effect=[others, [self.issue]]) as api:
            self.assertEqual(rd.open_review(), self.issue)
            self.assertIn("page=2", api.call_args.args[0])

    def test_create_update_and_deduplicate(self):
        with patch.object(rd, "api", side_effect=[self.main, [], self.issue]) as api:
            rd.update_review(self.env)
            self.assertEqual(api.call_args.args[0], "issues")
            body = api.call_args.kwargs["body"]
            self.assertIn("test.sql", body)
            self.assertIn("app", body)
            self.assertIn("actions/runs/101", body)
            self.assertNotIn("@user", body)
        with patch.object(rd, "api", side_effect=[self.main, [self.issue]]) as api:
            rd.update_review(self.env)
            self.assertEqual(api.call_count, 2)
        with patch.object(rd, "api", side_effect=[self.main, [self.issue], {}]) as api:
            rd.update_review(dict(self.env, RD_KEY="f" * 64, RD_REPORT="", RD_SCHEMA="true"))
            self.assertEqual(api.call_args.args[0], "issues/9")
            self.assertEqual(api.call_args.kwargs["method"], "PATCH")
            self.assertIn("PostgreSQL", api.call_args.kwargs["body"])

    def test_close_only_on_resolution_and_current_main(self):
        env = dict(self.env, RD_REPORT="")
        with patch.object(rd, "api", side_effect=[self.main, [self.issue]]) as api:
            rd.update_review(env)
            self.assertEqual(api.call_count, 2)
        with patch.object(rd, "api", return_value={"object": {"sha": "new"}}) as api:
            rd.update_review(dict(env, RD_RESOLVED="true"))
            self.assertEqual(api.call_count, 1)
        with patch.object(rd, "api", side_effect=[self.main, [self.issue], {}]) as api:
            rd.update_review(dict(env, RD_RESOLVED="true"))
            self.assertEqual(api.call_args.kwargs["state"], "closed")
            self.assertEqual(api.call_args.args[0], "issues/9")

    def test_write_denied_fails_visibly(self):
        with (patch.object(rd, "api", side_effect=[self.main, [], subprocess.CalledProcessError(1, ["gh"])]),
              self.assertRaises(subprocess.CalledProcessError)):
            rd.update_review(self.env)


if __name__ == "__main__":
    unittest.main()
