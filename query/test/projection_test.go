package query_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/standards-lab/sqlate"
	"github.com/standards-lab/sqlate/query"
	"github.com/standards-lab/sqlate/sqltest"
)

const base = "SELECT id, name, age FROM person"

type person struct {
	ID   string
	Name string
	Age  int64
}

func scanPerson(rows query.Row) (person, error) {
	var p person
	err := rows.Scan(&p.ID, &p.Name, &p.Age)
	return p, err
}

var projectionFiles = fstest.MapFS{
	"sql/person_view.sql":    {Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid\n--| field: name text\n--| field: age integer\n" + base + ";\n")},
	"sql/no_contract.sql":    {Data: []byte("--| tier: standard\nSELECT 1")},
	"sql/with_param.sql":     {Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid\nSELECT id FROM t WHERE tenant = {{tenant}}")},
	"sql/two_params.sql":     {Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid\n--| field: name text\nSELECT id, name FROM t WHERE tenant = {{tenant}} AND region = {{region}}")},
	"sql/expanded_param.sql": {Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid\nSELECT id FROM t WHERE id IN ({{ids...}})")},
	"sql/member.sql":         {Data: []byte("--| tier: standard\n--| key: org, id\n--| field: org uuid not null\n--| field: id uuid not null\n--| field: name text\nSELECT org, id, name FROM member")},
	"sql/tenant_member.sql":  {Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid not null\nSELECT id FROM member WHERE tenant = {{tenant}}")},
}

func projection(t *testing.T) query.Projection[person] {
	t.Helper()
	return catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("person_view").Project(scanPerson)
}

func counted(base, where, after, order, paging string) string {
	page := where
	switch {
	case after == "":
	case where == "":
		page = " WHERE " + after
	default:
		page = where + " AND " + after
	}
	return "SELECT q.*, c.sqlate_total FROM (SELECT COUNT(*) AS sqlate_total FROM (" + base + ") q" + where + ") c" +
		" LEFT JOIN (SELECT q.*, 1 AS sqlate_row FROM (" + base + ") q" + page + order + paging + ") q ON TRUE" + order
}

func people(n int) sqltest.Response {
	r := sqltest.Response{Columns: []string{"id", "name", "age"}}
	for i := range n {
		r.Rows = append(r.Rows, []driver.Value{string(rune('a' + i)), "P", int64(20 + i)})
	}
	return r
}

func TestList_ComposesOneCountedPageOverTheBase(t *testing.T) {
	db, rec := session(t, sqltest.WithTotal(people(2), 12))
	got, err := projection(t).List(context.Background(), db, query.Directives{
		Sort:    []query.Sort{{Field: "name", Descending: true}},
		Filters: []query.Filter{{Field: "age", Op: query.OpGe, Value: "21"}},
	}, query.Page{Number: 2, Size: 10})
	if err != nil || got.Total != 12 || len(got.Items) != 2 || got.Items[1].ID != "b" {
		t.Fatalf("List = %+v, %v", got, err)
	}
	if got.More || got.Next != "" {
		t.Errorf("a short page reported more = %v, next = %q", got.More, got.Next)
	}
	calls := rec.Calls()
	if len(calls) != 1 {
		t.Fatalf("ops = %v, want the counted page alone", rec.Ops())
	}
	if want := counted(base, " WHERE q.age >= CAST($1 AS integer)", "", " ORDER BY q.name DESC, q.id DESC", " OFFSET $2 ROWS FETCH NEXT $3 ROWS ONLY"); calls[0].SQL != want {
		t.Errorf("page sql = %q", calls[0].SQL)
	}
	if a := calls[0].Args; len(a) != 3 || a[0] != "21" || a[1] != 10 || a[2] != 11 {
		t.Errorf("page args = %v, want the filter value then offset 10, fetch 11", a)
	}
	if n := strings.Count(calls[0].SQL, "CAST($1 AS integer)"); n != 2 {
		t.Errorf("the filter's placeholder appears %d times, want once in the count and once in the page", n)
	}
	if rec.RowsLeaked() != 0 || rec.Pending() != 0 {
		t.Errorf("leaked = %d, pending = %d", rec.RowsLeaked(), rec.Pending())
	}
}

func TestList_OperatorLowering(t *testing.T) {
	cases := map[query.Op]struct {
		value any
		want  string
		args  []any
	}{
		query.OpEq:        {"x", "q.name = CAST($1 AS text)", []any{"x"}},
		query.OpNe:        {"x", "q.name <> CAST($1 AS text)", []any{"x"}},
		query.OpGt:        {"x", "q.name > CAST($1 AS text)", []any{"x"}},
		query.OpGe:        {"x", "q.name >= CAST($1 AS text)", []any{"x"}},
		query.OpLt:        {"x", "q.name < CAST($1 AS text)", []any{"x"}},
		query.OpLe:        {"x", "q.name <= CAST($1 AS text)", []any{"x"}},
		query.OpLike:      {"x%", "q.name LIKE CAST($1 AS text)", []any{"x%"}},
		query.OpIsNull:    {nil, "q.name IS NULL", nil},
		query.OpIsNotNull: {nil, "q.name IS NOT NULL", nil},
		query.OpIn:        {[]any{"x", "y"}, "q.name IN (CAST($1 AS text), CAST($2 AS text))", []any{"x", "y"}},
	}
	for op, c := range cases {
		t.Run(string(op), func(t *testing.T) {
			db, rec := session(t, sqltest.WithTotal(people(0), 0))
			_, err := projection(t).List(context.Background(), db, query.Directives{
				Filters: []query.Filter{{Field: "name", Op: op, Value: c.value}},
			}, query.Page{Number: 1, Size: 5})
			if err != nil {
				t.Fatal(err)
			}
			page := rec.Calls()[0]
			if page.SQL != counted(base, " WHERE "+c.want, "", " ORDER BY q.id", fmt.Sprintf(" OFFSET $%d ROWS FETCH NEXT $%d ROWS ONLY", len(c.args)+1, len(c.args)+2)) {
				t.Errorf("sql = %q", page.SQL)
			}
			if len(page.Args) != len(c.args)+2 {
				t.Errorf("args = %v, want %v then the paging bounds", page.Args, c.args)
			}
		})
	}
}

func TestList_KeyIsTheTieBreakerUnlessSortedBy(t *testing.T) {
	empty := sqltest.WithTotal(people(0), 0)
	db, rec := session(t, empty, empty, empty, empty)
	p := projection(t)
	ctx := context.Background()
	_, _ = p.List(ctx, db, query.Directives{}, query.Page{Number: 1, Size: 5})
	_, _ = p.List(ctx, db, query.Directives{Sort: []query.Sort{{Field: "id", Descending: true}}}, query.Page{Number: 1, Size: 5})
	_, _ = p.List(ctx, db, query.Directives{Sort: []query.Sort{{Field: "age"}, {Field: "name", Descending: true}}}, query.Page{Number: 3, Size: 5})
	_, _ = p.List(ctx, db, query.Directives{Sort: []query.Sort{{Field: "name", Descending: true}}}, query.Page{Number: 1, Size: 5})
	pages := rec.SQL(sqltest.OpQuery)
	for i, order := range []string{
		" ORDER BY q.id",
		" ORDER BY q.id DESC",
		" ORDER BY q.age, q.name DESC, q.id",
		" ORDER BY q.name DESC, q.id DESC",
	} {
		if want := counted(base, "", "", order, " OFFSET $1 ROWS FETCH NEXT $2 ROWS ONLY"); pages[i] != want {
			t.Errorf("page %d = %q, want %q", i, pages[i], want)
		}
	}
	if a := rec.Calls()[2].Args; a[0] != 10 || a[1] != 6 {
		t.Errorf("page 3 of 5 bound %v, want offset 10, fetch 6", a)
	}
}

func TestList_DirectiveErrorsUnwrapToErrDirectivesBeforeAnyIO(t *testing.T) {
	db, rec := session(t)
	p := projection(t)
	ok := query.Page{Number: 1, Size: 5}
	cases := map[string]struct {
		d    query.Directives
		page query.Page
	}{
		"page 0":         {query.Directives{}, query.Page{Number: 0, Size: 5}},
		"size 0":         {query.Directives{}, query.Page{Number: 1, Size: 0}},
		"unknown filter": {query.Directives{Filters: []query.Filter{{Field: "email", Op: query.OpEq, Value: "x"}}}, ok},
		"unknown sort":   {query.Directives{Sort: []query.Sort{{Field: "email"}}}, ok},
		"unknown op":     {query.Directives{Filters: []query.Filter{{Field: "name", Op: "matches", Value: "x"}}}, ok},
		"in not a slice": {query.Directives{Filters: []query.Filter{{Field: "name", Op: query.OpIn, Value: "x"}}}, ok},
		"in empty":       {query.Directives{Filters: []query.Filter{{Field: "name", Op: query.OpIn, Value: []any{}}}}, ok},
		"total mode":     {query.Directives{Total: 7}, ok},
	}
	for name, c := range cases {
		_, err := p.List(context.Background(), db, c.d, c.page)
		if !errors.Is(err, query.ErrDirectives) {
			t.Errorf("%s: err = %v, want ErrDirectives", name, err)
		}
	}
	continued := map[string]struct {
		after query.Cursor
		size  int
	}{
		"no cursor":          {"", 5},
		"size 0":             {"whatever", 0},
		"cursor unsupported": {"whatever", 5},
	}
	for name, c := range continued {
		_, err := p.Continue(context.Background(), db, query.Directives{}, c.after, c.size)
		if !errors.Is(err, query.ErrDirectives) {
			t.Errorf("Continue %s: err = %v, want ErrDirectives", name, err)
		}
	}
	var unknown *query.UnknownFieldError
	_, err := p.List(context.Background(), db, cases["unknown sort"].d, ok)
	if !errors.As(err, &unknown) || unknown.Use != query.FieldUseSort {
		t.Errorf("unknown sort = %v", err)
	}
	if len(rec.Calls()) != 0 {
		t.Errorf("rejected declarations were sent to the driver: %v", rec.Ops())
	}
}

type dataException struct{ code, msg string }

func (e dataException) Error() string    { return e.msg }
func (e dataException) SQLState() string { return e.code }

type invalidValueDialect struct{ sqltest.Dialect }

func (d invalidValueDialect) MapError(err error) error {
	if e, ok := errors.AsType[dataException](err); ok && strings.HasPrefix(e.SQLState(), "22") {
		return fmt.Errorf("%w: %w", sqlate.ErrInvalidValue, err)
	}
	return d.Dialect.MapError(err)
}

func TestList_EngineDataExceptionIsAnInvalidValue(t *testing.T) {
	pool, _ := sqltest.Open(t, sqltest.Response{Err: dataException{"22P02", `invalid input syntax for type uuid: "nope"`}})
	db := sqlate.Wrap(pool, invalidValueDialect{})
	_, err := projection(t).List(context.Background(), db, query.Directives{
		Filters: []query.Filter{{Field: "id", Op: query.OpEq, Value: "nope"}},
	}, query.Page{Number: 1, Size: 5})
	var invalid *query.InvalidValueError
	if !errors.As(err, &invalid) || !errors.Is(err, query.ErrDirectives) || !errors.Is(err, sqlate.ErrInvalidValue) {
		t.Fatalf("err = %v, want an InvalidValueError from the engine", err)
	}
	if !strings.Contains(err.Error(), "invalid input syntax for type uuid") {
		t.Errorf("the engine's reason is lost: %v", err)
	}
	if _, err := projection(t).One(context.Background(), db, "id", "nope"); err == nil {
		t.Error("One did not fail")
	}
}

func TestOne_ByField(t *testing.T) {
	db, rec := session(t, people(1), people(0))
	p := projection(t)
	got, err := p.One(context.Background(), db, "name", "P")
	if err != nil || got.ID != "a" {
		t.Fatalf("One = %+v, %v", got, err)
	}
	if rec.Calls()[0].SQL != "SELECT * FROM ("+base+") q WHERE q.name = CAST($1 AS text)" {
		t.Errorf("sql = %q", rec.Calls()[0].SQL)
	}
	if _, err := p.One(context.Background(), db, "name", "Q"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("no row = %v, want sql.ErrNoRows", err)
	}
	if _, err := p.One(context.Background(), db, "email", "x"); !errors.Is(err, query.ErrDirectives) {
		t.Errorf("unknown field = %v", err)
	}
}

func TestVerify_ProbesEveryContractField(t *testing.T) {
	db, rec := session(t)
	if err := projection(t).Verify(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	fields := "SELECT q.id, q.name, q.age FROM (" + base + ") q WHERE q.id = CAST(NULL AS uuid) AND q.name = CAST(NULL AS text) AND q.age = CAST(NULL AS integer)"
	cursor := "SELECT * FROM (" + base + ") q WHERE (q.id > CAST($1 AS uuid)) ORDER BY q.id OFFSET $2 ROWS FETCH NEXT $3 ROWS ONLY"
	countedCursor := counted(base, "", "(q.id > CAST($1 AS uuid))", " ORDER BY q.id", " OFFSET $2 ROWS FETCH NEXT $3 ROWS ONLY")
	if got := rec.SQL(sqltest.OpPrepare); len(got) != 3 || got[0] != fields || got[1] != cursor || got[2] != countedCursor {
		t.Errorf("probes = %q", got)
	}
	rec.FailPrepare = func(string) error { return errors.New(`column q.age does not exist`) }
	if err := projection(t).Verify(context.Background(), db); err == nil || !strings.Contains(err.Error(), "person_view: field contract") {
		t.Errorf("Verify = %v, want the base named", err)
	}
	rec.FailPrepare = func(q string) error {
		if strings.Contains(q, "ORDER BY") {
			return errors.New("syntax error near FETCH")
		}
		return nil
	}
	if err := projection(t).Verify(context.Background(), db); err == nil || !strings.Contains(err.Error(), "person_view: cursor page") {
		t.Errorf("Verify = %v, want the cursor page named", err)
	}
	rec.FailPrepare = func(q string) error {
		if strings.Contains(q, "COUNT(*) AS sqlate_total") {
			return errors.New("aggregate functions are not allowed here")
		}
		return nil
	}
	if err := projection(t).Verify(context.Background(), db); err == nil || !strings.Contains(err.Error(), "person_view: counted cursor page: ") || !strings.Contains(err.Error(), "aggregate functions") {
		t.Errorf("Verify = %v, want the counted cursor page named", err)
	}
}

func TestProject_RequiresAContractAndNoExpandedParameter(t *testing.T) {
	stmts := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{})
	for _, name := range []string{"no_contract", "expanded_param"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Project(%s) did not panic", name)
				}
			}()
			stmts.Statement(name).Project(scanPerson)
		}()
	}
	stmts.Statement("with_param").Project(scanPerson)
}

func TestProject_RefusesTheReservedNames(t *testing.T) {
	for name, role := range map[string]string{
		"sqlate_total": "the page's total",
		"sqlate_row":   "marking the page's rows",
	} {
		stmts := catalog().MustCompile(fstest.MapFS{
			"sql/v.sql": {Data: []byte("--| tier: standard\n--| key: id\n--| field: id uuid\n--| field: " + name + " integer\nSELECT id, 1 AS " + name + " FROM t")},
		}, "sql", sqltest.Dialect{})
		func() {
			defer func() {
				r := recover()
				if msg, _ := r.(string); !strings.Contains(msg, fmt.Sprintf("v: field %q is the name the library reserves for %s", name, role)) {
					t.Errorf("Project with a field %s: recover = %v", name, r)
				}
			}()
			stmts.Statement("v").Project(query.Scalar[string])
		}()
	}
}

func tenantView(t *testing.T, name string) query.Projection[string] {
	t.Helper()
	return catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement(name).Project(query.Scalar[string])
}

func ids(values ...string) sqltest.Response {
	r := sqltest.Response{Columns: []string{"id"}}
	for _, v := range values {
		r.Rows = append(r.Rows, []driver.Value{v})
	}
	return r
}

func TestList_BindsTheBasesOwnParametersBeforeTheRequests(t *testing.T) {
	db, rec := session(t, sqltest.WithTotal(ids("a"), 1))
	got, err := tenantView(t, "with_param").List(context.Background(), db, query.Directives{
		Filters: []query.Filter{{Field: "id", Op: query.OpEq, Value: "a"}},
	}, query.Page{Number: 1, Size: 5}, query.With("tenant", "t1"))
	if err != nil || got.Total != 1 || len(got.Items) != 1 {
		t.Fatalf("List = %+v, %v", got, err)
	}
	tenant := "SELECT id FROM t WHERE tenant = $1"
	calls := rec.Calls()
	if want := counted(tenant, " WHERE q.id = CAST($2 AS uuid)", "", " ORDER BY q.id", " OFFSET $3 ROWS FETCH NEXT $4 ROWS ONLY"); calls[0].SQL != want {
		t.Errorf("page sql = %q", calls[0].SQL)
	}
	if a := calls[0].Args; len(a) != 4 || a[0] != "t1" || a[1] != "a" || a[2] != 0 || a[3] != 6 {
		t.Errorf("page args = %v, want the base's value, the filter's, then the paging bounds", a)
	}
	if n := strings.Count(calls[0].SQL, "tenant = $1"); n != 2 {
		t.Errorf("the base's placeholder appears %d times, want once in the count and once in the page", n)
	}

	view := tenantView(t, "tenant_member")
	notZ := []query.Filter{{Field: "id", Op: query.OpNe, Value: "z"}}
	db, _ = session(t, sqltest.WithTotal(ids("a", "b"), 2))
	first, err := view.List(context.Background(), db, query.Directives{Filters: notZ}, query.Page{Number: 1, Size: 1}, query.With("tenant", "t1"))
	if err != nil || first.Next == "" {
		t.Fatalf("List = %+v, %v; want a cursor", first, err)
	}
	db, rec = session(t, sqltest.WithTotal(ids("b"), 2))
	next, err := view.Continue(context.Background(), db, query.Directives{Filters: notZ}, first.Next, 1, query.With("tenant", "t1"))
	if err != nil || next.Total != 2 || len(next.Items) != 1 || next.Items[0] != "b" {
		t.Fatalf("Continue = %+v, %v", next, err)
	}
	members := "SELECT id FROM member WHERE tenant = $1"
	c := rec.Calls()[0]
	if want := counted(members, " WHERE q.id <> CAST($2 AS uuid)", "(q.id > CAST($3 AS uuid))", " ORDER BY q.id", " OFFSET $4 ROWS FETCH NEXT $5 ROWS ONLY"); c.SQL != want {
		t.Errorf("continued sql = %q", c.SQL)
	}
	if a := c.Args; len(a) != 5 || a[0] != "t1" || a[1] != "z" || a[2] != "a" || a[3] != 0 || a[4] != 2 {
		t.Errorf("continued args = %v, want the base's, the filter's, the cursor's, then the paging bounds", a)
	}
}

func TestOne_BindsTheBasesOwnParameters(t *testing.T) {
	db, rec := session(t, ids("a"))
	got, err := tenantView(t, "with_param").One(context.Background(), db, "id", "a", query.With("tenant", "t1"))
	if err != nil || got != "a" {
		t.Fatalf("One = %q, %v", got, err)
	}
	c := rec.Calls()[0]
	if c.SQL != "SELECT * FROM (SELECT id FROM t WHERE tenant = $1) q WHERE q.id = CAST($2 AS uuid)" {
		t.Errorf("sql = %q", c.SQL)
	}
	if a := c.Args; a[0] != "t1" || a[1] != "a" {
		t.Errorf("args = %v", a)
	}
}

func TestList_BaseArgumentsMergeLeftToRight(t *testing.T) {
	db, rec := session(t, sqltest.WithTotal(sqltest.Response{Columns: []string{"id", "name"}}, 0))
	p := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("two_params").Project(query.Scalar[string])
	d, page := query.Directives{}, query.Page{Number: 1, Size: 5}
	if _, err := p.List(context.Background(), db, d, page, query.With("tenant", "first").With("region", "eu"), query.With("tenant", "second")); err != nil {
		t.Fatal(err)
	}
	if a := rec.Calls()[0].Args; a[0] != "second" || a[1] != "eu" {
		t.Errorf("args = %v, want the later tenant and the earlier region", a)
	}
}

func TestList_MissingBaseArgumentIsAnArgumentErrorBeforeAnyIO(t *testing.T) {
	db, rec := session(t)
	p := tenantView(t, "with_param")
	d, page := query.Directives{}, query.Page{Number: 1, Size: 5}
	var missing *query.ArgumentError
	_, err := p.List(context.Background(), db, d, page)
	if !errors.As(err, &missing) || missing.Statement != "with_param" || missing.Name != "tenant" {
		t.Errorf("List = %v, want an ArgumentError naming the base and the parameter", err)
	}
	if _, err := p.One(context.Background(), db, "id", "a"); !errors.As(err, &missing) {
		t.Errorf("One = %v, want an ArgumentError", err)
	}
	if errors.Is(err, query.ErrDirectives) {
		t.Error("a missing base argument is the caller's defect, not a request error")
	}
	if len(rec.Calls()) != 0 {
		t.Errorf("a missing base argument reached the driver: %v", rec.Ops())
	}
}

func TestList_TotalNoneSkipsTheCount(t *testing.T) {
	db, rec := session(t, people(2))
	got, err := projection(t).List(context.Background(), db, query.Directives{
		Total: query.TotalNone,
	}, query.Page{Number: 1, Size: 5})
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != query.NoTotal || len(got.Items) != 2 {
		t.Errorf("List = %+v, want %d rows and no total", got, 2)
	}
	if ops := rec.Ops(); len(ops) != 1 || ops[0] != sqltest.OpQuery {
		t.Errorf("ops = %v, want the page alone", ops)
	}
	if got := rec.Calls()[0].SQL; got != "SELECT * FROM ("+base+") q ORDER BY q.id OFFSET $1 ROWS FETCH NEXT $2 ROWS ONLY" {
		t.Errorf("sql = %q, want the plain page", got)
	}
}

func TestList_MoreReportsTheRowPastThePage(t *testing.T) {
	db, rec := session(t, sqltest.WithTotal(people(3), 9))
	got, err := projection(t).List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !got.More || len(got.Items) != 2 || got.Items[1].ID != "b" {
		t.Fatalf("List = %+v", got)
	}
	if got.Next != "" {
		t.Errorf("next = %q, want none over a nullable key", got.Next)
	}
	if rec.RowsLeaked() != 0 {
		t.Errorf("the row past the page leaked the row set")
	}
}

func TestList_ScannerNeverSeesTheTotalColumn(t *testing.T) {
	type row struct {
		ID   string `db:"id"`
		Name string `db:"name"`
		Age  int64  `db:"age"`
	}
	db, _ := session(t, sqltest.WithTotal(people(2), 2))
	view := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("person_view").Project(query.Scanner[row]())
	got, err := view.List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 5})
	if err != nil || got.Total != 2 || len(got.Items) != 2 || got.Items[1].Age != 21 {
		t.Fatalf("List = %+v, %v", got, err)
	}
}

