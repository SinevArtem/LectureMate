#!/usr/bin/env bash
set -euo pipefail

CORES=$(nproc)
LOAD=$(cut -d' ' -f1 /proc/loadavg)

bar() {
  local pct=$1 width=24 filled
  filled=$((pct * width / 100))
  (( filled > width )) && filled=$width
  printf '['
  printf '%*s' "$filled" '' | tr ' ' '#'
  printf '%*s' "$((width - filled))" '' | tr ' ' '-'
  printf '] %3d%%' "$pct"
}

read -r MEM_TOTAL MEM_USED MEM_AVAIL < <(free -m | awk '/^Mem:/ {print $2, $3, $7}')
MEM_PCT=$((MEM_USED * 100 / MEM_TOTAL))
read -r DISK_PCT DISK_FREE < <(df -P / | awk 'NR==2 {gsub("%","",$5); print $5, $4/1048576}')
OLLAMA_MEM=$(docker exec lecturemate-ollama-1 ollama ps 2>/dev/null | awk 'NR==2 {print $4" "$5}' || true)

echo "=== ПРОЦЕССОР ($CORES ядер) ==="
printf 'Средняя нагрузка (1 мин): %s  ' "$LOAD"
awk -v l="$LOAD" -v c="$CORES" 'BEGIN {
  p = l / c * 100; if (p > 100) p = 100;
  printf "(%.0f%% от мощности)\n", p
}'
echo

echo "=== ОПЕРАТИВНАЯ ПАМЯТЬ ==="
printf '%s  занято %.1f из %.1f ГБ, свободно %.1f ГБ\n' "$(bar "$MEM_PCT")" \
  "$(awk -v v="$MEM_USED" 'BEGIN{print v/1024}')" \
  "$(awk -v v="$MEM_TOTAL" 'BEGIN{print v/1024}')" \
  "$(awk -v v="$MEM_AVAIL" 'BEGIN{print v/1024}')"
if [[ -n "$OLLAMA_MEM" ]]; then
  echo "Модель OCR загружена в память ($OLLAMA_MEM)."
else
  echo "Модель OCR сейчас выгружена (при первой проверке займёт ~2,2 ГБ и ~4,5 с на загрузку)."
fi
echo

echo "=== ДИСК ==="
printf '%s  свободно %.0f ГБ\n\n' "$(bar "${DISK_PCT%.*}")" "$DISK_FREE"

echo "=== КОНТЕЙНЕРЫ LECTUREMATE ==="
docker stats --no-stream --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}' 2>/dev/null || echo "Docker-контейнеры не запущены."
echo

awk -v l="$LOAD" -v c="$CORES" -v avail="$MEM_AVAIL" -v disk="$DISK_PCT" 'BEGIN {
  if (l > c * 1.5 || avail < 1000 || disk > 90) {
    print "ВЕРДИКТ: высокая нагрузка или мало ресурсов — закройте лишние программы."
  } else if (l > c * 0.5) {
    print "ВЕРДИКТ: компьютер активно работает (скорее всего, идёт распознавание), ресурсов хватает."
  } else {
    print "ВЕРДИКТ: компьютер почти свободен, ресурсов хватает с запасом."
  }
}'
