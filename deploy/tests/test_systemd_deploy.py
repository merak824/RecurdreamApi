"""Offline deployment checks. All service commands are replaced before Bash runs."""
import hashlib
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import tempfile
import time
import unittest
from unittest.mock import patch

DEPLOY = Path(__file__).resolve().parents[1]
MOCK = r'''
sudo() {
    shift 4
    if [[ $MODE == wrong-owner && $1 == test && $2 == -O ]]; then return 1; fi
    "$@"
}
timeout() { shift; "$@"; }
flock() { return 0; }
sleep() { return 0; }
uname() { echo x86_64; }
curl() { printf 'X-Sub2API-Boot-ID: %s\r\n' "$(cat boot)"; }
has_worker() { cmp -s "$exe" serving; }
systemctl() {
    case "$1" in
        is-active) return 0 ;;
        show)
            case "$3" in
                --property=User) echo sub2api ;;
                --property=WorkingDirectory) echo "$base" ;;
                --property=ExecStart) echo "{ path=$exe ; argv[]=$exe ; }" ;;
                --property=ExecReload) echo 'kill -USR2 $MAINPID' ;;
                --property=MainPID) echo 501 ;;
                *) return 1 ;;
            esac ;;
        reload)
            [[ $MODE != restore-fail ]] || return 1
            if cmp -s "$exe" candidate; then
                [[ $MODE != reload-fail ]] || return 1
                [[ $MODE == wrong-worker ]] || cp "$exe" serving
                echo bb >boot
            else
                cp "$exe" serving
                echo cc >boot
            fi ;;
        *) return 1 ;;
    esac
}
'''

class DeploymentTest(unittest.TestCase):
    def test_service(self):
        src = (DEPLOY / "systemd-emergency.sh").read_text(encoding="utf-8")
        src = src.replace("base=/opt/sub2api", "base=$(pwd)/service")
        src = src.replace("/run/lock/sub2api-emergency.lock", "lock")
        src = src.replace("^/tmp/rd-deploy-", "^rd-deploy-")
        dispatch = 'case "$1" in\n    check)'
        self.assertIn(dispatch, src)
        self.assertNotIn("/opt/sub2api", src)
        src = src.replace(dispatch, MOCK + "\n" + dispatch)
        cases = {
            "success": "Verified worker boot=bb",
            "wrong-owner": "executable not owned by sub2api",
            "changed": "service changed since confirmation",
            "digest": "upload checksum mismatch",
            "version": "version or commit mismatch",
            "reload-fail": "Previous version restored and verified",
            "wrong-worker": "replacement worker not confirmed",
            "restore-fail": "RESTORE UNCONFIRMED",
        }
        for mode, expected_output in cases.items():
            with self.subTest(mode=mode), tempfile.TemporaryDirectory() as tmp:
                path = Path(tmp)
                exe = path / "service/sub2api"
                exe.parent.mkdir()
                upload = "rd-deploy-123456789abc"
                sha = "1" * 40
                def program(ver):
                    return ('#!/bin/sh\nif [ "$1" = -graceful-check ]; then echo sub2api-graceful-v1; '
                            f'else echo "Sub2API {ver} (commit: {sha}, built: test)"; fi\n').encode()
                old, new = program("0.2.32-rd.1"), program("0.2.33-rd.1")
                for name, data in (("service/sub2api", old), ("serving", old), ("candidate", new),
                                   ("boot", b"aa\n"), (upload, new)):
                    (path / name).write_bytes(data)
                exe.chmod(0o755)
                args = ["install", upload, "0.2.33-rd.2" if mode == "version" else "0.2.33-rd.1", sha,
                        "0" * 64 if mode == "digest" else hashlib.sha256(new).hexdigest(),
                        "amd64", hashlib.sha256(old).hexdigest(), "dd" if mode == "changed" else "aa"]
                result = subprocess.run([shutil.which("bash") or "bash", "-s", "--", *args], input=src.encode(), cwd=tmp,
                                        env=dict(os.environ, MODE=mode), capture_output=True, timeout=30)
                report = (result.stdout + result.stderr).decode(errors="replace")
                self.assertEqual(result.returncode == 0, mode == "success", report)
                self.assertIn(expected_output, report)
                self.assertEqual(exe.read_bytes(), new if mode == "success" else old, report)
                self.assertEqual((path / "serving").read_bytes(), exe.read_bytes(), report)
                if mode in ("wrong-worker", "reload-fail"):
                    self.assertIn("Previous version restored and verified", report)
                if mode == "restore-fail":
                    self.assertNotIn("Previous version restored and verified", report)
                backups = list(exe.parent.glob("*.launcher-backup-*"))
                if mode in ("success", "wrong-worker", "reload-fail", "restore-fail"):
                    self.assertEqual(len(backups), 1, report)
                    self.assertEqual(backups[0].read_bytes(), old, report)
                else:
                    self.assertFalse(backups, report)
                self.assertFalse(list(exe.parent.glob(".emergency-*")), report)

    def test_payment_checks(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "webhook.log"
            with patch.dict(os.environ, PAYGUARD_PG_CONTAINER="", PAYGUARD_ACCESS_LOG=str(path)):
                mod = runpy.run_path(str(DEPLOY / "payguard/payguard.py"))
                self.assertEqual(mod["PSQL"][0], "psql")
                def line(age):
                    return f'{time.time()-age} "POST /api/v1/payment/webhook/test" 400 "203.0.113.8"\n'
                path.write_text(line(20), encoding="ascii")
                Path(str(path) + ".1").write_text(line(1000) + line(2000), encoding="ascii")
                self.assertEqual(len(list(mod["webhook_logs"](20))), 2)
                self.assertEqual(len(list(mod["webhook_logs"](15))), 1)
                alerts, state = [], {"alerted_ips": []}
                mod["check_webhook_ips"]({}, state, alerts)
                mod["check_verify_fail_burst"]({"verify_fail_threshold": 1}, state, alerts)
                self.assertEqual(len(alerts), 2)


if __name__ == "__main__":
    unittest.main()
