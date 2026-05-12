#!/usr/bin/env bash
#
# Load testing script for course registration system
# Usage:
#   ./tests.sh                    # Run all steps (generate, seed, warmup, test)
#   ./tests.sh generate           # Generate fake data only  
#   ./tests.sh seed               # Seed data into DB only
#   ./tests.sh warmup             # Warm up Redis caches via API calls
#   ./tests.sh test               # Run k6 load test only
#   ./tests.sh clean              # Clean test data from DBs
#
# Environment variables:
#   BASE_URL          - API base URL (default: http://localhost:8081/v1/api)
#   VUS               - Number of virtual users (default: 500)
#   ITERATIONS        - Number of iterations (default: 25000)
#   DURATION          - Test duration (default: 30m)
#   STUDENT_COUNT     - Number of students to generate (default: 25000)
#   SEMESTER_ID       - Semester ID for courses/classes (default: auto-detect from active period)
#   CLASS_SEMESTER    - Class semester code (default: 20251)
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
FAKER_DIR="$SCRIPT_DIR/../faker"
K6_DIR="$SCRIPT_DIR"

# ─── Default config ──────────────────────────────────────────────────────────
BASE_URL="${BASE_URL:-http://localhost:8081/v1/api}"
VUS="${VUS:-500}"
ITERATIONS="${ITERATIONS:-10000}"
DURATION="${DURATION:-30m}"
STUDENT_COUNT="${STUDENT_COUNT:-25000}"
CLASS_SEMESTER="${CLASS_SEMESTER:-20251}"
HOT_CLASS_COUNT="${HOT_CLASS_COUNT:-10}"  # how many hot classes for shard contention test
NUM_SHARDS=5                               # must match NumShards in registration.repository.go

# DB connection info (matching docker-compose.yml)
AUTH_DB_HOST="${AUTH_DB_HOST:-localhost}"
AUTH_DB_PORT="${AUTH_DB_PORT:-5432}"
AUTH_DB_USER="${AUTH_DB_USER:-auth_user}"
AUTH_DB_PASS="${AUTH_DB_PASS:-auth_pass}"
AUTH_DB_NAME="${AUTH_DB_NAME:-auth_db}"

COURSE_DB_HOST="${COURSE_DB_HOST:-localhost}"
COURSE_DB_PORT="${COURSE_DB_PORT:-5433}"
COURSE_DB_USER="${COURSE_DB_USER:-course_user}"
COURSE_DB_PASS="${COURSE_DB_PASS:-course_pass}"
COURSE_DB_NAME="${COURSE_DB_NAME:-course_db}"

REG_DB_HOST="${REG_DB_HOST:-localhost}"
REG_DB_PORT="${REG_DB_PORT:-5434}"
REG_DB_USER="${REG_DB_USER:-registration_user}"
REG_DB_PASS="${REG_DB_PASS:-registration_pass}"
REG_DB_NAME="${REG_DB_NAME:-registration_db}"

DECISION_DB_HOST="${DECISION_DB_HOST:-localhost}"
DECISION_DB_PORT="${DECISION_DB_PORT:-5435}"
DECISION_DB_USER="${DECISION_DB_USER:-decision_user}"
DECISION_DB_PASS="${DECISION_DB_PASS:-decision_pass}"
DECISION_DB_NAME="${DECISION_DB_NAME:-decision_db}"

REDIS_HOST="${REDIS_HOST:-localhost}"
REDIS_PORT="${REDIS_PORT:-6379}"
REDIS_PASS="${REDIS_PASS:-redis_pass}"

# ─── Colors ──────────────────────────────────────────────────────────────────
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log_info()  { echo -e "${BLUE}[INFO]${NC}  $*"; }
log_ok()    { echo -e "${GREEN}[OK]${NC}    $*"; }
log_warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

