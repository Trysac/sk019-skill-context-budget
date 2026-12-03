#!/bin/sh
# Lite context-budget scan. Usage: sh scan.sh <path>...
# Measures bytes/4 for SKILL.md, CLAUDE.md and AGENTS.md under each path and
# prints a ranking. Approximation: +-15% English, up to +-30% Spanish or code.
set -eu
[ "$#" -ge 1 ] || { echo "usage: sh scan.sh <path>..." >&2; exit 2; }
for p in "$@"; do
  [ -e "$p" ] || { echo "scan.sh: cannot read $p" >&2; exit 2; }
done
list=$(for p in "$@"; do
  if [ -d "$p" ]; then
    find "$p" -type f \( -name SKILL.md -o -name CLAUDE.md -o -name AGENTS.md \) -not -path '*/.git/*' -not -path '*/node_modules/*'
  else
    echo "$p"
  fi
done | LC_ALL=C sort -u)
[ -n "$list" ] || { echo "TOTAL 0 tokens (always 0, on demand 0), 0 files"; echo "note: bytes/4 approximation, +-15% English, up to +-30% Spanish or code"; exit 0; }
echo "$list" | while IFS= read -r f; do
  size=$(wc -c < "$f" | tr -d ' ')
  base=${f##*/}
  case "$base" in
    SKILL.md)
      LC_ALL=C awk -v size="$size" -v file="$f" '
        NR == 1 && $0 != "---" { exit }
        NR > 1 && $0 == "---" { done = 1; exit }
        /^(name|description):/ { cur = 1; always += length($0) - index($0, ":") ; next }
        /^[ \t]/ && cur { always += length($0); next }
        { cur = 0 }
        END {
          always = int((always + 3) / 4); total = int((size + 3) / 4)
          if (!done) { always = 0; flag = " frontmatter-unreadable" }
          d = total - always
          printf "%d %d %d skill %s%s\n", total, always, d, file, flag
        }' "$f" ;;
    *)
      t=$(( (size + 3) / 4 ))
      echo "$t $t 0 context $f" ;;
  esac
done | LC_ALL=C sort -k1,1nr -k5 | LC_ALL=C awk '
  { tot += $1; al += $2; od += $3; n++; line[n] = $0 }
  END {
    printf "tokens always on_demand kind path\n"
    for (i = 1; i <= n; i++) print line[i]
    printf "TOTAL %d tokens (always %d, on demand %d), %d files\n", tot, al, od, n
    print "note: bytes/4 approximation, +-15% English, up to +-30% Spanish or code"
  }'