func TestList_TheScansDestinationsAreLeftAsGiven(t *testing.T) {
	var spare []any
	scan := func(rows query.Row) (person, error) {
		var p person
		dest := make([]any, 3, 4)
		dest[0], dest[1], dest[2] = &p.ID, &p.Name, &p.Age
		err := rows.Scan(dest...)
		spare = dest[:4]
		return p, err
	}
	db, _ := session(t, sqltest.WithTotal(people(1), 1))
	view := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("person_view").Project(scan)
	got, err := view.List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 5})
	if err != nil || got.Total != 1 || got.Items[0].Age != 20 {
		t.Fatalf("List = %+v, %v", got, err)
	}
	if spare[3] != nil {
		t.Errorf("the count was written into the caller's slice: %v", spare[3])
	}
}

func TestList_ReadsTheTotalFromWithTotalsColumn(t *testing.T) {
	db, _ := session(t, sqltest.WithTotal(people(2), 7))
	got, err := projection(t).List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 5})
	if err != nil || got.Total != 7 || len(got.Items) != 2 {
		t.Errorf("List over WithTotal = %+v, %v; want 2 items of 7", got, err)
	}
}

func TestList_RefusesACountedPageWithoutItsTotalColumnLast(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		page sqltest.Response
		want string
	}{
		{
			name: "count not last",
			page: sqltest.Response{Columns: []string{"id", "sqlate_total", "name", "age"}, Rows: [][]driver.Value{{"a", int64(1), "P", int64(20)}}},
			want: `query: person_view: a counted page's last column is "age", not sqlate_total`,
		},
		{
			name: "no count",
			page: people(1),
			want: `query: person_view: a counted page's last column is "age", not sqlate_total`,
		},
		{
			name: "no row mark",
			page: sqltest.Response{Columns: []string{"id", "name", "age", "sqlate_total"}, Rows: [][]driver.Value{{"a", "P", int64(20), int64(1)}}},
			want: `query: person_view: a counted page's next-to-last column is "age", not sqlate_row`,
		},
		{
			name: "the count alone",
			page: sqltest.Response{Columns: []string{"sqlate_total"}, Rows: [][]driver.Value{{int64(1)}}},
			want: `query: person_view: a counted page's next-to-last column is "", not sqlate_row`,
		},
		{
			name: "base outputs the total's name",
			page: sqltest.WithTotal(sqltest.Response{Columns: []string{"id", "name", "age", "SQLATE_TOTAL"}, Rows: [][]driver.Value{{"a", "P", int64(20), int64(5)}}}, 1),
			want: "query: person_view: the base outputs a column named sqlate_total, which the library reserves",
		},
		{
			name: "base outputs the row mark's name",
			page: sqltest.WithTotal(sqltest.Response{Columns: []string{"id", "name", "age", "Sqlate_Row"}, Rows: [][]driver.Value{{"a", "P", int64(20), int64(5)}}}, 1),
			want: "query: person_view: the base outputs a column named sqlate_row, which the library reserves",
		},
	}
	for _, c := range cases {
		db, rec := session(t, c.page)
		_, err := projection(t).List(ctx, db, query.Directives{}, query.Page{Number: 1, Size: 5})
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: List err = %v, want %q", c.name, err, c.want)
		}
		if rec.RowsLeaked() != 0 {
			t.Errorf("%s: the refused page leaked its row set", c.name)
		}
	}
	db, _ := session(t, members("c"))
	_, err := memberView(t).Continue(ctx, db, query.Directives{}, issue(t, nil), 2)
	if want := `query: member: a counted page's last column is "name", not sqlate_total`; err == nil || err.Error() != want {
		t.Errorf("Continue err = %v, want %q", err, want)
	}
}