# ─── Helper: run psql via docker exec ────────────────────────────────────────
# Maps host:port to container name for docker exec
get_container_name() {
  local host="$1" port="$2"
  case "$port" in
    5432) echo "postgres_auth" ;;
    5433) echo "postgres_course" ;;
    5434) echo "postgres_registration" ;;
    5435) echo "postgres_decision" ;;
    *)    echo "" ;;
  esac
}

run_psql() {
  local host="$1" port="$2" user="$3" pass="$4" dbname="$5"
  shift 5

  # Try local psql first, fall back to docker exec
  if command -v psql &>/dev/null; then
    PGPASSWORD="$pass" psql -h "$host" -p "$port" -U "$user" -d "$dbname" -q "$@"
  else
    local container
    container=$(get_container_name "$host" "$port")
    if [[ -z "$container" ]]; then
      log_error "Cannot determine container for $host:$port and psql is not installed"
      exit 1
    fi
    docker exec -e PGPASSWORD="$pass" "$container" psql -U "$user" -d "$dbname" -q "$@"
  fi
}

# ─── Helper: copy file into container (for \COPY via docker exec) ────────────
copy_and_import() {
  local host="$1" port="$2" user="$3" pass="$4" dbname="$5"
  local table_cols="$6" csv_file="$7"
  shift 7

  if command -v psql &>/dev/null; then
    PGPASSWORD="$pass" psql -h "$host" -p "$port" -U "$user" -d "$dbname" -q \
      -c "\COPY $table_cols FROM '$csv_file' DELIMITER ',' CSV HEADER;"
  else
    local container
    container=$(get_container_name "$host" "$port")
    local tmp_file="/tmp/$(basename "$csv_file")"
    docker cp "$csv_file" "$container:$tmp_file"
    docker exec -e PGPASSWORD="$pass" "$container" \
      psql -U "$user" -d "$dbname" -q \
      -c "\COPY $table_cols FROM '$tmp_file' DELIMITER ',' CSV HEADER;"
  fi
}

# ─── Helper: auto-detect semester_id from active registration period ─────────
detect_semester_id() {
  if [[ -n "${SEMESTER_ID:-}" ]]; then
    echo "$SEMESTER_ID"
    return
  fi

  log_info "Auto-detecting semester_id from active registration period..." >&2
  local sid
  local reg_container
  reg_container=$(get_container_name "$REG_DB_HOST" "$REG_DB_PORT")
  if command -v psql &>/dev/null; then
    sid=$(PGPASSWORD="$REG_DB_PASS" psql -h "$REG_DB_HOST" -p "$REG_DB_PORT" \
      -U "$REG_DB_USER" -d "$REG_DB_NAME" -t -A \
      -c "SELECT semester_id FROM go_registration_periods WHERE is_active = true ORDER BY period_id LIMIT 1;" 2>/dev/null || true)
  elif [[ -n "$reg_container" ]]; then
    sid=$(docker exec "$reg_container" \
      psql -U "$REG_DB_USER" -d "$REG_DB_NAME" -t -A \
      -c "SELECT semester_id FROM go_registration_periods WHERE is_active = true ORDER BY period_id LIMIT 1;" 2>/dev/null || true)
  fi

  if [[ -z "$sid" ]]; then
    log_warn "No active period found, defaulting semester_id=1" >&2
    sid="1"
  fi
  echo "$sid"
}

