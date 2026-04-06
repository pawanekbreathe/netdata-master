# Smart Test Runner

Detect what changed and run only the relevant tests. Optional argument: `$ARGUMENTS` (e.g. `go`, `c`, `rust`, `all`, or a specific package path).

---

## Step 1: Detect Changed Files

If `$ARGUMENTS` specifies a language (`go`, `c`, `rust`, `python`, `all`), skip detection and go to Step 2.

Otherwise, run these commands to detect changes:
```bash
git diff --name-only HEAD 2>/dev/null
git status --short 2>/dev/null
```

Categorize changed files:
- **Go** — `src/go/**/*.go`
- **C/C++** — `src/**/*.c`, `src/**/*.h`
- **Rust** — `src/crates/**/*.rs`
- **Python** — `src/collectors/python.d.plugin/**/*.py`
- **YAML** — `**/*.yaml`, `**/*.yml`
- **Shell** — `**/*.sh`

---

## Step 2: Run Tests by Language

### Go Tests

```bash
cd src/go

# Check formatting (report if any file would change)
go fmt ./...

# Static analysis
go vet -tests=false ./...

# Unit tests with race detection
go test ./... -race -count=1 -timeout=300s
```

If only specific packages changed, scope the run to those packages:
```bash
go test github.com/netdata/netdata/go/plugins/pkg/<changed_pkg>/... -race -v -count=1
```

If changed files are in a collector directory (`src/go/plugin/*/collector/<name>/`), also run the collector-specific tests verbosely:
```bash
go test ./plugin/.../collector/<name>/... -race -v -count=1
```

### C/C++ Tests

```bash
# Configure (use an existing build dir if present)
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Debug \
  -DCMAKE_C_FLAGS="-O1 -DNETDATA_INTERNAL_CHECKS=1 -DNETDATA_VERIFY_LOCKS=1"

# Build
cmake --build build --parallel

# Run unit tests
ctest --test-dir build -V --output-on-failure
```

If `tests/run-unit-tests.sh` exists, prefer it: `bash tests/run-unit-tests.sh`

### Rust Tests

```bash
cd src/crates
cargo test --workspace
```

For changes scoped to a specific crate:
```bash
cargo test -p <crate_name>
```

### YAML Validation

```bash
yamllint -c .yamllint.yml <changed_yaml_files>
```

### Shell Script Validation

```bash
shellcheck <changed_sh_files>
```

### Python Lint

```bash
flake8 <changed_py_files>
```

---

## Step 3: Collector-Specific Checks

If any changed Go files are inside a collector directory:
1. Run collector tests verbosely (see Go section above)
2. Check if `testdata/` fixtures are up to date with actual service responses
3. Automatically invoke `/verify-collector <name>` to check consistency

---

## Step 4: Summary Report

After all applicable tests complete:

```
Test Suite Results
──────────────────────────────────────
go fmt          PASS / MODIFIED (list files)
go vet          PASS / FAIL (show errors)
go test         PASS / FAIL (N tests, X failed)
cargo test      PASS / FAIL
yamllint        PASS / FAIL (list files with issues)
shellcheck      PASS / FAIL

Next steps (if failures):
- <specific fix instructions per failure>
```

If `$ARGUMENTS` is `all`, run every applicable suite regardless of what changed.
