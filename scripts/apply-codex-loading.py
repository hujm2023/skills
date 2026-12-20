#!/usr/bin/env python3
"""Preview/apply catalog-based user skill visibility without touching projects.

Python 3.9+; full TOML validation is available on Python 3.11+ (tomllib).
Only existing skills.config tables' enabled values are edited. Missing entries
are appended. Other TOML content and unrelated registry records are preserved.
"""
import argparse
import datetime
import json
import os
from pathlib import Path
import re
import shutil
import sys
import tempfile

try:
    import tomllib
except ImportError:
    tomllib = None

ROUTERS = ('go-code-governance', 'lark-dispatch', 'arkcli-dispatch',
           'writing-dispatch', 'diagram-dispatch')
OPTIONAL_ROUTERS = ('hjm-dev-workflow', 'argos', 'bytedcli')
VISIBLE = {'show-me', 'design-lark-chart', 'feishu-whiteboard-pro',
           'hjm-feishu-board', 'hjm-dev-workflow', 'kami', *ROUTERS}
TABLE = re.compile(r'(?m)^[ \t]*(\[\[?[^\r\n]+?\]\]?)[ \t]*(?:#[^\r\n]*)?$')
PATH_LINE = re.compile(r'(?m)^[ \t]*path[ \t]*=[ \t]*("(?:[^"\\\r\n]|\\.)*"|\'[^\'\r\n]*\')[ \t]*(?:#[^\r\n]*)?$')
ENABLED = re.compile(r'(?m)^([ \t]*enabled[ \t]*=[ \t]*)(true|false)([ \t]*(?:#[^\r\n]*)?)$')


def load_json(path, default):
    return json.loads(path.read_text()) if path.exists() else default


def group_catalogs(home, catalog_root):
    groups = {}
    for router in ROUTERS + OPTIONAL_ROUTERS:
        path = catalog_root / router / 'catalog.json'
        if router in OPTIONAL_ROUTERS and not path.is_file():
            path = home / '.agents/skills' / router / 'catalog.json'
            if not path.is_file():
                continue
        group = load_json(path, None)
        if not group or group.get('router') != router:
            raise ValueError('Missing/mismatched catalog for ' + router)
        groups[router] = group['members']
    return groups


def expand_path(value, home):
    if value.startswith('~/'):
        return home / value[2:]
    if value == '~':
        return home
    return Path(value)


def skill_name(path):
    text = path.read_text()
    if not text.startswith('---\n'):
        return None
    front = text.split('---', 2)[1]
    match = re.search(r'^name:\s*[\'"]?([\w:-]+)[\'"]?\s*$', front, re.M)
    return match.group(1).split(':')[-1] if match else None


def candidates(name, paths, home, warnings):
    allowed = [home / '.agents/skills', home / '.codex/skills']
    found = []
    for value in paths:
        path = expand_path(value, home)
        # Check lexical membership before resolving links into managed source repos.
        if not path.is_absolute() or '..' in path.parts or not any(root in path.parents for root in allowed):
            raise ValueError('Catalog path outside user skill roots: ' + value)
        if not path.is_file():
            continue
        if skill_name(path) != name:
            warnings.append({'name': name, 'path': str(path), 'reason': 'frontmatter-name-mismatch'})
            continue
        real = path.resolve()
        if real not in found:
            found.append(real)
    return found


def toml_string(value):
    if value.startswith("'"):
        return value[1:-1]
    # Paths produced here use TOML basic-string escapes compatible with JSON.
    # Use tomllib for uncommon existing TOML escapes when available; fail closed otherwise.
    if tomllib:
        return tomllib.loads('path = ' + value)['path']
    try:
        return json.loads(value)
    except json.JSONDecodeError as exc:
        raise ValueError('Unsupported existing path escape; rerun with Python 3.11+') from exc