# ─── Step 1: Generate fake data ─────────────────────────────────────────────
do_generate() {
  log_info "=== Generating fake data ==="

  local semester_id
  semester_id=$(detect_semester_id)
  log_info "Using semester_id=$semester_id, class_semester=$CLASS_SEMESTER, students=$STUDENT_COUNT"

  cd "$FAKER_DIR"

  # Ensure dependencies
  if [[ ! -d node_modules ]]; then
    log_info "Installing faker dependencies..."
    npm install --silent
  fi

  SEMESTER_ID="$semester_id" CLASS_SEMESTER="$CLASS_SEMESTER" STUDENT_COUNT="$STUDENT_COUNT" \
    node generator.js

  # Save semester_id for the seed step
  echo "$semester_id" > data/.semester_id

  log_ok "Generated data: $(wc -l < data/users.csv) users, $(wc -l < data/courses.csv) courses, $(wc -l < data/classes.csv) classes"

  # ── Generate registration_count.csv: 5 shards per class ──────────────────
  log_info "Generating registration_count.csv (${NUM_SHARDS} shards per class)..."
  awk -F',' -v n="$NUM_SHARDS" '
    BEGIN { print "class_id,shard_id,registration_count,max_capacity" }
    FNR == 1 { next }
    {
      class_id  = $1
      cap       = $7 + 0
      for (shard = 0; shard < n; shard++) {
        max_cap = (shard < (cap % n)) ? int(cap / n) + 1 : int(cap / n)
        print class_id "," shard ",0," max_cap
      }
    }
  ' "$(pwd)/data/classes.csv" > "$(pwd)/data/registration_count.csv"
  local shard_rows
  shard_rows=$(( $(wc -l < data/registration_count.csv) - 1 ))
  log_ok "Generated $shard_rows shard rows ($(( shard_rows / NUM_SHARDS )) classes × ${NUM_SHARDS} shards)"

  # ── Generate hot_classes.json for shard contention test ──────────────────
  log_info "Generating hot_classes.json (first ${HOT_CLASS_COUNT} classes)..."
  local k6_shard_dir="$K6_DIR/data/shardContention"
  mkdir -p "$k6_shard_dir"
  # classes.csv columns: class_id(1), semester_id(2), course_id(3), subject_id(4),
  #                       class_semester(5), group_class(6), theory_capacity(7), ...
  awk -F',' -v count="$HOT_CLASS_COUNT" '
    FNR == 1 { next }
    FNR-1 <= count {
      printf "%s{\"class_id\":%s,\"course_id\":%s,\"group_class\":\"%s\",\"theory_capacity\":%s}",
             (FNR==2 ? "[" : ","), $1, $3, $6, $7
    }
    END { print "]" }
  ' "$(pwd)/data/classes.csv" > "$k6_shard_dir/hot_classes.json"
  log_ok "Hot classes written to k6/data/shardContention/hot_classes.json"
}

# ─── Helper: flush Redis ─────────────────────────────────────────────────────
flush_redis() {
  if command -v redis-cli &>/dev/null; then
    redis-cli -h "$REDIS_HOST" -p "$REDIS_PORT" -a "$REDIS_PASS" FLUSHALL > /dev/null 2>&1
  else
    docker exec redis redis-cli -a "$REDIS_PASS" FLUSHALL > /dev/null 2>&1
  fi
}