func TestList_AWrongDestinationCountNamesTheVisibleColumns(t *testing.T) {
	short := func(rows query.Row) (person, error) {
		var p person
		return p, rows.Scan(&p.ID, &p.Name)
	}
	view := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("person_view").Project(short)
	db, _ := session(t, sqltest.WithTotal(people(1), 1))
	_, err := view.List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 5})
	if want := "sql: expected 3 destination arguments in Scan, not 2"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want %q", err, want)
	}
	db, _ = session(t, people(1))
	_, uncounted := view.List(context.Background(), db, query.Directives{Total: query.TotalNone}, query.Page{Number: 1, Size: 5})
	if err == nil || uncounted == nil || err.Error() != uncounted.Error() {
		t.Errorf("counted err = %v, uncounted err = %v; want the same", err, uncounted)
	}
}

func TestList_AScanThatDoesNotReadItsRowIsAnError(t *testing.T) {
	lazy := func(query.Row) (person, error) { return person{}, nil }
	view := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("person_view").Project(lazy)
	db, rec := session(t, sqltest.WithTotal(people(2), 2))
	_, err := view.List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 5})
	if err == nil || err.Error() != "query: person_view: the scan did not read its row, so the page's total is unread" {
		t.Errorf("err = %v", err)
	}
	if rec.RowsLeaked() != 0 {
		t.Error("the failed page leaked its row set")
	}
	db, _ = session(t, people(2))
	if _, err := view.List(context.Background(), db, query.Directives{Total: query.TotalNone}, query.Page{Number: 1, Size: 5}); err != nil {
		t.Errorf("TotalNone = %v", err)
	}
}

