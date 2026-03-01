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
VUS="${VUS:-200}"
ITERATIONS="${ITERATIONS:-10000}"
DURATION="${DURATION:-30m}"
STUDENT_COUNT="${STUDENT_COUNT:-25000}"
CLASS_SEMESTER="${CLASS_SEMESTER:-20251}"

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
  for f in data/users.csv data/students.csv data/courses.csv data/classes.csv data/student_course_terms.csv; do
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

  # 2) Seed courses + classes
  log_info "Seeding courses and classes..."
  run_psql "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    -c "DELETE FROM go_student_course_term; DELETE FROM go_class; DELETE FROM go_course;"
  copy_and_import "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    "go_course (course_id, subject_id, semester_id)" "$(pwd)/data/courses.csv"
  copy_and_import "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    "go_class (class_id, semester_id, course_id, subject_id, class_semester, group_class, theory_capacity, practice_capacity, room_id)" "$(pwd)/data/classes.csv"
  log_ok "Seeded $(( $(wc -l < data/courses.csv) - 1 )) courses, $(( $(wc -l < data/classes.csv) - 1 )) classes"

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
    -c "DELETE FROM go_registration; DELETE FROM go_student_semester_credit;"
  log_ok "Registration data cleaned"

  # 6) Flush Redis cache
  log_info "Flushing Redis cache..."
  flush_redis || log_warn "Could not flush Redis (is it accessible?)"
  log_ok "Redis flushed"

  log_ok "=== All data seeded ==="
}

# ─── Step 2b: Warm up caches ────────────────────────────────────────────────
do_warmup() {
  log_info "=== Warming up caches ==="

  cd "$K6_DIR"

  # Get a valid auth token — login as first generated student from k6 data
  local email password token
  email=$(python3 -c "import json; d=json.load(open('data/courseRegistration/students.json')); print(d[0]['user_email'])" 2>/dev/null || \
          node -e "const d=require('./data/courseRegistration/students.json'); console.log(d[0].user_email)")
  password=$(python3 -c "import json; d=json.load(open('data/courseRegistration/students.json')); print(d[0]['user_password'])" 2>/dev/null || \
             node -e "const d=require('./data/courseRegistration/students.json'); console.log(d[0].user_password)")

  log_info "Logging in as $email to get auth token..."
  local login_resp
  login_resp=$(curl -s -X POST "$BASE_URL/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\": \"$email\", \"password\": \"$password\"}")

  token=$(echo "$login_resp" | python3 -c "import sys,json; print(json.load(sys.stdin).get('data',{}).get('token',''))" 2>/dev/null || \
          echo "$login_resp" | node -e "let d='';process.stdin.on('data',c=>d+=c);process.stdin.on('end',()=>{try{const j=JSON.parse(d);console.log(j.data?.token||j.token||'')}catch{console.log('')}})")
  if [[ -z "$token" ]]; then
    log_warn "Could not get auth token for cache warmup, skipping."
    log_warn "Login response: $login_resp"
    return 0
  fi
  log_ok "Got auth token"

  # Extract course IDs from CSV (skip header)
  cd "$FAKER_DIR"
  local course_ids
  course_ids=$(tail -n +2 data/courses.csv | cut -d',' -f1 | sort -u)
  local total
  total=$(echo "$course_ids" | wc -l)
  log_info "Warming cache for $total courses (GET /class/course/{id})..."

  local count=0
  for cid in $course_ids; do
    curl -s -o /dev/null -w '' \
      -H "Cookie: auth_token=$token" \
      "$BASE_URL/class/course/$cid" &

    count=$((count + 1))
    # Limit concurrency: 20 parallel requests
    if (( count % 20 == 0 )); then
      wait
      printf "\r  Warmed %d / %d courses" "$count" "$total"
    fi
  done
  wait
  printf "\r  Warmed %d / %d courses\n" "$total" "$total"

  log_ok "=== Cache warmup complete ==="
}

# ─── Step 3: Run k6 load test ────────────────────────────────────────────────
do_test() {
  log_info "=== Running k6 load test ==="
  log_info "BASE_URL=$BASE_URL  VUs=$VUS  iterations=$ITERATIONS  duration=$DURATION"

  cd "$K6_DIR"

  k6 run test/courseRegistration.js \
    -e BASE_URL="$BASE_URL" \
    -u "$VUS" \
    --iterations "$ITERATIONS" \
    --duration "$DURATION" \
    --insecure-skip-tls-verify
}

# ─── Clean test data ─────────────────────────────────────────────────────────
do_clean() {
  log_info "=== Cleaning test data ==="

  log_info "Cleaning registration data..."
  run_psql "$REG_DB_HOST" "$REG_DB_PORT" "$REG_DB_USER" "$REG_DB_PASS" "$REG_DB_NAME" \
    -c "DELETE FROM go_registration; DELETE FROM go_student_semester_credit;"

  log_info "Cleaning course data..."
  run_psql "$COURSE_DB_HOST" "$COURSE_DB_PORT" "$COURSE_DB_USER" "$COURSE_DB_PASS" "$COURSE_DB_NAME" \
    -c "DELETE FROM go_student_course_term; DELETE FROM go_class; DELETE FROM go_course;"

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
      echo "Usage: $0 {generate|seed|warmup|test|clean|all}"
      exit 1
      ;;
  esac
}

main "$@" 