def rewrite_config(text, desired, home):
    if tomllib:
        tomllib.loads(text)
    # A table-looking line inside a multiline string must never be edited.
    # This deliberately narrow editor does not interpret multiline TOML strings.
    if '"""' in text or "'''" in text:
        raise ValueError('Multiline TOML strings require manual review; no files changed')
    headers = list(TABLE.finditer(text))
    changes, seen = [], set()
    edits = []
    for idx, header in enumerate(headers):
        if header.group(1).replace(' ', '') != '[[skills.config]]':
            continue
        end = headers[idx + 1].start() if idx + 1 < len(headers) else len(text)
        block = text[header.end():end]
        paths = list(PATH_LINE.finditer(block))
        if len(paths) != 1:
            raise ValueError('Cannot safely parse skills.config path; no files changed')
        raw = toml_string(paths[0].group(1))
        path = expand_path(raw, home)
        if not path.is_absolute():
            continue  # Do not interpret existing relative/project paths from another cwd.
        real = path.resolve()
        if real not in desired:
            continue
        enabled = list(ENABLED.finditer(block))
        if len(enabled) > 1:
            raise ValueError('Duplicate enabled key in skills.config')
        seen.add(real)
        value = 'true' if desired[real] else 'false'
        if enabled:
            item = enabled[0]
            if item.group(2) == value:
                continue
            lo = header.end() + item.start(2)
            hi = header.end() + item.end(2)
            edits.append((lo, hi, value))
        else:
            # Reject malformed enabled declarations rather than introducing duplicate keys.
            if re.search(r'(?m)^[ \t]*enabled[ \t]*=', block):
                raise ValueError('Unsupported enabled value in skills.config')
            at = header.end() + paths[0].end()
            edits.append((at, at, '\nenabled = ' + value))
        changes.append({'path': str(real), 'enabled': desired[real], 'action': 'update'})
    for lo, hi, replacement in reversed(edits):
        text = text[:lo] + replacement + text[hi:]
    missing = sorted(set(desired) - seen, key=str)
    if missing:
        additions = ['# BEGIN portable skill catalog additions']
        for path in missing:
            additions += ['[[skills.config]]', 'path = ' + json.dumps(str(path), ensure_ascii=False),
                          'enabled = ' + ('true' if desired[path] else 'false'), '']
            changes.append({'path': str(path), 'enabled': desired[path], 'action': 'append'})
        additions += ['# END portable skill catalog additions', '']
        text = text.rstrip('\n') + '\n\n' + '\n'.join(additions)
    if tomllib:
        tomllib.loads(text)
    return text, changes


def make_plan(home, catalog_root):
    config_path = home / '.codex/config.toml'
    registry_path = home / '.codex/skill-loading/groups.json'
    old = load_json(registry_path, {'schema_version': 1, 'scopes': [], 'groups': [],
                                  'independent_skills': [], 'native_plugins_included': False})
    registry = json.loads(json.dumps(old))
    scopes = registry.setdefault('scopes', [])
    user_scopes = [scope for scope in scopes if scope.get('kind') == 'user']
    if not user_scopes:
        user_scopes = [{'kind': 'user'}]
        scopes.extend(user_scopes)
    for scope in user_scopes:
        scope['config'] = str(config_path)
    by_router = {g['router']['name']: g for g in registry.setdefault('groups', [])}
    desired, missing, warnings = {}, [], []
    catalogs = group_catalogs(home, catalog_root)
    preserve_visible = set(VISIBLE) | catalogs.keys()
    for group in old.get('groups', []):
        preserve_visible.update(c['name'].split(':')[-1] for c in group.get('children', [])
                                if c.get('visibility') == 'visible')
    for router, members in catalogs.items():
        router_paths = candidates(router, ['~/.agents/skills/' + router + '/SKILL.md',
                                           '~/.codex/skills/' + router + '/SKILL.md'], home, warnings)
        if not router_paths:
            missing.append({'name': router, 'reason': 'router-unavailable-group-not-hidden'})
            continue
        for path in router_paths:
            desired[path] = True
        group = by_router.get(router)
        if group is None:
            group = {'router': {'name': router}, 'children': []}
            registry['groups'].append(group)
        group['router']['path'] = str(router_paths[0])
        old_children = group.get('children', [])
        catalog_names = {m['name'] for m in members}
        # Preserve out-of-catalog records; update only this catalog's exact names.
        children = [c for c in old_children if c['name'].split(':')[-1] not in catalog_names]
        for member in members:
            name = member['name']
            paths = candidates(name, member['paths'], home, warnings)
            if not paths:
                missing.append({'name': name, 'router': router, 'reason': 'child-unavailable-no-config-edit'})
                continue
            enabled = name in preserve_visible or member.get('discovery') == 'independent'
            for path in paths:
                desired[path] = desired.get(path, False) or enabled
                template = next((c for c in old_children if c['name'].split(':')[-1] == name), {})
                record = dict(template)
                record.update(name=name, path=str(path), visibility='visible' if enabled else 'hidden')
                if enabled:
                    record.setdefault('visibility_reason', 'Independent entry preserved by catalog or existing registry')
                children.append(record)
        group['children'] = children
    for name in ['hjm-dev-workflow', 'kami']:
        paths = candidates(name, ['~/.agents/skills/' + name + '/SKILL.md',
                                  '~/.codex/skills/' + name + '/SKILL.md'], home, warnings)
        if not paths:
            missing.append({'name': name, 'reason': 'independent-entry-unavailable'})
            continue
        for path in paths:
            desired[path] = True
        entries = registry.setdefault('independent_skills', [])
        record = next((x for x in entries if x['name'] == name), None)
        if record is None:
            record = {'name': name}
            entries.append(record)
        record.update(path=str(paths[0]), visibility='visible')
    old_text = config_path.read_text() if config_path.exists() else ''
    new_text, changes = rewrite_config(old_text, desired, home)
    registry['catalog_loading'] = {'schema_version': 1, 'scope': 'user',
                                   'routers': list(catalogs), 'validation': 'configuration-only'}
    return config_path, registry_path, old_text, new_text, old, registry, changes, missing, warnings