# ─── Step 2: Seed data into databases ────────────────────────────────────────
do_seed() {
  log_info "=== Seeding data into databases ==="

  cd "$FAKER_DIR"

  # Check data files exist
  for f in data/users.csv data/students.csv data/courses.csv data/classes.csv data/student_course_terms.csv data/rooms.csv data/schedules.csv; do
    if [[ ! -f "$f" ]]; then
      log_error "Missing $f — run './tests.sh generate' first"
      exit 1
    fi
  done

  # 1) Insert missing subjects (required for FK on go_course)
  log_info "Ensuring subjects exist in course DB..."
  if command -v psql &>/dev/null; then
    run_psql "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
      -f sql/subjects.sql
  else
    local course_container
    course_container=$(get_container_name "$COURSE_DB_HOST" "$COURSE_DB_PORT")
    docker cp "$(pwd)/sql/subjects.sql" "$course_container:/tmp/subjects.sql"
    docker exec "$course_container" psql -U "$COURSE_DB_USER" -d "$COURSE_DB_NAME" -q -f /tmp/subjects.sql
  fi
  log_ok "Subjects upserted"

  # 2) Seed rooms, courses, classes, and schedules (order respects FK constraints)
  log_info "Seeding rooms, courses, classes, and schedules..."
  run_psql "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    -c "DELETE FROM go_schedule; DELETE FROM go_student_course_term; DELETE FROM go_class; DELETE FROM go_course; DELETE FROM go_room;"
  copy_and_import "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    "go_room (room_id, room_name, room_building, room_capacity)" "$(pwd)/data/rooms.csv"
  copy_and_import "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    "go_course (course_id, subject_id, semester_id)" "$(pwd)/data/courses.csv"
  copy_and_import "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    "go_class (class_id, semester_id, course_id, subject_id, class_semester, group_class, theory_capacity, practice_capacity, room_id, language, theory_lecturer, practice_lecturer, theory_instructor_id, practice_instructor_id, practice_room_id)" "$(pwd)/data/classes.csv"
  copy_and_import "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    "go_schedule (schedule_id, class_id, subject_id, class_group, day_of_week, period_start, period_end, room_id, campus, weeks, weeks_mask, time_slot, room_name, building, day_of_week_name)" "$(pwd)/data/schedules.csv"
  log_ok "Seeded $(( $(wc -l < data/rooms.csv) - 1 )) rooms, $(( $(wc -l < data/courses.csv) - 1 )) courses, $(( $(wc -l < data/classes.csv) - 1 )) classes, $(( $(wc -l < data/schedules.csv) - 1 )) schedules"

  # 2b) Seed student passed-subject records (prerequisite data)
  log_info "Seeding student course term (passed subjects)..."
  run_psql "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    -c "DELETE FROM go_student_course_term;"
  copy_and_import "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    "go_student_course_term (student_id, course_id, subject_id, class_id, semester_id, grade, status, subject_credits)" "$(pwd)/data/student_course_terms.csv"
  log_ok "Seeded $(( $(wc -l < data/student_course_terms.csv) - 1 )) student passed-subject records"

  # 3) Seed users + students
  log_info "Seeding users and students..."
  run_psql "$AUTH_DB_HOST" "$AUTH_DB_PORT" "$AUTH_DB_USER" "$AUTH_DB_PASS" "$AUTH_DB_NAME" \
    -c "DELETE FROM go_student; DELETE FROM go_user WHERE user_id >= 10000;"
  copy_and_import "$AUTH_DB_HOST" "$AUTH_DB_PORT" "$AUTH_DB_USER" "$AUTH_DB_PASS" "$AUTH_DB_NAME" \
    "go_user (user_id, user_account, user_password, user_email, user_name, user_phone, user_salt, user_gender, user_identity_card)" "$(pwd)/data/users.csv"
  copy_and_import "$AUTH_DB_HOST" "$AUTH_DB_PORT" "$AUTH_DB_USER" "$AUTH_DB_PASS" "$AUTH_DB_NAME" \
    "go_student (student_id, student_credit, student_enrollment_year, student_admission_date, student_gpa, student_department_id, user_id)" "$(pwd)/data/students.csv"
  log_ok "Seeded $(( $(wc -l < data/users.csv) - 1 )) users/students"

  # 4) Align active registration period with the generated semester_id
  local gen_sem_id=""
  if [[ -f data/.semester_id ]]; then
    gen_sem_id=$(cat data/.semester_id)
  else
    gen_sem_id=$(head -2 data/courses.csv | tail -1 | cut -d',' -f3)
  fi
  if [[ -n "$gen_sem_id" ]]; then
    log_info "Aligning active periods to semester_id=$gen_sem_id..."
    run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
      -c "UPDATE go_registration_periods SET is_active = false WHERE semester_id != $gen_sem_id AND is_active = true;"
    # Ensure at least one period with this semester_id is active
    run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
      -c "UPDATE go_registration_periods SET is_active = true WHERE semester_id = $gen_sem_id AND period_id = (SELECT period_id FROM go_registration_periods WHERE semester_id = $gen_sem_id ORDER BY period_id LIMIT 1);"
    log_ok "Only semester_id=$gen_sem_id periods are active"
  else
    log_warn "Could not determine semester_id — skipping period alignment"
  fi

  # 5) Clean registration data
  log_info "Cleaning registration data..."
  run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
    -c "DELETE FROM go_registration; DELETE FROM go_student_semester_credit; DELETE FROM go_registration_count;"
  log_ok "Registration data cleaned"

  # 6) Seed registration count shards from generated CSV
  log_info "Seeding go_registration_count (${NUM_SHARDS} shards per class)..."
  if [[ ! -f data/registration_count.csv ]]; then
    log_warn "data/registration_count.csv not found — regenerating..."
    awk -F',' -v n="$NUM_SHARDS" '
      BEGIN { print "class_id,shard_id,registration_count,max_capacity" }
      FNR == 1 { next }
      {
        class_id = $1; cap = $7 + 0
        for (shard = 0; shard < n; shard++) {
          max_cap = (shard < (cap % n)) ? int(cap / n) + 1 : int(cap / n)
          print class_id "," shard ",0," max_cap
        }
      }
    ' "$(pwd)/data/classes.csv" > "$(pwd)/data/registration_count.csv"
  fi
  copy_and_import "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
    "go_registration_count (class_id, shard_id, registration_count, max_capacity)" "$(pwd)/data/registration_count.csv"
  log_ok "Seeded $(( $(wc -l < data/registration_count.csv) - 1 )) shard rows into go_registration_count"

  # 6.5) Refresh materialized views
  log_info "Refreshing materialized views..."
  run_psql "$AUTH_DB_HOST" "$AUTH_DB_PORT" "$AUTH_DB_USER" "$AUTH_DB_PASS" "$AUTH_DB_NAME" \
    -c "REFRESH MATERIALIZED VIEW mv_user_rule_facts;"
  run_psql "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    -c "REFRESH MATERIALIZED VIEW mv_subject_rule_facts;"
  log_ok "Materialized views refreshed"

  # 7) Seed decision definitions
  log_info "Seeding decision definitions..."
  run_psql "$DECISION_DB_HOST" "$DECISION_DB_PORT" "$DECISION_DB_USER" "$DECISION_DB_PASS" "$DECISION_DB_NAME" \
    -f sql/decision_definitions.sql
  log_ok "Decision definitions seeded"

  # 8) Flush Redis cache
  log_info "Flushing Redis cache..."
  flush_redis || log_warn "Could not flush Redis (is it accessible?)"
  log_ok "Redis flushed"

  log_ok "=== All data seeded ==="
}

