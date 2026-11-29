package sqlint_test

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/standards-lab/sqlate/sqlint"
)

func lint(fsys fs.FS, resolve sqlint.Resolver) []string {
	var lines []string
	cfg, err := sqlint.Load(fsys)
	if err != nil {
		lines = append(lines, strings.Split(err.Error(), "\n")...)
	}
	for _, f := range sqlint.Lint(fsys, cfg, resolve) {
		lines = append(lines, f.String())
	}
	return lines
}

func tree(config string) fstest.MapFS {
	return fstest.MapFS{
		"sqlint.toml":                          {Data: []byte(config)},
		"engine/sqlint.toml":                   {Data: []byte("[export.native_forms]\nreturning = '(?i)\\bRETURNING\\b'\ncast = '::'\n")},
		"domain/a/statements/edit.sql":         {Data: []byte("--| tier: standard\nUPDATE t\nSET a = {{a}}, {{> sql.guard_set}}\nWHERE {{> sql.guard_where}}")},
		"domain/a/statements/forgetful.sql":    {Data: []byte("--| tier: standard\nUPDATE t\nSET a = {{a}}, version = version + 1\nWHERE {{> sql.guard_where}}")},
		"domain/a/statements/unchecked.sql":    {Data: []byte("--| tier: standard\nUPDATE t SET a = {{a}}, {{> sql.guard_set}} WHERE id = {{id}}")},
		"domain/a/statements/version.sql":      {Data: []byte("--| tier: standard\nSELECT version FROM t WHERE {{> sql.guard_where}}")},
		"domain/a/statements/delete.sql":       {Data: []byte("--| tier: standard\nDELETE FROM t WHERE {{> sql.guard_where}}")},
		"domain/a/statements/insert_thing.sql": {Data: []byte("--| tier: standard\nINSERT INTO t VALUES ({{x}})")},
		"domain/a/statements/list.sql":         {Data: []byte("--| tier: standard\n-- header prose may mention {{x}}\nSELECT 1 -- but body comments may not: {{docs}}\n, '{{x}}', id::text FROM t RETURNING id")},
		"domain/a/statements/native.sql":       {Data: []byte("--| tier: native\n--| native: postgres — RETURNING\nINSERT INTO t VALUES (1) RETURNING id")},
		"domain/b/statements/broken.sql":       {Data: []byte("--| teir: standard\nSELECT 1")},
		"domain/c/statements/orphan.sql":       {Data: []byte("--| tier: standard\nSELECT 1 WHERE {{> org.nope}}")},
		"admin/x/statements/seed.sql":          {Data: []byte("--| tier: standard\nINSERT INTO t VALUES (1) RETURNING id")},
		"admin/x/patterns/identity.sql":        {Data: []byte("--| tier: native\nRETURNING id, version")},
		"admin/x/migrations/0001_a.up.sql":     {Data: []byte("--| transaction: none\nCREATE INDEX CONCURRENTLY i ON t (x); ANALYZE t")},
		"admin/x/migrations/0002_b.up.sql":     {Data: []byte("--| transaction none\nSELECT 1")},
		"docs/statements/notes.md":             {Data: []byte("ignored")},
	}
}

const config = `
engine = "engine"

[sources]
sql = "lib" # the path of the library's namespace is not read

[statements]
dirs = ["domain/*/statements", "admin/*/statements"]

[patterns]
dirs = ["admin/*/patterns"]

[migrations]
dirs = ["admin/*/migrations"]
`

func want(t *testing.T, findings []string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		found := false
		for _, f := range findings {
			found = found || strings.Contains(f, w)
		}
		if !found {
			t.Errorf("missing finding %q in:\n%s", w, strings.Join(findings, "\n"))
		}
	}
}

func reject(t *testing.T, findings []string, rejects ...string) {
	t.Helper()
	for _, f := range findings {
		for _, r := range rejects {
			if strings.Contains(f, r) {
				t.Errorf("unwanted finding: %s", f)
			}
		}
	}
}

