#!/bin/sh
# Entry point for cron: loads .env and the PATH that yt-dlp and claude live in.
cd "$(dirname "$0")" || exit 1
export PATH=/opt/homebrew/bin:$HOME/.local/bin:/usr/bin:/bin
set -a; . ./.env; set +a
exec ./yt-digest "$@"
