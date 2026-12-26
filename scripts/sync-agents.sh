#!/usr/bin/env bash
# Generates per-tool agent definitions from .agents/agents/ (the only source).
set -euo pipefail

python3 - <<'PY'
import json
import pathlib
import shutil

SOURCE = pathlib.Path(".agents/agents")
OPENCODE_ONLY = SOURCE / "opencode"

# capability -> tool names, per target
TOOLS = {
    "claude": {
        "read_files": ["Read"],
        "write_files": ["Write", "Edit"],
        "run_shell_command": ["Bash"],
        "code_intelligence": ["Grep", "Glob"],
        "use_skills": ["Skill"],
        "delegate_subagents": ["Agent"],
    },
    "gemini": {
        "read_files": ["read_file"],
        "write_files": ["write_file", "replace"],
        "run_shell_command": ["run_shell_command"],
        "code_intelligence": ["grep_search", "glob"],
    },
    "kiro": {
        "read_files": ["fs_read"],
        "write_files": ["fs_write"],
        "run_shell_command": ["execute_bash"],
        "code_intelligence": ["code"],
        "delegate_subagents": ["use_subagent"],
    },
}
CLAUDE_MODELS = {"high": "opus", "medium": "sonnet", "low": "haiku"}
OUTPUTS = {
    "claude": (pathlib.Path(".claude/agents"), ".md"),
    "gemini": (pathlib.Path(".gemini/agents"), ".md"),
    "kiro": (pathlib.Path(".kiro/agents"), ".json"),
    "opencode": (pathlib.Path(".opencode/agents"), ".md"),
}


def parse(path):
    _, front, body = path.read_text().split("---\n", 2)
    meta, key = {}, None
    for line in front.splitlines():
        if line.startswith("  - "):
            meta[key].append(line[4:].strip())
        elif ":" in line:
            key, value = line.split(":", 1)
            meta[key] = value.strip() or []
    return meta, body.strip()


def tools(target, meta):
    table = TOOLS[target]
    return [t for cap in meta.get("capabilities", []) for t in table.get(cap, [])]


def quote(text):
    # A JSON string is also a valid double-quoted YAML scalar.
    return json.dumps(text, ensure_ascii=False)


def markdown(front, body):
    return "---\n" + "\n".join(front) + "\n---\n\n" + body + "\n"


for directory, _ in OUTPUTS.values():
    directory.mkdir(parents=True, exist_ok=True)

written = {target: set() for target in OUTPUTS}


def emit(target, stem, content):
    directory, suffix = OUTPUTS[target]
    (directory / (stem + suffix)).write_text(content)
    written[target].add(stem + suffix)


for source in sorted(SOURCE.glob("*.md")):
    meta, body = parse(source)
    slug = meta["name"].lower().replace(" ", "-")
    head = [f"name: {slug}", f"description: {quote(meta['description'])}"]

    claude = head + [f"tools: {', '.join(tools('claude', meta))}"]
    if meta.get("tier") in CLAUDE_MODELS:
        claude.append(f"model: {CLAUDE_MODELS[meta['tier']]}")
    if meta.get("effort"):
        claude.append(f"effort: {meta['effort']}")
    emit("claude", source.stem, markdown(claude, body))

    gemini = head + ["kind: local", "tools:"]
    gemini += [f"  - {t}" for t in tools("gemini", meta)]
    emit("gemini", source.stem, markdown(gemini, body))

    kiro = {
        "name": meta["name"],
        "description": meta["description"],
        "tools": tools("kiro", meta),
        "prompt": body,
    }
    emit("kiro", source.stem, json.dumps(kiro, indent=2) + "\n")

    # "all": selectable as a primary agent and callable as a subagent.
    emit("opencode", source.stem, markdown(head + ["mode: all"], body))
    print(f"Synced: {source.name}")

# OpenCode-only agents are copied verbatim so other tools never see them.
for source in sorted(OPENCODE_ONLY.glob("*.md")):
    shutil.copy(source, OUTPUTS["opencode"][0] / source.name)
    written["opencode"].add(source.name)
    print(f"Synced (OpenCode only): {source.name}")

for target, (directory, suffix) in OUTPUTS.items():
    for stale in directory.glob("*" + suffix):
        if stale.name not in written[target]:
            stale.unlink()
            print(f"Removed stale: {stale}")

print("Agent sync complete")
PY