func TestList_AnEmptyCountedPageCarriesTheTotal(t *testing.T) {
	p := projection(t)
	ctx := context.Background()
	db, _ := session(t, sqltest.WithTotal(people(0), 0))
	got, err := p.List(ctx, db, query.Directives{}, query.Page{Number: 1, Size: 5})
	if err != nil || got.Total != 0 || len(got.Items) != 0 || got.More {
		t.Errorf("empty first page = %+v, %v; want total 0", got, err)
	}
	db, rec := session(t, sqltest.WithTotal(people(0), 7))
	got, err = p.List(ctx, db, query.Directives{}, query.Page{Number: 3, Size: 5})
	if err != nil || got.Total != 7 || len(got.Items) != 0 || got.More || got.Next != "" {
		t.Errorf("page past the end = %+v, %v; want no items of 7", got, err)
	}
	if rec.RowsLeaked() != 0 {
		t.Error("the page past the end leaked its row set")
	}
	c := issue(t, nil)
	db, _ = session(t, sqltest.WithTotal(members(), 4))
	continued, err := memberView(t).Continue(ctx, db, query.Directives{}, c, 2)
	if err != nil || continued.Total != 4 || len(continued.Items) != 0 || continued.More || continued.Next != "" {
		t.Errorf("empty continued page = %+v, %v; want no items of 4", continued, err)
	}
}

