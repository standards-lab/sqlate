package query_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/standards-lab/sqlate/query"
	"github.com/standards-lab/sqlate/sqltest"
)

func TestLoad_ExpandsPatternIncludes(t *testing.T) {
	st := load(t, "--| tier: standard\nUPDATE t SET a = {{a}}, {{> sql.guard_set}}\nWHERE {{> sql.guard_where}}")
	if st.Text() != "UPDATE t SET a = $1, updated_at = CURRENT_TIMESTAMP, version = version + 1\nWHERE id = $2 AND version = $3" {
		t.Errorf("text = %q", st.Text())
	}
	if got := st.Params(); !slices.Equal(got, []string{"a", "id", "version"}) {
		t.Errorf("params = %v", got)
	}
}

func TestLoad_RejectsBadIncludes(t *testing.T) {
	cases := map[string]string{
		"unqualified":       "{{> guard_where}}",
		"unknown namespace": "{{> org.lineage}}",
		"unknown pattern":   "{{> sql.nope}}",
	}
	for name, inc := range cases {
		_, err := catalog().Compile(fstest.MapFS{"sql/s.sql": {Data: []byte("--| tier: standard\nSELECT 1 WHERE " + inc)}}, "sql", sqltest.Dialect{})
		if err == nil || !strings.Contains(err.Error(), "s.sql") {
			t.Errorf("%s: err = %v, want a load error naming the file", name, err)
		}
	}
}

func TestGuard_OverIncludedPatterns(t *testing.T) {
	stmts := catalog().MustCompile(fstest.MapFS{
		"sql/edit.sql":    {Data: []byte("--| tier: standard\nUPDATE t SET a = {{a}}, {{> sql.guard_set}} WHERE {{> sql.guard_where}}")},
		"sql/version.sql": {Data: []byte("--| tier: standard\nSELECT version FROM t WHERE id = {{id}}")},
	}, "sql", sqltest.Dialect{})
	db, rec := session(t, sqltest.Response{Affected: 1})
	v, err := stmts.Statement("edit").Guarded(stmts.Statement("version"), "version").Run(context.Background(), db, 4, query.Args{"id": "x", "a": 1})
	if err != nil || v != 5 {
		t.Fatalf("Run = %d, %v", v, err)
	}
	if c := rec.Calls()[0]; c.Args[1] != "x" || c.Args[2] != int64(4) {
		t.Errorf("bound %v", c.Args)
	}
}

