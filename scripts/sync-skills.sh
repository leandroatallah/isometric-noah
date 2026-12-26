#!/usr/bin/env bash
# Links .agents/skills/ (the only source) into the tools that cannot read it.
# OpenCode and Gemini CLI read .agents/skills/ directly.
set -euo pipefail

SKILLS_DIR=".agents/skills"

for target in .claude/skills .kiro/skills; do
  mkdir -p "$target"
  find "$target" -mindepth 1 -maxdepth 1 -type l -delete
  for skill_dir in "$SKILLS_DIR"/*/; do
    name=$(basename "$skill_dir")
    ln -s "../../$SKILLS_DIR/$name" "$target/$name"
  done
done

echo "Skill symlinks created"