func TestLint_FindsEachConvention(t *testing.T) {
	findings := lint(tree(config), nil)
	want(t, findings,
		"insert_thing.sql: named for its SQL verb",
		"list.sql:4: {{ inside a string literal",
		`list.sql:4: "::" (cast) in a standard-tier file`,
		`list.sql:4: "RETURNING" (returning) in a standard-tier file`,
		"list.sql:3: {{ inside a comment",
		"domain/b/statements: query: broken.sql: line 1: unknown declaration",
		`orphan.sql: include of unknown namespace "org" (registered: sql)`,
		`seed.sql:2: "RETURNING" (returning) in a standard-tier file`,
		"admin/x/patterns: query: pattern identity.sql (lint): a native pattern declares",
		"0001_a.up.sql: a non-transactional migration contains exactly one statement",
		"0002_b.up.sql: header: line 1",
		"forgetful.sql:4: includes guard_where in a SET statement without guard_set",
		"unchecked.sql:2: includes guard_set without guard_where",
	)
	reject(t, findings, "native.sql", "edit.sql", "version.sql", "delete.sql", "sqlint.toml")
}

func TestLint_OverrideRefinesOneDirectorySet(t *testing.T) {
	findings := lint(tree(config+"\n[statements.\"admin/*/statements\"]\nnative_forms = false\nverb_named = false\n"), nil)
	reject(t, findings, "seed.sql")
	want(t, findings, `list.sql:4: "RETURNING" (returning) in a standard-tier file`, "insert_thing.sql: named for its SQL verb")
}

func TestLint_RoleSwitchesOff(t *testing.T) {
	cfg := strings.NewReplacer("[statements]\n", "[statements]\nnative_forms = false\nguard = false\n", "[migrations]\n", "[migrations]\nsingle_statement = false\n").Replace(config)
	findings := lint(tree(cfg), nil)
	reject(t, findings, "in a standard-tier file", "contains exactly one statement", "includes guard_")
	want(t, findings, "0002_b.up.sql: header")
}

func TestLint_Defaults(t *testing.T) {
	fsys := tree(config)
	delete(fsys, "sqlint.toml")
	findings := lint(fsys, nil)
	want(t, findings,
		"insert_thing.sql: named for its SQL verb",
		"list.sql:4: {{ inside a string literal",
		`delete.sql: include of unknown namespace "sql" (registered: )`,
		"forgetful.sql:4: includes guard_where in a SET statement without guard_set",
		"0001_a.up.sql: a non-transactional migration contains exactly one statement",
	)
	reject(t, findings, "in a standard-tier file", "sqlint.toml")
}

func TestLoad_ReportsConfigurationErrors(t *testing.T) {
	cases := map[string]string{
		`statements: override "nope/*" names no entry of dirs`:                       config + "\n[statements.\"nope/*\"]\nnative_forms = false\n",
		`statements: override "domain/*/statements": "dirs" is not a switch`:         config + "\n[statements.\"domain/*/statements\"]\ndirs = [\"x\"]\n",
		`statements: "single_statement" is neither a switch of the role (verb_named`: strings.Replace(config, "[statements]\n", "[statements]\nsingle_statement = true\n", 1),
		"unknown key checks.x": config + "\n[checks]\nx = true\n",
		"sources.app: a path, or a table with path and overlay": source(`app = 3`),
	}
	for wantMsg, cfg := range cases {
		c, err := sqlint.Load(tree(cfg))
		if err == nil || !strings.Contains(err.Error(), "sqlint.toml: "+wantMsg) {
			t.Errorf("Load error = %v, want %q", err, wantMsg)
		}
		if c == nil || c.Engine != "engine" {
			t.Errorf("Load returned no configuration beside the error")
		}
	}
	if _, err := sqlint.Load(tree("engine = [")); err == nil || !strings.HasPrefix(err.Error(), "sqlint.toml: ") {
		t.Errorf("malformed TOML = %v", err)
	}
}

