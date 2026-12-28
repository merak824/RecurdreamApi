#!/usr/bin/env bash
# Sent over stdin by ProjectDeploymentLauncher.ps1. Never install a daemon or build on the host.
set -euo pipefail
export LC_ALL=C
unit=sub2api.service
base=/opt/sub2api
exe=$base/sub2api
url=http://127.0.0.1:8080/health

fail() { echo "ERROR: $*" >&2; exit 1; }
as_app() { sudo -n -u sub2api -- "$@"; }
property() { systemctl show "$unit" --property="$1" --value; }
digest() { sha256sum -- "$1" | cut -d' ' -f1; }
probe() {
    local headers
    headers=$(curl --noproxy '*' -fsSI --max-time 3 "$url") || return 1
    printf '%s\n' "$headers" | awk 'tolower($1)=="x-sub2api-boot-id:" {gsub(/\r/,"",$2); print $2}'
}
has_worker() {
    local child
    for child in $(pgrep -P "$supervisor"); do
        if [[ /proc/$child/exe -ef "$exe" ]]; then return 0; fi
    done
    return 1
}
capable() {
    timeout 15 sudo -n -u sub2api -- "$1" -graceful-check | grep -Fxq sub2api-graceful-v1
}
inspect_service() {
    systemctl is-active --quiet "$unit" || fail 'inactive unit'
    [[ $(property User) == sub2api && $(property WorkingDirectory) == "$base" ]] || fail 'unexpected service account or directory'
    [[ $(property ExecStart) == *"path=$exe ;"* && $(property ExecReload) == *"-USR2 "* ]] || fail 'unexpected ExecStart or ExecReload'
    [[ -f $exe && -x $exe && $(readlink -f "$exe") == "$exe" ]] || fail 'unexpected executable'
    as_app test -w "$base" || fail 'directory not writable by sub2api'
    as_app test -O "$exe" || fail 'executable not owned by sub2api, cannot guarantee a hard-link backup'
    supervisor=$(property MainPID)
    [[ $supervisor =~ ^[1-9][0-9]+$ && $supervisor != 1 ]] || fail 'no supervisor'
    # A long-lived supervisor can run an older inode. Compare the serving children.
    has_worker || fail 'pending installation or no matching worker'
    capable "$exe" || fail 'graceful reload unavailable'
    case $(uname -m) in
        x86_64) arch=amd64 ;;
        aarch64|arm64) arch=arm64 ;;
        *) fail 'unsupported architecture' ;;
    esac
    boot=$(probe)
    [[ $boot =~ ^[a-f0-9-]+$ ]] || fail 'missing worker boot ID'
    old=$(digest "$exe")
    printf 'ARCH=%s\nCURRENT=%s\nBOOT=%s\n' "$arch" "$old" "$boot"
    timeout 15 sudo -n -u sub2api -- "$exe" -version 2>&1
}
wait_ready() {
    local expected=$1 previous=$2 now n
    for ((n=0; n<30; n++)); do
        if systemctl is-active --quiet "$unit" && [[ $(property MainPID) == "$supervisor" ]] &&
           now=$(probe 2>/dev/null) && [[ $now =~ ^[a-f0-9-]+$ && $now != "$previous" ]] && has_worker &&
           [[ $(digest "$exe") == "$expected" ]]; then
            echo "Verified worker boot=$now sha256=$expected"
            return 0
        fi
        sleep 1
    done
    return 1
}
restore() {
    local before
    [[ $(digest "$backup") == "$old" && $(digest "$exe") == "$expected" ]] || return 1
    before=$(probe 2>/dev/null || true)
    as_app ln -- "$backup" "$stage/restore" && as_app mv -Tf -- "$stage/restore" "$exe" &&
        systemctl reload "$unit" && wait_ready "$old" "$before"
}
finish() {
    local rc=$?
    trap - EXIT HUP INT TERM
    if [[ $armed == yes ]]; then
        echo "Deployment failed. Restoring $backup" >&2
        if restore; then echo 'Previous version restored and verified.' >&2
        else echo "RESTORE UNCONFIRMED. Check systemd and $backup immediately." >&2; fi
        rc=1
    fi
    as_app rm -f -- "$stage/new" "$stage/restore" || true
    as_app rmdir -- "$stage" || true
    exit "$rc"
}
deploy() {
    [[ $# == 7 ]] || fail 'missing deployment arguments'
    local upload=$1 version=$2 commit=$3
    expected=$4
    [[ $upload =~ ^/tmp/rd-deploy-[a-zA-Z0-9]{12}$ && -f $upload && ! -L $upload ]] || fail 'unexpected upload'
    [[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+-rd\.[1-9][0-9]*$ && $commit =~ ^[0-9a-f]{40}$ &&
       $expected =~ ^[0-9a-f]{64}$ ]] || fail 'invalid build metadata'
    exec 9>/run/lock/sub2api-emergency.lock
    flock -n 9 || fail 'another emergency deployment is running'
    inspect_service
    [[ $arch == "$5" && $old == "$6" && $boot == "$7" ]] || fail 'service changed since confirmation'
    [[ $expected != "$old" ]] || fail 'identical binary'
    stage=$(as_app mktemp -d "$base/.emergency-XXXXXXXXXXXX")
    armed=no
    trap finish EXIT
    trap 'exit 1' HUP INT TERM
    as_app tee "$stage/new" < "$upload" >/dev/null
    [[ $(digest "$stage/new") == "$expected" ]] || fail 'upload checksum mismatch'
    as_app chmod 0755 "$stage/new"
    capable "$stage/new" || fail 'candidate lacks supervisor protocol'
    timeout 15 sudo -n -u sub2api -- "$stage/new" -version 2>&1 |
        grep -F "Sub2API $version (commit: $commit," || fail 'version or commit mismatch'
    backup=$exe.launcher-backup-$(date -u +%Y%m%dT%H%M%S%N)
    as_app ln -- "$exe" "$backup"
    echo "Backup: $backup"
    [[ $(digest "$backup") == "$old" && "$backup" -ef "$exe" && $(probe) == "$boot" ]] || fail 'concurrent update'
    armed=yes
    as_app mv -Tf -- "$stage/new" "$exe" || { armed=no; fail 'atomic replacement failed'; }
    systemctl reload "$unit"
    wait_ready "$expected" "$boot" || fail 'replacement worker not confirmed'
    armed=no
}
case "$1" in
    check) inspect_service ;;
    install) shift; deploy "$@" ;;
    *) fail 'expected check or install' ;;
esac
exit 0