# ─── Step 2b: Warm up caches ────────────────────────────────────────────────
do_warmup() {
  log_info "=== Warming up caches ==="

  local SLOT_TTL=86400      # 24h — matches SlotTTL in Go
  local ENROLLED_TTL=7200   # 2h  — matches EnrolledSetTTL in Go

  # Shared temp directory — cleaned up on function return
  local tmpdir
  tmpdir=$(mktemp -d)
  trap "rm -rf '$tmpdir'" RETURN

  # ── Redis helper: run a single command ──────────────────────────────────
  run_redis_cmd() {
    if command -v redis-cli &>/dev/null; then
      redis-cli -h "$REDIS_HOST" -p "$REDIS_PORT" -a "$REDIS_PASS" \
        --no-auth-warning "$@" 2>/dev/null
    else
      docker exec redis redis-cli -a "$REDIS_PASS" --no-auth-warning "$@" 2>/dev/null
    fi
  }

  # ── Redis helper: execute a file of inline commands ──────────────────────
  # redis-cli reads one command per line from stdin (plain text, no RESP needed)
  pipe_redis_file() {
    local f="$1"
    if command -v redis-cli &>/dev/null; then
      redis-cli -h "$REDIS_HOST" -p "$REDIS_PORT" -a "$REDIS_PASS" \
        --no-auth-warning < "$f" > /dev/null 2>/dev/null
    else
      docker cp "$f" redis:/tmp/warmup_cmds.redis >/dev/null
      docker exec -i redis sh -c \
        "redis-cli -a '$REDIS_PASS' --no-auth-warning < /tmp/warmup_cmds.redis > /dev/null"
    fi
  }

  # ── Phase 1: Warm period info ────────────────────────────────────────────
  log_info "[1/5] Warming period info caches..."
  local period_id=""
  period_id=$(run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
    -t -A -c "SELECT period_id FROM go_registration_periods WHERE is_active = true ORDER BY period_id LIMIT 1;" \
    2>/dev/null || true)

  if [[ -n "$period_id" ]]; then
    # These responses will populate the period list + period detail caches in registration service
    curl -s -o /dev/null "$BASE_URL/period" &
    curl -s -o /dev/null "$BASE_URL/period/$period_id" &
    wait
    log_ok "  Period caches warmed (period_id=$period_id)"
  else
    log_warn "  No active period found, skipping period cache warmup"
  fi

  # ── Phase 2: Auth token ──────────────────────────────────────────────────
  log_info "[2/5] Logging in to get auth token for class-fact warmup..."
  cd "$K6_DIR"
  local email password token login_resp
  email=$(python3 -c "import json; d=json.load(open('data/courseRegistration/students.json')); print(d[0]['user_email'])" 2>/dev/null || \
          node -e "const d=require('./data/courseRegistration/students.json'); console.log(d[0].user_email)" 2>/dev/null || echo "")
  password=$(python3 -c "import json; d=json.load(open('data/courseRegistration/students.json')); print(d[0]['user_password'])" 2>/dev/null || \
             node -e "const d=require('./data/courseRegistration/students.json'); console.log(d[0].user_password)" 2>/dev/null || echo "")

  token=""
  if [[ -n "$email" ]]; then
    login_resp=$(curl -s -X POST "$BASE_URL/auth/login" \
      -H "Content-Type: application/json" \
      -d "{\"email\": \"$email\", \"password\": \"$password\"}" 2>/dev/null || echo "")
    token=$(echo "$login_resp" | python3 -c "import sys,json; print(json.load(sys.stdin).get('data',{}).get('token',''))" 2>/dev/null || \
            echo "$login_resp" | node -e "let d='';process.stdin.on('data',c=>d+=c);process.stdin.on('end',()=>{try{const j=JSON.parse(d);console.log(j.data?.token||'');}catch{console.log('')}})" 2>/dev/null || echo "")
  fi

  # ── Phase 3: Warm class facts on course service ──────────────────────────
  log_info "[3/5] Warming class fact caches on course service..."
  if [[ -z "$token" ]]; then
    log_warn "  No auth token — skipping class fact warmup"
  else
    cd "$FAKER_DIR"
    local course_ids total count=0
    course_ids=$(tail -n +2 data/courses.csv | cut -d',' -f1 | sort -u)
    total=$(echo "$course_ids" | wc -l)
    for cid in $course_ids; do
      curl -s -o /dev/null \
        -H "Cookie: auth_token=$token" \
        "$BASE_URL/class/course/$cid" &
      count=$((count + 1))
      if (( count % 20 == 0 )); then
        wait
        printf "\r  Warmed %d / %d courses" "$count" "$total"
      fi
    done
    wait
    printf "\r  Warmed %d / %d courses\n" "$total" "$total"
    log_ok "  Class fact caches warmed"
  fi

  # ── Phase 4: Seed slot counters in Redis ─────────────────────────────────
  # Key: class:remaining_slots:{classID}   Value: theory_capacity - enrolled_count
  # TTL: 86400s (24h = SlotTTL)
  log_info "[4/5] Seeding slot counters in Redis..."
  cd "$FAKER_DIR"
  if [[ ! -f data/classes.csv ]]; then
    log_warn "  data/classes.csv not found — skipping slot counter warmup"
  else
    # Fetch current approved enrollment counts per class from registration DB
    # Output: class_id,count  (one per line, no header)
    run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
      -t -A -F ',' \
      -c "SELECT class_id, COUNT(*) FROM go_registration
          WHERE registration_status = 'approved'
          GROUP BY class_id;" \
      2>/dev/null > "$tmpdir/enroll_counts.csv" || true

    # Build inline redis-cli commands:
    #   SET class:remaining_slots:<id>  <remaining>  EX  86400
    # classes.csv columns: class_id(1), semester_id(2), course_id(3), subject_id(4),
    #                       class_semester(5), group_class(6), theory_capacity(7), ...
    # NOTE: use FILENAME instead of NR==FNR so the logic is safe when enroll_counts.csv is empty.
    awk -F',' -v ttl="$SLOT_TTL" \
        -v counts_file="$tmpdir/enroll_counts.csv" '
      FILENAME == counts_file {
        counts[$1] = $2 + 0
        next
      }
      FNR == 1 { next }   # skip CSV header of classes.csv
      {
        class_id  = $1
        capacity  = $7 + 0
        n         = (class_id in counts) ? counts[class_id] : 0
        remaining = capacity - n
        if (remaining < 0) remaining = 0
        key = "class:remaining_slots:" class_id
        printf "SET %s %d EX %d\n", key, remaining, ttl
      }
    ' "$tmpdir/enroll_counts.csv" "$FAKER_DIR/data/classes.csv" > "$tmpdir/slot_cmds.txt"

    local class_count
    class_count=$(wc -l < "$tmpdir/slot_cmds.txt")
    if (( class_count > 0 )); then
      pipe_redis_file "$tmpdir/slot_cmds.txt"
      log_ok "  Slot counters seeded for $class_count classes"
    else
      log_warn "  No class data found in classes.csv"
    fi
  fi

  # ── Phase 5: Rebuild enrolled sets from DB ───────────────────────────────
  # Key: enrolled:{studentID}:{periodID}   Type: Redis Set of class_ids
  # TTL: 7200s (2h = EnrolledSetTTL)
  # Needed for re-run scenarios where students already have approved registrations.
  log_info "[5/5] Rebuilding enrolled sets in Redis from existing registrations..."
  local reg_count
  reg_count=$(run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
    -t -A -c "SELECT COUNT(*) FROM go_registration WHERE registration_status = 'approved';" \
    2>/dev/null || echo "0")
  reg_count=$(echo "$reg_count" | tr -d '[:space:]')

  if [[ "$reg_count" -eq 0 ]]; then
    log_ok "  No existing registrations — enrolled sets not needed (fresh test)"
  else
    # Output: student_id|period_id|class_ids_space_separated  (one row per student+period)
    run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
      -t -A -F '|' \
      -c "SELECT student_id, period_id,
                 string_agg(class_id::text, ' ' ORDER BY class_id) AS class_ids
           FROM go_registration
           WHERE registration_status = 'approved'
           GROUP BY student_id, period_id;" \
      2>/dev/null > "$tmpdir/enrollments.txt" || true

    # Build redis inline commands: SADD + EXPIRE per student+period
    awk -F'|' -v ttl="$ENROLLED_TTL" '
      NF == 3 {
        student_id = $1
        period_id  = $2
        class_ids  = $3
        key = "enrolled:" student_id ":" period_id
        printf "SADD %s %s\n", key, class_ids
        printf "EXPIRE %s %d\n", key, ttl
      }
    ' "$tmpdir/enrollments.txt" > "$tmpdir/enrolled_cmds.txt"

    local set_count
    set_count=$(grep -c '^SADD' "$tmpdir/enrolled_cmds.txt" 2>/dev/null || echo 0)
    if (( set_count > 0 )); then
      pipe_redis_file "$tmpdir/enrolled_cmds.txt"
      log_ok "  Enrolled sets rebuilt for $set_count student+period pairs ($reg_count registrations)"
    else
      log_ok "  No approved registrations found — enrolled sets not needed"
    fi
  fi

  log_ok "=== Cache warmup complete ==="
}