func TestLoad_RefusesMalformedExtensions(t *testing.T) {
	cases := []struct{ line, want string }{
		{`extensions = "example.com/ext"`, "extensions: a list of module paths"},
		{`extensions = ["example.com/ext", 3]`, "extensions: a list of module paths"},
		{`extensions = ["example.com/ext", ""]`, "extensions[1]: empty"},
		{`extensions = ["example.com/ext", "example.com/other", "example.com/ext"]`, `extensions[2]: "example.com/ext" is listed twice`},
	}
	for _, tc := range cases {
		c, err := sqlint.Load(tree(tc.line + "\n" + config))
		if err == nil || err.Error() != "sqlint.toml: "+tc.want {
			t.Errorf("Load(%s) error = %v, want the one line %q", tc.line, err, tc.want)
		}
		if c == nil || c.Engine != "engine" {
			t.Errorf("Load(%s) returned no configuration beside the error", tc.line)
		}
	}
	_, err := sqlint.Load(tree(`extensions = ["example.com/ext"]`))
	if err == nil || err.Error() != "sqlint.toml: extensions: listed without an engine" {
		t.Errorf("extensions without an engine: error = %v", err)
	}
}

func TestLoad_ReadsExtensions(t *testing.T) {
	c, err := sqlint.Load(tree(`extensions = ["example.com/ext", "example.com/other"]` + "\n" + config))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"example.com/ext", "example.com/other"}; !slices.Equal(c.Extensions, want) {
		t.Errorf("Extensions = %q, want %q", c.Extensions, want)
	}
}

func TestLoad_ExportsDeclaredEmptyFormsWithAReason(t *testing.T) {
	cases := map[string]struct {
		text   string
		forms  map[string]string
		reason string
	}{
		"empty with a reason": {"[export]\nreason = \"the module adds functions, not syntax\"\nnative_forms = {}\n", map[string]string{}, "the module adds functions, not syntax"},
		"forms with a reason": {"[export]\nreason = \"vectors\"\n[export.native_forms]\ndistance = '<->'\n", map[string]string{"distance": "<->"}, "vectors"},
		"absent":              {"[export]\npatterns = \"patterns\"\n", nil, ""},
	}
	for name, tc := range cases {
		c, err := sqlint.Load(tree(tc.text))
		if err != nil {
			t.Errorf("%s: Load error = %v", name, err)
			continue
		}
		if (c.Export.NativeForms == nil) != (tc.forms == nil) || !maps.Equal(c.Export.NativeForms, tc.forms) {
			t.Errorf("%s: NativeForms = %#v, want %#v", name, c.Export.NativeForms, tc.forms)
		}
		if c.Export.Reason != tc.reason {
			t.Errorf("%s: Reason = %q, want %q", name, c.Export.Reason, tc.reason)
		}
	}
	if _, err := sqlint.Load(tree("[export]\nreason = 3\n")); err == nil || !strings.HasPrefix(err.Error(), "sqlint.toml: ") {
		t.Errorf("a reason that is not a string: error = %v", err)
	}
}

func TestLint_ReportsResolutionFailures(t *testing.T) {
	cases := map[string]string{
		"sources.app: open missing":                      source(`app = "missing"`),
		"sources.app: noexport exports no patterns":      source(`app = "noexport"`),
		"engine: native_forms.bad: error parsing regexp": strings.Replace(config, `engine = "engine"`, `engine = "badengine"`, 1),
		"engine: open gone":                              strings.Replace(config, `engine = "engine"`, `engine = "gone"`, 1),
	}
	for wantMsg, cfg := range cases {
		fsys := tree(cfg)
		fsys["badengine/sqlint.toml"] = &fstest.MapFile{Data: []byte("[export.native_forms]\nbad = '(unclosed'\n")}
		fsys["noexport/sqlint.toml"] = &fstest.MapFile{Data: []byte("[patterns]\ndirs = [\"p\"]\n")}
		c, err := sqlint.Load(fsys)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		findings := sqlint.Lint(fsys, c, nil)
		found := false
		for _, f := range findings {
			found = found || (f.Path == sqlint.File && f.Line == 0 && strings.Contains(f.Message, wantMsg))
		}
		if !found {
			t.Errorf("missing finding %q against %s in:\n%v", wantMsg, sqlint.File, findings)
		}
		want(t, lint(fsys, nil), "insert_thing.sql: named for its SQL verb")
	}
}

