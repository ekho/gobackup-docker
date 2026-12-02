import re
import subprocess


def git(*args):
    return subprocess.check_output(("git", *args), text=True, errors="replace")


stable_tag = re.compile(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)")
header = re.compile(r"([a-z][a-z0-9-]*)(?:\([^()]+\))?(!)?: .+", re.IGNORECASE)
breaking_note = re.compile(r"^BREAKING[ -]CHANGE: \S", re.MULTILINE)

versions = []
for tag in git("tag", "--merged", "HEAD").splitlines():
    match = stable_tag.fullmatch(tag)
    if match:
        versions.append((tuple(map(int, match.groups())), tag))

version, last_tag = max(versions, default=((0, 0, 0), ""))
revision_range = f"{last_tag}..HEAD" if last_tag else "HEAD"
messages = git("log", "-z", "--format=%B", revision_range).split("\0")
bump = 0
for message in messages:
    subject, _, body = message.partition("\n")
    match = header.fullmatch(subject)
    if not match:
        continue
    commit_type, breaking = match.groups()
    if breaking or breaking_note.search(body):
        bump = 3
        break
    bump = max(bump, {"feat": 2, "fix": 1, "perf": 1}.get(commit_type.lower(), 0))

major, minor, patch = version
if bump == 3:
    print(f"v{major + 1}.0.0")
elif bump == 2:
    print(f"v{major}.{minor + 1}.0")
elif bump == 1:
    print(f"v{major}.{minor}.{patch + 1}")