# ─── Step 3: Run k6 load test ────────────────────────────────────────────────
do_test() {
  log_info "=== Running k6 load test ==="
  log_info "BASE_URL=$BASE_URL  VUs=$VUS  iterations=$ITERATIONS  duration=$DURATION"

  cd "$K6_DIR"

  k6 run test/courseRegistration.js \
    -e BASE_URL="$BASE_URL" \
    -e VUS="$VUS" \
    -e ITERATIONS="$ITERATIONS" \
    -e DURATION="$DURATION" \
    --insecure-skip-tls-verify
}

# ─── Step 3b: Run k6 shard contention test ────────────────────────────────────
# Focuses on go_registration_count sharding:
#   - Small pool of hot classes → high concurrent writes per class
#   - Validates shard distribution under load (random shard + SKIP LOCKED fallback)
#   - Reports: slot_acquired_total, slot_full_total, register_slot_duration_ms p99
do_test_shard() {
  local shard_vus="${SHARD_VUS:-${VUS}}"
  local shard_iter="${SHARD_ITERATIONS:-10000}"
  local shard_dur="${SHARD_DURATION:-5m}"

  log_info "=== Running shard contention test ==="
  log_info "BASE_URL=$BASE_URL  VUs=$shard_vus  iterations=$shard_iter  hot_classes=$HOT_CLASS_COUNT"

  # Ensure hot_classes.json exists
  if [[ ! -f "$K6_DIR/data/shardContention/hot_classes.json" ]]; then
    log_warn "hot_classes.json not found — run './tests.sh generate' first"
    exit 1
  fi
  # Ensure students.json exists
  if [[ ! -f "$K6_DIR/data/courseRegistration/students.json" ]]; then
    log_warn "students.json not found — run './tests.sh generate' first"
    exit 1
  fi

  # Re-seed shards to zero before the test so counts are fresh
  log_info "Resetting go_registration_count to zero before shard test..."
  run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
    -c "UPDATE go_registration_count SET registration_count = 0;"
  log_ok "Shard counts reset"

  cd "$K6_DIR"
  k6 run test/shardContention.js \
    -e BASE_URL="$BASE_URL" \
    -e VUS="$shard_vus" \
    -e ITERATIONS="$shard_iter" \
    -e DURATION="$shard_dur" \
    -e HOT_CLASS_COUNT="$HOT_CLASS_COUNT" \
    --insecure-skip-tls-verify
}