func TestLint_NilConfigIsDefaultsAndFindingString(t *testing.T) {
	fsys := tree(config)
	delete(fsys, "sqlint.toml")
	defaults, err := sqlint.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	got, want := sqlint.Lint(fsys, nil, nil), sqlint.Lint(fsys, defaults, nil)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("nil configuration: %v\nwant the defaults': %v", got, want)
	}
	f := sqlint.Finding{Path: "a/b.sql", Line: 3, Message: "m"}
	if f.String() != "a/b.sql:3: m" || (sqlint.Finding{Path: "a/b.sql", Message: "m"}).String() != "a/b.sql: m" {
		t.Errorf("String = %q", f.String())
	}
}

func TestLint_RoleGlobsMatchBySegment(t *testing.T) {
	cases := []struct {
		glob, dir string
		want      bool
	}{
		{"**/statements", "domain/a/statements", true},
		{"**/statements", "statements", true},
		{"**/statements", "domain/a/statements/x", false},
		{"domain/*/statements", "domain/a/statements", true},
		{"domain/*/statements", "domain/a/b/statements", false},
		{"query/patterns", "query/patterns", true},
		{"admin/**", "admin/database/migrations", true},
		{"admin/**", "domain", false},
	}
	for _, c := range cases {
		fsys := fstest.MapFS{
			"sqlint.toml":               {Data: []byte("[statements]\ndirs = [\"" + c.glob + "\"]\n")},
			c.dir + "/insert_thing.sql": {Data: []byte("--| tier: standard\nINSERT INTO t VALUES (1)")},
		}
		finding := c.dir + "/insert_thing.sql: named for its SQL verb; name a statement for its operation"
		if got := slices.Contains(lint(fsys, nil), finding); got != c.want {
			t.Errorf("dirs %q over %s: linted as statements = %v, want %v", c.glob, c.dir, got, c.want)
		}
	}
}

func TestLint_ModulePathsAreTheDottedOnes(t *testing.T) {
	for value, module := range map[string]bool{
		"github.com/x/y": true,
		"example.org":    true,
		"a.b/c":          true,
		"query":          false,
		"admin/database": false,
	} {
		findings := lint(tree(source(`app = "`+value+`"`)), nil)
		resolved := slices.Contains(findings, "sqlint.toml: sources.app: no module resolution for "+value)
		opened := slices.Contains(findings, "sqlint.toml: sources.app: open "+value+": file does not exist")
		if resolved != module || opened == module {
			t.Errorf("%q: resolved as a module %v, opened as a directory %v; want module %v in:\n%s", value, resolved, opened, module, strings.Join(findings, "\n"))
		}
	}
}