func TestList_SkipsTheEmptyPagesPlaceholderRowUnscanned(t *testing.T) {
	scanned := 0
	scan := func(rows query.Row) (person, error) {
		scanned++
		return scanPerson(rows)
	}
	view := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("person_view").Project(scan)
	placeholder := sqltest.Response{
		Columns: []string{"id", "name", "age", "sqlate_row", "sqlate_total"},
		Rows:    [][]driver.Value{{nil, nil, nil, nil, int64(3)}},
	}
	db, _ := session(t, placeholder)
	got, err := view.List(context.Background(), db, query.Directives{}, query.Page{Number: 2, Size: 5})
	if err != nil || got.Total != 3 || len(got.Items) != 0 || got.More {
		t.Errorf("List over the placeholder row = %+v, %v; want no items of 3", got, err)
	}
	if scanned != 0 {
		t.Errorf("the scan ran %d times over the placeholder row", scanned)
	}
}

func TestList_ACountedPageWithNoRowIsAnError(t *testing.T) {
	db, _ := session(t, sqltest.Response{Columns: []string{"id", "name", "age", "sqlate_row", "sqlate_total"}})
	_, err := projection(t).List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 5})
	if want := "query: person_view: a counted page returned no row, so its total is unread"; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestList_TotalIsNoTotalOnlyUnderTotalNone(t *testing.T) {
	ctx := context.Background()
	for _, page := range []sqltest.Response{people(0), people(2)} {
		for number := 1; number <= 3; number++ {
			db, _ := session(t, sqltest.WithTotal(page, 2), page)
			counted, err := projection(t).List(ctx, db, query.Directives{}, query.Page{Number: number, Size: 5})
			if err != nil || counted.Total == query.NoTotal {
				t.Errorf("%d rows, page %d: TotalExact = %+v, %v; want a total", len(page.Rows), number, counted, err)
			}
			declined, err := projection(t).List(ctx, db, query.Directives{Total: query.TotalNone}, query.Page{Number: number, Size: 5})
			if err != nil || declined.Total != query.NoTotal {
				t.Errorf("%d rows, page %d: TotalNone = %+v, %v; want NoTotal", len(page.Rows), number, declined, err)
			}
		}
	}
}

func TestList_TheTotalAgreesWithThePage(t *testing.T) {
	const size = 2
	for n := range 6 {
		table := people(n)
		for number := 1; number <= n/size+2; number++ {
			offset := (number - 1) * size
			page := sqltest.Response{Columns: table.Columns}
			if offset < n {
				page.Rows = table.Rows[offset:min(offset+size+1, n)]
			}
			db, _ := session(t, sqltest.WithTotal(page, int64(n)))
			got, err := projection(t).List(context.Background(), db, query.Directives{}, query.Page{Number: number, Size: size})
			if err != nil {
				t.Fatal(err)
			}
			end := offset + len(got.Items)
			if got.Total != n || (len(got.Items) > 0 && end > got.Total) || got.More != (end < got.Total) {
				t.Errorf("n=%d page %d: %+v disagrees with its total", n, number, got)
			}
		}
	}
}