# ─── Clean test data ─────────────────────────────────────────────────────────
do_clean() {
  log_info "=== Cleaning test data ==="

  log_info "Cleaning registration data..."
  run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
    -c "DELETE FROM go_registration; DELETE FROM go_student_semester_credit; DELETE FROM go_registration_count;"

  log_info "Cleaning course data..."
  run_psql "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    -c "DELETE FROM go_schedule; DELETE FROM go_student_course_term; DELETE FROM go_class; DELETE FROM go_course; DELETE FROM go_room;"

  log_info "Cleaning auth data..."
  run_psql "$AUTH_DB_HOST" "$AUTH_DB_PORT" "$AUTH_DB_USER" "$AUTH_DB_PASS" "$AUTH_DB_NAME" \
    -c "DELETE FROM go_student; DELETE FROM go_user WHERE user_id >= 10000;"

  log_info "Flushing Redis..."
  flush_redis || true

  log_ok "=== Clean complete ==="
}

# ─── Main ────────────────────────────────────────────────────────────────────
main() {
  local cmd="${1:-all}"

  case "$cmd" in
    generate)
      do_generate
      ;;
    seed)
      do_seed
      ;;
    warmup)
      do_warmup
      ;;
    test)
      do_test
      ;;
    test-shard)
      do_test_shard
      ;;
    clean)
      do_clean
      ;;
    all)
      do_generate
      do_seed
      do_warmup
      do_test
      ;;
    *)
      echo "Usage: $0 {generate|seed|warmup|test|test-shard|clean|all}"
      exit 1
      ;;
  esac
}

main "$@" 