def atomic_write(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    mode = path.stat().st_mode & 0o777 if path.exists() else 0o600
    fd, tmp = tempfile.mkstemp(prefix='.' + path.name + '.', dir=str(path.parent))
    try:
        with os.fdopen(fd, 'w') as output:
            output.write(text)
        os.chmod(tmp, mode)
        os.replace(tmp, path)
    finally:
        if os.path.exists(tmp):
            os.unlink(tmp)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--home', type=Path, default=Path.home())
    parser.add_argument('--catalog-root', type=Path, default=Path(__file__).resolve().parents[1] / 'skills')
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument('--dry-run', action='store_true', help='Preview only (default)')
    mode.add_argument('--apply', action='store_true', help='Back up and write user configuration and registry')
    args = parser.parse_args()
    home = args.home.expanduser().resolve()
    watched = [home / '.codex/config.toml', home / '.codex/skill-loading/groups.json']
    snapshots = {p: p.read_bytes() if p.exists() else None for p in watched}
    plan = make_plan(home, args.catalog_root.resolve())
    config, groups, before, after, old_registry, registry, changes, missing, warnings = plan
    registry_changed = old_registry != registry
    summary = {'mode': 'apply' if args.apply else 'dry-run', 'home': str(home),
               'config_changes': changes, 'registry_changed': registry_changed,
               'missing': missing, 'warnings': warnings,
               'toml_validation': 'tomllib' if tomllib else 'targeted-edit-only-python-without-tomllib',
               'client_discovery_verified': False}
    if args.apply and (before != after or registry_changed):
        backup = home / '.codex/skill-loading/backups' / datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%S.%fZ')
        backup.mkdir(parents=True, mode=0o700)
        for source in [config, groups]:
            if source.exists():
                shutil.copy2(source, backup / source.name)
                os.chmod(backup / source.name, 0o600)
        # Detect concurrent changes before replacing either file.
        if any((p.read_bytes() if p.exists() else None) != value for p, value in snapshots.items()):
            raise ValueError('Configuration changed during preview; rerun to avoid overwriting it')
        written = []
        try:
            if before != after:
                atomic_write(config, after)
                written.append(config)
            if registry_changed:
                atomic_write(groups, json.dumps(registry, ensure_ascii=False, indent=2) + '\n')
                written.append(groups)
        except OSError:
            for path in reversed(written):
                previous = snapshots[path]
                if previous is None:
                    path.unlink()
                else:
                    atomic_write(path, previous.decode('utf-8'))
            raise
        summary['backup'] = str(backup)
    print(json.dumps(summary, ensure_ascii=False, indent=2))


if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, KeyError) as exc:
        print('Error: ' + str(exc), file=sys.stderr)
        sys.exit(1)
