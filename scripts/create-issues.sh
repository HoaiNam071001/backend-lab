#!/usr/bin/env bash
# Tạo label, milestone và một issue cho mỗi chủ đề trong docs/topics.txt.
# Cần: gh đã đăng nhập (gh auth login). Chạy một lần.
#   ./scripts/create-issues.sh            # tạo thật
#   DRY_RUN=1 ./scripts/create-issues.sh  # chỉ in ra
set -euo pipefail
cd "$(dirname "$0")/.."

REPO="${REPO:-HoaiNam071001/backend-lab}"
run() { if [[ "${DRY_RUN:-}" == "1" ]]; then echo "+ $*"; else "$@"; fi; }

declare -A TITLE=(
  [db]="Database sâu" [concurrency]="Concurrency trong Go"
  [reliability]="Độ tin cậy" [performance]="Cache và hiệu năng"
  [design]="Thiết kế hệ thống" [security]="Bảo mật"
)

for g in db concurrency reliability performance design security; do
  run gh label create "$g" --repo "$REPO" --force >/dev/null
  run gh api "repos/$REPO/milestones" -f title="${TITLE[$g]}" >/dev/null 2>&1 || true
done
run gh label create topic --repo "$REPO" --force >/dev/null
run gh label create medium --repo "$REPO" --color FBCA04 --force >/dev/null
run gh label create hard --repo "$REPO" --color D93F0B --force >/dev/null

while IFS='|' read -r id slug group level title goal; do
  [[ -z "${id:-}" || "$id" == \#* ]] && continue
  body="$(cat <<EOF
**Mục tiêu:** ${goal}.

Thư mục: \`topics/${id}-${slug}/\`

- [ ] Bản naive
- [ ] Test hoặc script tái hiện vấn đề
- [ ] Bản solution (thử ít nhất hai cách nếu có)
- [ ] Đo trước và sau
- [ ] Điền NOTES.md
EOF
)"
  run gh issue create --repo "$REPO" \
    --title "[$group] $id. $title" \
    --body "$body" \
    --label "topic,$group,$level" \
    --milestone "${TITLE[$group]}"
done < docs/topics.txt
