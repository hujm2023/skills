#!/usr/bin/env python3
"""Read-only local Git worktree inventory. No cleanup eligibility is inferred."""

import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time


ENV = dict(os.environ, GIT_OPTIONAL_LOCKS="0", GIT_NO_LAZY_FETCH="1",
           GIT_TERMINAL_PROMPT="0")
# Inherited repository overrides must not redirect an explicit repository path.
for key in ("GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
            "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES"):
    ENV.pop(key, None)


class GitError(Exception):
    pass


def git(path, *args):
    try:
        result = subprocess.run(
            ["git", "--no-optional-locks", "-c", "core.fsmonitor=false",
             "-c", "maintenance.auto=false", "-c", "gc.auto=0", "-C", str(path), *args],
            env=ENV, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
            timeout=60, check=False)
    except (OSError, subprocess.TimeoutExpired) as exc:
        raise GitError("git_unavailable_or_timed_out") from exc
    if result.returncode:
        raise GitError("git_command_failed")
    return result.stdout


def decode(value):
    return os.fsdecode(value)


def git_path(path, option):
    # Remove only Git's one terminating LF; repository paths may contain LF.
    value = decode(git(path, "rev-parse", option)).removesuffix("\n")
    return os.path.realpath(os.path.join(str(path), value))


def parse_worktrees(data):
    records, record = [], {}
    for field in data.split(b"\0"):
        if not field:
            if record:
                records.append(record)
                record = {}
            continue
        key, separator, value = field.partition(b" ")
        record[decode(key)] = decode(value) if separator else True
    if record:
        records.append(record)
    if not records or any(not isinstance(r.get("worktree"), str) for r in records):
        raise GitError("invalid_worktree_listing")
    return records


def status_counts(data):
    counts = {"staged": 0, "tracked_unstaged": 0, "untracked": 0,
              "conflicted": 0}
    fields, i = data.split(b"\0"), 0
    while i < len(fields):
        entry = fields[i]
        i += 1
        if not entry:
            continue
        if len(entry) < 4 or entry[2:3] != b" ":
            raise GitError("invalid_status_output")
        xy = entry[:2]
        if xy == b"??":
            counts["untracked"] += 1
            continue
        if xy == b"!!":
            continue
        if xy in (b"DD", b"AU", b"UD", b"UA", b"DU", b"AA", b"UU"):
            counts["conflicted"] += 1
        if xy[0:1] != b" ":
            counts["staged"] += 1
        if xy[1:2] != b" ":
            counts["tracked_unstaged"] += 1
        if b"R" in xy or b"C" in xy:
            if i >= len(fields) or not fields[i]:
                raise GitError("invalid_rename_output")
            i += 1
    return counts


def utc_timestamp(epoch):
    return datetime.fromtimestamp(epoch, timezone.utc).isoformat().replace("+00:00", "Z")