func TestLint_ResolvesPackagePaths(t *testing.T) {
	packages := map[string]fstest.MapFS{
		"github.com/standards-lab/sqlate": {
			"sqlint.toml":              {Data: []byte("[export]\npatterns = \"patterns\"\n")},
			"patterns/paging.sql":      {Data: []byte("--| tier: standard\n OFFSET {{offset}} ROWS FETCH NEXT {{fetch}} ROWS ONLY")},
			"patterns/guard_where.sql": {Data: []byte("--| tier: standard\nid = {{id}} AND version = {{version}}")},
			"patterns/guard_set.sql":   {Data: []byte("--| tier: standard\nupdated_at = CURRENT_TIMESTAMP, version = version + 1")},
		},
		"github.com/standards-lab/sqlate/mysql": {
			"sqlint.toml":         {Data: []byte("[export]\noverlay = \"patterns\"\n[export.native_forms]\nlimit = '(?i)\\bLIMIT\\b'\n")},
			"patterns/paging.sql": {Data: []byte("--| tier: native\n--| native: mysql — LIMIT\n LIMIT {{fetch}} OFFSET {{offset}}")},
		},
	}
	resolve := sqlint.Resolver(func(module string) (fs.FS, error) {
		if p, ok := packages[module]; ok {
			return p, nil
		}
		return nil, fmt.Errorf("no module %s", module)
	})
	fsys := fstest.MapFS{
		"sqlint.toml": {Data: []byte(`
engine = "github.com/standards-lab/sqlate/mysql"
[sources]
lib = { path = "github.com/standards-lab/sqlate", overlay = "github.com/standards-lab/sqlate/mysql" }
[statements]
dirs = ["domain/*/statements"]
`)},
		"domain/a/statements/edit.sql":      {Data: []byte("--| tier: standard\nUPDATE t SET a = {{a}}, {{> lib.guard_set}} WHERE {{> lib.guard_where}}")},
		"domain/a/statements/forgetful.sql": {Data: []byte("--| tier: standard\nUPDATE t SET a = {{a}} WHERE {{> lib.guard_where}}")},
		"domain/a/statements/top.sql":       {Data: []byte("--| tier: standard\nSELECT 1 FROM t LIMIT 1")},
	}
	findings := lint(fsys, resolve)
	want(t, findings, `top.sql:2: "LIMIT" (limit) in a standard-tier file`, "forgetful.sql:2: includes guard_where in a SET statement without guard_set")
	reject(t, findings, "edit.sql", "sqlint.toml")

	fsys["sqlint.toml"] = &fstest.MapFile{Data: []byte("[sources]\nlib = \"github.com/standards-lab/sqlate\"\n[statements]\ndirs = [\"domain/*/statements\"]\n")}
	want(t, lint(fsys, nil), "sqlint.toml: sources.lib: no module resolution for github.com/standards-lab/sqlate")
}

func TestLint_BareDirectoryIsThePatternsThemselves(t *testing.T) {
	fsys := tree(source(`app = "admin/x/patterns"`))
	fsys["admin/x/patterns/identity.sql"] = &fstest.MapFile{Data: []byte("--| tier: native\n--| native: postgres — RETURNING\nRETURNING id, version")}
	fsys["domain/a/statements/create.sql"] = &fstest.MapFile{Data: []byte("--| tier: native\n--| native: postgres — RETURNING\nINSERT INTO t (a) VALUES ({{a}}) {{> app.identity}}")}
	findings := lint(fsys, nil)
	reject(t, findings, "create.sql", "sqlint.toml", "admin/x/patterns")
	want(t, findings, `orphan.sql: include of unknown namespace "org" (registered: app, sql)`)
}

func TestLint_HeaderFormsLintClean(t *testing.T) {
	overlay := readPostgres(t, "overlay/keyset.sql")
	cfg := strings.Replace(source(`app = { path = "admin/y/patterns", overlay = "admin/y/overlay" }`),
		`sql = "lib"`, `sql = { path = "nowhere", overlay = "pgoverlay" }`, 1)
	fsys := tree(cfg)
	fsys["pgoverlay/keyset.sql"] = &fstest.MapFile{Data: overlay}
	fsys["admin/y/patterns/window.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\n--| alternate: x, y\nBETWEEN {{low}} AND {{high}}")}
	fsys["admin/y/overlay/window.sql"] = &fstest.MapFile{Data: []byte("--| tier: native\n--| native: postgres — range\n<@ int4range({{x}}, {{y}})")}
	fsys["domain/d/statements/ranged.sql"] = &fstest.MapFile{Data: []byte("--| tier: native\n--| native: postgres — range\nSELECT id FROM t WHERE n {{> app.window}}")}
	fsys["domain/d/statements/folded.sql"] = &fstest.MapFile{Data: []byte("--| tier: native\n--| native: postgres — RETURNING\n--| port: read the row back\n--|   [port]: with a second statement\nINSERT INTO t (a) VALUES ({{a}}) RETURNING id")}
	fsys["domain/d/statements/pair.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\n--| field: a text not null\n--| field: b bigint not null\n--| field: note text\n--| key: a, b\nSELECT a, b, note FROM t")}
	findings := lint(fsys, nil)
	reject(t, findings, "domain/d/", "admin/y/", "sqlint.toml")
	want(t, findings, "insert_thing.sql: named for its SQL verb")

	fsys["admin/y/overlay/window.sql"] = &fstest.MapFile{Data: []byte("--| tier: native\n--| native: postgres — range\n<@ int4range({{z}}, {{y}})")}
	want(t, lint(fsys, nil), "sqlint.toml: query: overlay admin/y/overlay: window.sql declares slots [z y]")
}

