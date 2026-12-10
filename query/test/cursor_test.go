package query_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/standards-lab/sqlate/query"
	"github.com/standards-lab/sqlate/sqltest"
)

type member struct {
	Org  string
	ID   string
	Name string
}

func scanMember(rows query.Row) (member, error) {
	var m member
	err := rows.Scan(&m.Org, &m.ID, &m.Name)
	return m, err
}

const memberBase = "SELECT org, id, name FROM member"

func members(values ...driver.Value) sqltest.Response {
	r := sqltest.Response{Columns: []string{"org", "id", "name"}}
	for _, v := range values {
		r.Rows = append(r.Rows, []driver.Value{"o", v, "M"})
	}
	return r
}

func memberView(t *testing.T) query.Projection[member] {
	t.Helper()
	return catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("member").Project(scanMember)
}

func issue(t *testing.T, sorts []query.Sort, filters ...query.Filter) query.Cursor {
	t.Helper()
	db, _ := session(t, sqltest.WithTotal(members("a", "b", "c"), 9))
	got, err := memberView(t).List(context.Background(), db, query.Directives{Sort: sorts, Filters: filters}, query.Page{Number: 1, Size: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !got.More || got.Next == "" {
		t.Fatalf("List = %+v, want a further page and a cursor", got)
	}
	return got.Next
}

func TestContinue_ContinuesFromThePagesLastItem(t *testing.T) {
	c := issue(t, nil)
	db, rec := session(t, sqltest.WithTotal(members("c"), 9))
	got, err := memberView(t).Continue(context.Background(), db, query.Directives{}, c, 2)
	if err != nil {
		t.Fatalf("Continue = %+v, %v", got, err)
	}
	if len(got.Items) != 1 || got.Items[0].ID != "c" || got.More || got.Next != "" {
		t.Errorf("continued page = %+v", got)
	}
	keyset := "(q.org > CAST($1 AS uuid) OR (q.org = CAST($1 AS uuid) AND q.id > CAST($2 AS uuid)))"
	calls := rec.Calls()
	if len(calls) != 1 {
		t.Fatalf("ops = %v, want the counted page alone", rec.Ops())
	}
	if want := counted(memberBase, "", keyset, " ORDER BY q.org, q.id", " OFFSET $3 ROWS FETCH NEXT $4 ROWS ONLY"); calls[0].SQL != want {
		t.Errorf("page sql = %q", calls[0].SQL)
	}
	if got.Total != 9 {
		t.Errorf("total = %d, want the count's 9", got.Total)
	}
	if a := calls[0].Args; len(a) != 4 || a[0] != "o" || a[1] != "b" || a[2] != 0 || a[3] != 3 {
		t.Errorf("page args = %v", a)
	}
}

func TestContinue_ADescendingOrderingComparesTheOtherWay(t *testing.T) {
	sorts := []query.Sort{{Field: "org", Descending: true}, {Field: "id", Descending: true}}
	c := issue(t, sorts)
	db, rec := session(t, sqltest.WithTotal(members("c"), 9))
	if _, err := memberView(t).Continue(context.Background(), db, query.Directives{Sort: sorts}, c, 2); err != nil {
		t.Fatal(err)
	}
	keyset := "(q.org < CAST($1 AS uuid) OR (q.org = CAST($1 AS uuid) AND q.id < CAST($2 AS uuid)))"
	want := counted(memberBase, "", keyset, " ORDER BY q.org DESC, q.id DESC", " OFFSET $3 ROWS FETCH NEXT $4 ROWS ONLY")
	if got := rec.Calls()[0].SQL; got != want {
		t.Errorf("page sql = %q", got)
	}
}

func TestContinue_CursorIsBoundAfterTheRequestsFilters(t *testing.T) {
	byName := query.Filter{Field: "name", Op: query.OpEq, Value: "M"}
	c := issue(t, nil, byName)
	db, rec := session(t, sqltest.WithTotal(members("c"), 9))
	_, err := memberView(t).Continue(context.Background(), db, query.Directives{
		Filters: []query.Filter{byName},
	}, c, 2)
	if err != nil {
		t.Fatal(err)
	}
	calls := rec.Calls()
	keyset := "(q.org > CAST($2 AS uuid) OR (q.org = CAST($2 AS uuid) AND q.id > CAST($3 AS uuid)))"
	if want := counted(memberBase, " WHERE q.name = CAST($1 AS text)", keyset, " ORDER BY q.org, q.id", " OFFSET $4 ROWS FETCH NEXT $5 ROWS ONLY"); calls[0].SQL != want {
		t.Errorf("page sql = %q", calls[0].SQL)
	}
	if a := calls[0].Args; len(a) != 5 || a[0] != "M" || a[1] != "o" || a[2] != "b" || a[3] != 0 || a[4] != 3 {
		t.Errorf("page args = %v, want the filter, the cursor, then the paging bounds", a)
	}
}

func TestContinue_RefusesAnotherOrderingOrAnotherBase(t *testing.T) {
	ascending := issue(t, nil)
	descending := []query.Sort{{Field: "org", Descending: true}, {Field: "id", Descending: true}}
	cases := map[string]struct {
		sorts []query.Sort
		after query.Cursor
	}{
		"another direction": {descending, ascending},
		"another prefix":    {[]query.Sort{{Field: "id"}}, ascending},
	}
	for name, c := range cases {
		db, _ := session(t)
		_, err := memberView(t).Continue(context.Background(), db, query.Directives{Sort: c.sorts}, c.after, 2)
		var cursor *query.CursorError
		if !errors.As(err, &cursor) || cursor.Reason != query.CursorMismatch {
			t.Errorf("%s: err = %v, want a mismatch", name, err)
		}
		if !errors.Is(err, query.ErrDirectives) {
			t.Errorf("%s: err does not unwrap to ErrDirectives", name)
		}
	}

	other := catalog().MustCompile(fstest.MapFS{
		"sql/archive.sql": {Data: []byte("--| tier: standard\n--| key: org, id\n--| field: org uuid not null\n--| field: id uuid not null\nSELECT org, id FROM archive")},
	}, "sql", sqltest.Dialect{}).Statement("archive").Project(query.Scalar[string])
	db, _ := session(t)
	_, err := other.Continue(context.Background(), db, query.Directives{}, ascending, 2)
	var cursor *query.CursorError
	if !errors.As(err, &cursor) || cursor.Reason != query.CursorMismatch {
		t.Errorf("another base = %v, want a mismatch", err)
	}
}

func TestContinue_RefusesOtherFilters(t *testing.T) {
	c := issue(t, nil, query.Filter{Field: "name", Op: query.OpEq, Value: "M"})
	cases := map[string][]query.Filter{
		"no filters":      nil,
		"another value":   {{Field: "name", Op: query.OpEq, Value: "N"}},
		"another op":      {{Field: "name", Op: query.OpNe, Value: "M"}},
		"another filter":  {{Field: "name", Op: query.OpEq, Value: "M"}, {Field: "org", Op: query.OpEq, Value: "o"}},
		"unrepresentable": {{Field: "name", Op: query.OpEq, Value: math.NaN()}},
	}
	for name, filters := range cases {
		db, rec := session(t)
		_, err := memberView(t).Continue(context.Background(), db, query.Directives{Filters: filters}, c, 2)
		var cursor *query.CursorError
		if !errors.As(err, &cursor) || cursor.Reason != query.CursorMismatch {
			t.Errorf("%s: err = %v, want a mismatch", name, err)
		}
		if len(rec.Calls()) != 0 {
			t.Errorf("%s: the refused cursor reached the driver: %v", name, rec.Ops())
		}
	}

	db, _ := session(t, sqltest.WithTotal(members("c"), 9))
	same := []query.Filter{{Field: "name", Op: query.OpEq, Value: "M"}}
	if _, err := memberView(t).Continue(context.Background(), db, query.Directives{Filters: same}, c, 2); err != nil {
		t.Errorf("the same filters = %v, want the page", err)
	}

	unfiltered := issue(t, nil)
	db, _ = session(t, sqltest.WithTotal(members("c"), 9))
	if _, err := memberView(t).Continue(context.Background(), db, query.Directives{Filters: []query.Filter{}}, unfiltered, 2); err != nil {
		t.Errorf("an empty filter slice after none = %v, want the page", err)
	}
}

func TestList_FiltersWithNoSignatureIssueNoCursor(t *testing.T) {
	db, _ := session(t, sqltest.WithTotal(members("a", "b", "c"), 9))
	got, err := memberView(t).List(context.Background(), db, query.Directives{
		Filters: []query.Filter{{Field: "name", Op: query.OpEq, Value: math.NaN()}},
	}, query.Page{Number: 1, Size: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 || !got.More || got.Next != "" {
		t.Errorf("List = %+v, want two items, a further page, and no cursor", got)
	}
}

func TestContinue_RefusesAnOrderingItCannotContinue(t *testing.T) {
	c := issue(t, nil)
	nullable := []query.Sort{{Field: "name"}, {Field: "org"}, {Field: "id"}}
	mixed := []query.Sort{{Field: "org"}, {Field: "id", Descending: true}}
	for name, sorts := range map[string][]query.Sort{"nullable field": nullable, "mixed directions": mixed} {
		db, rec := session(t)
		_, err := memberView(t).Continue(context.Background(), db, query.Directives{Sort: sorts}, c, 2)
		var cursor *query.CursorError
		if !errors.As(err, &cursor) || cursor.Reason != query.CursorUnsupported {
			t.Errorf("%s: err = %v, want unsupported", name, err)
		}
		if len(rec.Calls()) != 0 {
			t.Errorf("%s: the refused cursor reached the driver: %v", name, rec.Ops())
		}
	}
}

func TestContinue_RefusesTextItDidNotIssue(t *testing.T) {
	issued := issue(t, nil)

	retyped := catalog().MustCompile(fstest.MapFS{
		"sql/member.sql": {Data: []byte("--| tier: standard\n--| key: org, id\n--| field: org uuid not null\n--| field: id text not null\n--| field: name text\n" + memberBase)},
	}, "sql", sqltest.Dialect{}).Statement("member").Project(scanMember)

	type refusal struct {
		p       query.Projection[member]
		after   query.Cursor
		reasons []query.CursorReason
	}
	malformed := []query.CursorReason{query.CursorMalformed}
	cases := map[string]refusal{
		"not URL-safe text": {memberView(t), "!! not a cursor !!", malformed},
		"too short":         {memberView(t), "AQI", malformed},
		"retyped field":     {retyped, issued, malformed},
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	for i := range len(issued) - 1 {
		swap := alphabet[(strings.IndexByte(alphabet, issued[i])+1)%len(alphabet)]
		changed := issued[:i] + query.Cursor(swap) + issued[i+1:]
		cases["changed at "+strconv.Itoa(i)] = refusal{memberView(t), changed, []query.CursorReason{query.CursorMalformed, query.CursorMismatch}}
	}
	for name, c := range cases {
		db, rec := session(t)
		_, err := c.p.Continue(context.Background(), db, query.Directives{}, c.after, 2)
		var cursor *query.CursorError
		if !errors.As(err, &cursor) || !slices.Contains(c.reasons, cursor.Reason) || !errors.Is(err, query.ErrDirectives) {
			t.Errorf("%s: err = %v, want a refusal as %v", name, err, c.reasons)
		}
		if len(rec.Calls()) != 0 {
			t.Errorf("%s: the refused cursor reached the driver: %v", name, rec.Ops())
		}
	}
}

func TestList_KeyedColumnsAreMatchedInThePagesOwnCase(t *testing.T) {
	folded := sqltest.Response{Columns: []string{"ORG", "ID", "NAME"}, Rows: [][]driver.Value{
		{"o", "a", "M"}, {"o", "b", "M"}, {"o", "c", "M"},
	}}
	db, _ := session(t, sqltest.WithTotal(folded, 9))
	got, err := memberView(t).List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 2})
	if err != nil || got.Next == "" {
		t.Fatalf("List = %+v, %v, want a cursor over the folded columns", got, err)
	}
}

func TestList_IssuesACursorWhenTheScanReadsIntoRawBytes(t *testing.T) {
	view := catalog().MustCompile(projectionFiles, "sql", sqltest.Dialect{}).Statement("member").Project(func(rows query.Row) (member, error) {
		var org, id, name sql.RawBytes
		err := rows.Scan(&org, &id, &name)
		return member{Org: string(org), ID: string(id), Name: string(name)}, err
	})
	db, _ := session(t, sqltest.WithTotal(members("a", "b", "c"), 9))
	got, err := view.List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 2})
	if err != nil {
		t.Fatalf("List = %+v, %v", got, err)
	}
	if len(got.Items) != 2 || got.Items[1].ID != "b" || got.Next == "" {
		t.Errorf("page = %+v, want two items and a cursor", got)
	}
}

func TestList_AKeyedFieldThePageDoesNotOutputIsTheContractsDefect(t *testing.T) {
	db, _ := session(t, sqltest.WithTotal(sqltest.Response{Columns: []string{"id", "name"}, Rows: [][]driver.Value{{"a", "M"}}}, 9))
	_, err := memberView(t).List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 2})
	if err == nil || !strings.Contains(err.Error(), `keyed field "org" is not an output column`) {
		t.Errorf("err = %v, want the missing column named", err)
	}
}

func TestList_NullInAKeyedColumnIsTheBasesDefect(t *testing.T) {
	db, _ := session(t, sqltest.WithTotal(members("a", nil, "c"), 9))
	_, err := memberView(t).List(context.Background(), db, query.Directives{}, query.Page{Number: 1, Size: 2})
	if err == nil {
		t.Fatal("List did not fail")
	}
	if errors.Is(err, query.ErrDirectives) {
		t.Errorf("err = %v, want the base's defect and not a request error", err)
	}
	if !strings.Contains(err.Error(), `keyed field "id"`) || !strings.Contains(err.Error(), "is null") {
		t.Errorf("err = %v, want the field named", err)
	}
}