func TestOverlay_RespellsPagingForAPort(t *testing.T) {
	mysql := fstest.MapFS{"port/paging.sql": {Data: []byte("--| tier: native\n--| native: mysql — LIMIT/OFFSET\n LIMIT {{fetch}} OFFSET {{offset}}")}}
	c := query.MustCatalog(query.Patterns().Overlay(mysql, "port"))
	view := c.MustCompile(fstest.MapFS{
		"sql/v.sql": {Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid\nSELECT id FROM t")},
	}, "sql", sqltest.Dialect{}).Statement("v").Project(query.Scalar[string])
	db, rec := session(t, sqltest.Response{Columns: []string{"id"}}, sqltest.WithTotal(sqltest.Response{Columns: []string{"id"}}, 0))
	if _, err := view.List(context.Background(), db, query.Directives{Total: query.TotalNone}, query.Page{Number: 3, Size: 4}); err != nil {
		t.Fatal(err)
	}
	if _, err := view.List(context.Background(), db, query.Directives{}, query.Page{Number: 3, Size: 4}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{
		"SELECT * FROM (SELECT id FROM t) q ORDER BY q.id LIMIT $2 OFFSET $1",
		"SELECT q.*, c.sqlate_total FROM (SELECT COUNT(*) AS sqlate_total FROM (SELECT id FROM t) q) c LEFT JOIN (SELECT q.*, 1 AS sqlate_row FROM (SELECT id FROM t) q ORDER BY q.id LIMIT $2 OFFSET $1) q ON TRUE ORDER BY q.id",
	} {
		c := rec.Calls()[i]
		if c.SQL != want {
			t.Errorf("sql = %q", c.SQL)
		}
		if c.Args[0] != 8 || c.Args[1] != 5 {
			t.Errorf("args = %v", c.Args)
		}
	}
}

func TestOverlay_AcceptsAPatternsAlternateSlots(t *testing.T) {
	base := query.Publish("app", fstest.MapFS{
		"p/paging.sql": {Data: []byte("--| tier: standard\n--| alternate: x, y\nLIMIT {{a}}")},
	}, "p")
	if got := query.MustCatalog(base).Patterns()[0].Alternate; !slices.Equal(got, []string{"x", "y"}) {
		t.Errorf("alternate = %v", got)
	}
	alternate := fstest.MapFS{"o/paging.sql": {Data: []byte("--| tier: standard\nROWS {{x}} TO {{y}}")}}
	c, err := query.NewCatalog(base.Overlay(alternate, "o"))
	if err != nil {
		t.Fatalf("an overlay declaring the alternate slots: %v", err)
	}
	if got := c.Patterns()[0].Slots; !slices.Equal(got, []string{"x", "y"}) {
		t.Errorf("overlaid slots = %v", got)
	}
	unrelated := fstest.MapFS{"o/paging.sql": {Data: []byte("--| tier: standard\nLIMIT {{z}}")}}
	if _, err := query.NewCatalog(base.Overlay(unrelated, "o")); err == nil ||
		!strings.Contains(err.Error(), "declares slots [z]; app.paging has [a] (or alternate [x y])") {
		t.Errorf("an overlay declaring neither set = %v", err)
	}
}

func TestNewCatalog_RejectsWhatItCannotCompose(t *testing.T) {
	app := fstest.MapFS{"p/identity.sql": {Data: []byte("--| tier: standard\nRETURNING id, version")}}
	cases := map[string][]query.Source{
		"registered twice":                             {query.Patterns(), query.Publish("sql", app, "p")},
		`"sql" cannot be aliased`:                      {query.Patterns().As("lib")},
		"is the library's; publish under another name": {query.Publish("sql", app, "p")},
		"replaces no pattern":                          {query.Patterns().Overlay(app, "p")},
		"declares slots [n]":                           {query.Patterns().Overlay(fstest.MapFS{"o/paging.sql": {Data: []byte("--| tier: standard\nLIMIT {{n}}")}}, "o")},
		"not an identifier":                            {query.Publish("my-app", app, "p")},
		"pattern nope.sql (app)":                       {query.Publish("app", fstest.MapFS{"p/nope.sql": {Data: []byte("SELECT 1")}}, "p")},
		"patterns app: open":                           {query.Publish("app", app, "missing")},
	}
	for want, sources := range cases {
		_, err := query.NewCatalog(sources...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v", want, err)
		}
	}
	if got := query.MustCatalog(query.Patterns(), query.Publish("app", app, "p")).Namespaces(); !slices.Equal(got, []string{"app", "sql"}) {
		t.Errorf("Namespaces() = %v, want both in name order", got)
	}
}

func TestCompile_IncludesAcrossNamespacesAndAliases(t *testing.T) {
	app := query.Publish("app", fstest.MapFS{
		"p/identity.sql": {Data: []byte("--| tier: native\n--| native: postgres — RETURNING\nRETURNING id, version")},
	}, "p")
	files := fstest.MapFS{
		"sql/create.sql": {Data: []byte("--| tier: native\n--| native: postgres — RETURNING\nINSERT INTO t (a) VALUES ({{a}}) {{> lib.identity}}")},
		"sql/edit.sql":   {Data: []byte("--| tier: standard\nUPDATE t SET a = {{a}}, {{> sql.guard_set}} WHERE {{> sql.guard_where}}")},
	}
	c := query.MustCatalog(query.Patterns(), app.As("lib"))
	stmts := c.MustCompile(files, "sql", sqltest.Dialect{})
	if got := stmts.Statement("create").Text(); got != "INSERT INTO t (a) VALUES ($1) RETURNING id, version" {
		t.Errorf("create = %q", got)
	}
	if got := stmts.Statement("edit").Params(); !slices.Equal(got, []string{"a", "id", "version"}) {
		t.Errorf("edit params = %v", got)
	}
	if stmts.Statement("edit").Catalog() != c {
		t.Error("Catalog() is not the catalog the statement compiled against")
	}
}

func TestCompile_RefusesANativePatternInAStandardStatement(t *testing.T) {
	app := query.Publish("app", fstest.MapFS{"p/identity.sql": {Data: []byte("--| tier: native\n--| native: postgres — RETURNING\nRETURNING id")}}, "p")
	_, err := query.MustCatalog(query.Patterns(), app).Compile(fstest.MapFS{
		"sql/s.sql": {Data: []byte("--| tier: standard\nINSERT INTO t (a) VALUES (1) {{> app.identity}}")},
	}, "sql", sqltest.Dialect{})
	if err == nil || !strings.Contains(err.Error(), `native pattern "app.identity" in a standard-tier statement`) {
		t.Errorf("err = %v", err)
	}
}

func TestNewCatalog_RejectsMalformedPatterns(t *testing.T) {
	cases := map[string]string{
		"no tier":                 "SELECT {{a}}",
		"tier \"loose\"":          "--| tier: loose\nSELECT 1",
		"native pattern declares": "--| tier: native\nSELECT 1",
		"no native declaration":   "--| tier: standard\n--| native: postgres\nSELECT 1",
		"includes no pattern":     "--| tier: standard\n{{> sql.where}}",
	}
	for want, text := range cases {
		_, err := query.NewCatalog(query.Publish("t", fstest.MapFS{"f/x.sql": {Data: []byte(text)}}, "f"))
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "x.sql (t)") {
			t.Errorf("%s: err = %v", want, err)
		}
	}
}

func TestCatalog_PatternsReportsTheInventoryInOrder(t *testing.T) {
	c := query.MustCatalog(
		query.Publish("zeta", fstest.MapFS{"p/b.sql": {Data: []byte("--| tier: standard\nWHERE {{second}} = {{first}}")}}, "p"),
		query.Publish("alpha", fstest.MapFS{
			"p/z.sql": {Data: []byte("--| tier: native\n--| native: postgres — RETURNING\nRETURNING id")},
			"p/a.sql": {Data: []byte("--| tier: standard\nLIMIT {{n}}\n")},
		}, "p"),
	)
	want := []query.Pattern{
		{Namespace: "alpha", Name: "a", Tier: query.TierStandard, Slots: []string{"n"}, Text: "LIMIT {{n}}"},
		{Namespace: "alpha", Name: "z", Tier: query.TierNative, Native: "postgres — RETURNING", Slots: []string{}, Text: "RETURNING id"},
		{Namespace: "zeta", Name: "b", Tier: query.TierStandard, Slots: []string{"second", "first"}, Text: "WHERE {{second}} = {{first}}"},
	}
	got := c.Patterns()
	if len(got) != len(want) {
		t.Fatalf("inventory = %+v", got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.Namespace != w.Namespace || g.Name != w.Name || g.Tier != w.Tier || g.Native != w.Native || g.Text != w.Text ||
			!slices.Equal(g.Slots, w.Slots) || len(g.Alternate) != 0 {
			t.Errorf("pattern %d = %+v, want %+v", i, g, w)
		}
	}
}

func TestProjection_PanicsWithoutTheLibrarysPatterns(t *testing.T) {
	app := query.Publish("app", fstest.MapFS{"p/x.sql": {Data: []byte("--| tier: standard\nSELECT 1")}}, "p")
	db, rec := session(t)
	defer func() {
		r, _ := recover().(string)
		if !strings.Contains(r, "needs the library's patterns") {
			t.Errorf("recover() = %q, want a panic naming the missing library patterns", r)
		}
		if len(rec.Calls()) != 0 {
			t.Errorf("the read reached the driver: %v", rec.Ops())
		}
	}()
	view := query.MustCatalog(app).MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("person_view").Project(scanPerson)
	_, _ = view.List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 5})
}