const postgresTree = "../../postgres"

func readPostgres(t *testing.T, name string) []byte {
	t.Helper()
	if _, err := os.Stat(postgresTree); errors.Is(err, fs.ErrNotExist) {
		t.Skipf("the postgres tree %s is absent, as in the sqlint module zip; this test reads its %s", postgresTree, name)
	}
	data, err := os.ReadFile(filepath.Join(postgresTree, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func source(line string) string {
	return strings.Replace(config, "[sources]\n", "[sources]\n"+line+"\n", 1)
}

func TestNativeForms_TrippedOnceAndSilentOtherwise(t *testing.T) {
	engine := readPostgres(t, "sqlint.toml")
	tripped := map[string]string{
		"returning":    "INSERT INTO t (a) VALUES (1) returning id",
		"on_conflict":  "INSERT INTO t (a) VALUES (1) ON  CONFLICT DO NOTHING",
		"ilike":        "SELECT 1 FROM t WHERE name ILIKE 'x'",
		"concurrently": "CREATE INDEX CONCURRENTLY i ON t (a)",
		"limit":        "SELECT 1 FROM t LIMIT 1",
		"serial":       "CREATE TABLE s (id BIGSERIAL)",
		"jsonb":        "SELECT CAST(a AS jsonb) FROM t",
		"timestamptz":  "SELECT CAST(a AS timestamptz) FROM t",
		"cast":         "SELECT a::text FROM t",
		"pg_catalog":   "SELECT pg_advisory_lock(1)",
		"now":          "SELECT NOW()",
		"uuidv7":       "SELECT uuidv7()",
	}
	silent := []string{
		"SELECT serial_no, rate_limit, returning_at, jsonb_col FROM t",
		"SELECT 1 FROM t WHERE note = 'RETURNING pg_x a::b now() LIMIT'",
		"SELECT 1 FROM t WHERE note = 'it''s' AND a = 1 -- RETURNING :: now()",
		"-- a comment line: RETURNING, LIMIT, ON CONFLICT",
		"SELECT timestamp_tz, returning2 FROM t",
		`SELECT "returning", "pg_x", "ILIKE" FROM t`,
		"SELECT 1 /* RETURNING now() */ FROM t",
		"/* a block comment",
		"   RETURNING, LIMIT, ON CONFLICT",
		"*/ SELECT 1 FROM t",
	}
	fsys := fstest.MapFS{
		"sqlint.toml":        {Data: []byte("engine = \"engine\"\n[statements]\ndirs = [\"s\"]\n")},
		"engine/sqlint.toml": {Data: engine},
		"s/silent.sql":       {Data: []byte("--| tier: standard\n" + strings.Join(silent, "\n"))},
		"s/native.sql":       {Data: []byte("--| tier: native\n--| native: postgres — everything\n" + strings.Join(slices.Sorted(maps.Values(tripped)), "\n"))},
	}
	for name, line := range tripped {
		fsys["s/"+name+".sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\n" + line)}
	}
	findings := lint(fsys, nil)
	reject(t, findings, "silent.sql", "native.sql", "sqlint.toml")
	for name := range tripped {
		n := 0
		for _, f := range findings {
			if strings.Contains(f, name+".sql:2: ") && strings.Contains(f, "("+name+")") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s tripped %d times in:\n%s", name, n, strings.Join(findings, "\n"))
		}
	}
	if len(findings) != len(tripped) {
		t.Errorf("%d findings for %d forms:\n%s", len(findings), len(tripped), strings.Join(findings, "\n"))
	}
}

func TestLint_ReturningCommands(t *testing.T) {
	read := "--| tier: standard\nSELECT i.id, i.status FROM item i WHERE i.id = {{id}}"
	fsys := tree(config)
	fsys["domain/r/statements/item_by_id.sql"] = &fstest.MapFile{Data: []byte(read)}
	fsys["domain/r/statements/claim.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\n--| returning: item_by_id\nUPDATE item\nSET status = 'claimed', {{> sql.guard_set}}\nWHERE {{> sql.guard_where}} AND status = 'open'")}
	refused := map[string]string{
		"missing": "--| tier: standard\n--| returning: nowhere\nUPDATE item SET status = 'x' WHERE id = {{id}}",
		"purge":   "--| tier: standard\n--| returning: item_by_id\nDELETE FROM item WHERE id = {{id}}",
		"shaped":  "--| tier: standard\n--| returning: counted\nUPDATE item SET status = 'x' WHERE id = {{id}}",
	}
	for dir, text := range refused {
		fsys["domain/"+dir+"/statements/item_by_id.sql"] = &fstest.MapFile{Data: []byte(read)}
		fsys["domain/"+dir+"/statements/counted.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\nSELECT COUNT(*) FROM item i WHERE i.id = {{id}}")}
		fsys["domain/"+dir+"/statements/command.sql"] = &fstest.MapFile{Data: []byte(text)}
	}
	fsys["domain/n/statements/item_by_id.sql"] = &fstest.MapFile{Data: []byte(read)}
	fsys["domain/n/statements/retire.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\n--| returning: item_by_id\nUPDATE item SET status = 'retired' WHERE id = {{id}} RETURNING id")}
	findings := lint(fsys, nil)
	reject(t, findings, "domain/r/")
	want(t, findings,
		`domain/missing/statements: query: command.sql: returning read "nowhere" is not a statement of this directory`,
		`domain/purge/statements: query: command.sql: a returning command is an INSERT INTO or an UPDATE; this one starts "DELETE"`,
		`domain/shaped/statements: query: command.sql: returning read "counted" selects "COUNT(*)"`,
		`retire.sql:3: "RETURNING" (returning) in a standard-tier file`,
	)
}