def age_evidence(git_dir, observed_epoch):
    """Use local HEAD reflog event dates, never the referenced commits' dates."""
    try:
        # `git reflog show HEAD` can silently use a shared branch reflog when
        # this worktree's HEAD log is absent or malformed. Read only the exact
        # private metadata file; unsupported backends (e.g. reftable) are unknown.
        log = Path(git_dir) / "logs" / "HEAD"
        limit = 64 * 1024
        if log.is_symlink() or log.parent.is_symlink() or not log.is_file():
            return None
        with log.open("rb") as stream:
            line = stream.readline(limit + 1)
        if len(line) > limit or not line.endswith(b"\n"):
            return None
        metadata = line[:-1].partition(b"\t")[0]
        match = re.fullmatch(
            rb"(?:[0-9a-f]{40}|[0-9a-f]{64}) (?:[0-9a-f]{40}|[0-9a-f]{64}) "
            rb"[^\n]* <[^<>\n]*> ([0-9]+) [+-]([0-9]{2})([0-9]{2})", metadata)
        if not match:
            return None
        epoch = int(match.group(1))
        if (epoch <= 0 or epoch > observed_epoch
                or int(match.group(2)) > 23 or int(match.group(3)) > 59):
            return None
        return {"source": "worktree_HEAD_reflog",
                "witnessed_at": utc_timestamp(epoch),
                "minimum_age_days": (observed_epoch - epoch) // 86400}
    except (GitError, ValueError, OverflowError, OSError):
        return None


def inspect(record, index, common_dir, current_top, base_oid, observed_epoch):
    path = record["worktree"]
    row = {
        "path": path, "head": record.get("HEAD"), "branch": record.get("branch"),
        "primary": index == 0,
        "current": os.path.realpath(path) == current_top,
        "bare": bool(record.get("bare")), "detached": bool(record.get("detached")),
        "locked": "locked" in record, "prunable": "prunable" in record,
        "inspection": "unknown", "status": "unknown", "counts": None,
        "operations": None, "submodule_entries": None, "base_comparison": None,
        "errors": [], "age_evidence": None,
    }
    if not os.path.isdir(path):
        row["errors"].append("worktree_missing_or_inaccessible")
        return row
    try:
        actual_common = git_path(path, "--git-common-dir")
        actual_git = git_path(path, "--absolute-git-dir")
        if actual_common != common_dir:
            raise GitError("common_directory_mismatch")
        row["git_dir"] = actual_git
        row["common_dir"] = actual_common
        if row["bare"]:
            row["inspection"] = "bare"
            return row
        if git_path(path, "--show-toplevel") != os.path.realpath(path):
            raise GitError("worktree_toplevel_mismatch")
        # Inspect existence of operation markers, never their file contents.
        markers = ("MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "REBASE_HEAD",
                   "rebase-merge", "rebase-apply", "sequencer", "BISECT_LOG", "index.lock")
        row["operations"] = [m for m in markers if os.path.lexists(os.path.join(actual_git, m))]
        counts = status_counts(git(path, "status", "--porcelain=v1", "-z",
                                   "--untracked-files=all", "--ignore-submodules=none"))
        ignored = git(path, "ls-files", "--others", "--ignored", "--exclude-standard", "-z")
        counts["ignored"] = sum(bool(p) for p in ignored.split(b"\0"))
        stage = git(path, "ls-files", "--stage", "-z")
        row["submodule_entries"] = len({entry.partition(b"\t")[2]
            for entry in stage.split(b"\0") if entry.startswith(b"160000 ")})
        row["counts"] = counts
        row["status"] = "dirty" if any(v for k, v in counts.items() if k != "ignored") else "clean"
        row["inspection"] = "complete"
        if not row["primary"]:
            row["age_evidence"] = age_evidence(actual_git, observed_epoch)
        if base_oid:
            try:
                ahead, behind = git(path, "rev-list", "--left-right", "--count",
                                    row["head"] + "..." + base_oid).split()
                row["base_comparison"] = {"ahead": int(ahead), "behind": int(behind)}
            except (GitError, ValueError):
                row["errors"].append("base_comparison_unknown")
    except GitError as exc:
        row["errors"].append(str(exc))
        row["inspection"] = row["status"] = "unknown"
        row["counts"] = None
    return row


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("repo", help="Repository directory (main or linked worktree)")
    parser.add_argument("--base", help="Explicit local commit/ref for optional ahead/behind counts")
    args = parser.parse_args()
    repo = Path(args.repo).expanduser().resolve()
    observed_epoch = int(time.time())
    try:
        common_dir = git_path(repo, "--git-common-dir")
        is_bare = git(repo, "rev-parse", "--is-bare-repository").strip() == b"true"
        current_top = str(repo) if is_bare else git_path(repo, "--show-toplevel")
        records = parse_worktrees(git(repo, "worktree", "list", "--porcelain", "-z"))
        base_oid, base_error = None, None
        if args.base:
            try:
                base_oid = decode(git(repo, "rev-parse", "--verify", "--end-of-options",
                                      args.base + "^{commit}")).strip()
            except GitError:
                base_error = "base_not_resolvable_locally"
        result = {
            "schema_version": 1, "repository": str(repo), "common_dir": common_dir,
            "observed_at": utc_timestamp(observed_epoch),
            "base": {"requested": args.base, "oid": base_oid, "error": base_error},
            "read_only": True,
            "notes": ["current_is_the_worktree_containing_the_repo_argument",
                      "clean_is_not_cleanup_authorization",
                      "counts_are_path_entries_not_bytes; staged_and_unstaged_may_overlap",
                      "ignored_files_require_separate_review; submodule_contents_not_inventoried",
                      "age_evidence_is_a_lower_bound_from_first_retained_private_HEAD_reflog_entry_not_creation_or_idle_time",
                      "point_in_time_observations_not_atomic; missing_is_unknown"],
            "worktrees": [inspect(r, i, common_dir, current_top, base_oid, observed_epoch)
                          for i, r in enumerate(records)],
        }
        print(json.dumps(result, ensure_ascii=True, indent=2))
        return 0
    except GitError as exc:
        print(json.dumps({"schema_version": 1, "error": str(exc), "inspection": "unknown"}))
        return 2


if __name__ == "__main__":
    sys.exit(main())