func TestLint_MisspelledNotNull(t *testing.T) {
	fsys := tree(config)
	fsys["domain/f/statements/sized.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid not null\n--| field: size bigint nott null\nSELECT id, size FROM t")}
	want(t, lint(fsys, nil), `domain/f/statements: query: sized.sql: field declaration "size bigint nott null": the type contains "not" or "null"`)
}

func extensionTree(entries ...string) fstest.MapFS {
	cfg := `extensions = ["` + strings.Join(entries, `", "`) + `"]` + "\n" + config + "\n[statements.\"admin/*/statements\"]\nnative_forms = false\n"
	fsys := tree(cfg)
	fsys["vec/sqlint.toml"] = &fstest.MapFile{Data: []byte("[export.native_forms]\ncosine_distance = '<=>'\nreturning = '(?i)\\bRETURNING\\b'\n")}
	fsys["bare/notes.md"] = &fstest.MapFile{Data: []byte("no export")}
	fsys["formless/sqlint.toml"] = &fstest.MapFile{Data: []byte("[export]\nreason = \"no table\"\n")}
	fsys["unexplained/sqlint.toml"] = &fstest.MapFile{Data: []byte("[export]\nnative_forms = {}\n")}
	fsys["functions/sqlint.toml"] = &fstest.MapFile{Data: []byte("[export]\nreason = \"the extension adds functions, not syntax\"\nnative_forms = {}\n")}
	fsys["halfbad/sqlint.toml"] = &fstest.MapFile{Data: []byte("[export.native_forms]\nbad = '(unclosed'\ncontains = '@>'\n")}
	fsys["domain/v/statements/nearest.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\nSELECT id FROM t\nORDER BY v <=> {{q}}\n, '<=>' -- <=>\nWHERE area && {{box}} AND tags @> {{tags}}")}
	fsys["domain/v/statements/native.sql"] = &fstest.MapFile{Data: []byte("--| tier: native\n--| native: postgres, pgvector — <=> cosine distance\nSELECT id FROM t ORDER BY v <=> {{q}} WHERE area && {{box}} AND tags @> {{tags}}")}
	fsys["admin/x/statements/nearest.sql"] = &fstest.MapFile{Data: []byte("--| tier: standard\nSELECT id FROM t ORDER BY v <=> {{q}} WHERE area && {{box}}")}
	return fsys
}

var extensionModules = sqlint.Resolver(func(module string) (fs.FS, error) {
	if module == "example.com/geo" {
		return fstest.MapFS{"sqlint.toml": {Data: []byte("[export.native_forms]\noverlaps = '&&'\n")}}, nil
	}
	return nil, fmt.Errorf("no module %s", module)
})

func TestLint_ExtensionFormsJoinTheEngines(t *testing.T) {
	findings := lint(extensionTree("vec", "example.com/geo"), extensionModules)
	want(t, findings,
		`domain/v/statements/nearest.sql:3: "<=>" (cosine_distance, from vec) in a standard-tier file; declare the tier native and name the port`,
		`domain/v/statements/nearest.sql:5: "&&" (overlaps, from example.com/geo) in a standard-tier file; declare the tier native and name the port`,
		`domain/a/statements/list.sql:4: "RETURNING" (returning, from vec) in a standard-tier file; declare the tier native and name the port`,
	)
	if !slices.Contains(findings, `domain/a/statements/list.sql:4: "RETURNING" (returning) in a standard-tier file; declare the tier native and name the port`) {
		t.Errorf("the engine's finding changed:\n%s", strings.Join(findings, "\n"))
	}
	reject(t, findings, "nearest.sql:4:", "domain/v/statements/native.sql", "admin/x/statements/nearest.sql", "sqlint.toml")
	n := 0
	for _, f := range findings {
		if strings.Contains(f, "nearest.sql") {
			n++
		}
	}
	if n != 2 {
		t.Errorf("nearest.sql: %d findings, want 2:\n%s", n, strings.Join(findings, "\n"))
	}
}

func TestLint_ReportsExtensionFailures(t *testing.T) {
	cases := map[string]string{
		"nowhere":             "sqlint.toml: extensions: nowhere: open nowhere: file does not exist",
		"example.com/missing": "sqlint.toml: extensions: example.com/missing: no module example.com/missing",
		"bare":                "sqlint.toml: extensions: bare: bare declares no sqlint.toml",
		"formless":            "sqlint.toml: extensions: formless exports neither native forms nor a reason",
		"unexplained":         "sqlint.toml: extensions: unexplained exports neither native forms nor a reason",
		"halfbad":             "sqlint.toml: extensions: halfbad: native_forms.bad: error parsing regexp",
	}
	for entry, wantMsg := range cases {
		findings := lint(extensionTree(entry, "vec"), extensionModules)
		want(t, findings, wantMsg, `nearest.sql:3: "<=>" (cosine_distance, from vec)`, "insert_thing.sql: named for its SQL verb")
		sqlintFindings := 0
		for _, f := range findings {
			if strings.HasPrefix(f, "sqlint.toml: ") {
				sqlintFindings++
			}
		}
		if sqlintFindings != 1 {
			t.Errorf("%s: %d findings against sqlint.toml, want 1:\n%s", entry, sqlintFindings, strings.Join(findings, "\n"))
		}
	}
	want(t, lint(extensionTree("halfbad"), nil), `nearest.sql:5: "@>" (contains, from halfbad)`)
}

func TestLint_ExtensionWithAReasonAddsNothing(t *testing.T) {
	with := lint(extensionTree("functions", "vec"), nil)
	without := lint(extensionTree("vec"), nil)
	if !slices.Equal(with, without) {
		t.Errorf("findings with an empty table and a reason:\n%s\nwant those without the entry:\n%s", strings.Join(with, "\n"), strings.Join(without, "\n"))
	}
	reject(t, with, "sqlint.toml", "functions")
}
