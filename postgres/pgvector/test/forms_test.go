package pgvector_test

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/standards-lab/sqlate/sqlint"
)

const module = "github.com/standards-lab/sqlate/postgres/pgvector"

const config = `engine = "engine"
extensions = ["` + module + `"]

[statements]
dirs = ["samples"]
verb_named = false
delimiter = false
guard = false
`

var positives = map[string][]string{
	"l2_distance":            {"SELECT id FROM items ORDER BY embedding <-> {{probe}}"},
	"negative_inner_product": {"SELECT id FROM items ORDER BY embedding <#> {{probe}}"},
	"cosine_distance":        {"SELECT id FROM items ORDER BY embedding<=>{{probe}} LIMIT 5"},
	"l1_distance":            {"SELECT id FROM items ORDER BY embedding <+> {{probe}}"},
	"hamming_distance":       {"SELECT id FROM items ORDER BY bits <~> {{probe}}"},
	"jaccard_distance":       {"SELECT id FROM items ORDER BY bits <%> {{probe}}"},

	"vector": {
		"SELECT CAST({{probe}} AS vector)",
		"SELECT CAST({{probe}} AS VECTOR(3))",
		"SELECT CAST({{probe}} AS vector[])",
		"CREATE TABLE items (id bigint, embedding vector(1536))",
		"SELECT id FROM items WHERE embedding = CAST({{probe}} AS vector (3))",
	},
	"halfvec":   {"CREATE TABLE items (embedding halfvec(3))", "SELECT CAST({{probe}} AS HALFVEC)"},
	"sparsevec": {"CREATE TABLE items (embedding sparsevec(5))"},

	"hnsw":    {"CREATE INDEX ON items USING hnsw (embedding vector_l2_ops)", "CREATE INDEX ON items using HNSW(embedding)"},
	"ivfflat": {"CREATE INDEX ON items USING ivfflat (embedding vector_ip_ops) WITH (lists = 100)"},

	"l2_distance()":        {"SELECT l2_distance(a, b) FROM items"},
	"inner_product()":      {"SELECT inner_product (a, b) FROM items"},
	"cosine_distance()":    {"SELECT COSINE_DISTANCE(a, b) FROM items"},
	"l1_distance()":        {"SELECT l1_distance(a, b) FROM items"},
	"hamming_distance()":   {"SELECT hamming_distance(a, b) FROM items"},
	"jaccard_distance()":   {"SELECT jaccard_distance(a, b) FROM items"},
	"vector_dims()":        {"SELECT vector_dims(embedding) FROM items"},
	"vector_norm()":        {"SELECT vector_norm(embedding) FROM items"},
	"l2_norm()":            {"SELECT l2_norm(embedding) FROM items"},
	"l2_normalize()":       {"SELECT l2_normalize(embedding) FROM items"},
	"binary_quantize()":    {"SELECT binary_quantize(embedding) FROM items"},
	"subvector()":          {"SELECT subvector(embedding, 1, 3) FROM items"},
	"array_to_vector()":    {"SELECT array_to_vector({{values}}, 3, true)"},
	"array_to_halfvec()":   {"SELECT array_to_halfvec({{values}}, 3, true)"},
	"array_to_sparsevec()": {"SELECT array_to_sparsevec({{values}}, 5, true)"},

	"hnsw.*":    {"SET hnsw.ef_search = 100", "SET LOCAL hnsw.iterative_scan = relaxed_order"},
	"ivfflat.*": {"SET ivfflat.probes = 10"},
}

var portables = []string{
	"SELECT vector FROM items",
	"SELECT id, vector AS v FROM items WHERE vector IS NOT NULL",
	"SELECT embedding AS vector FROM items",
	"SELECT embedding AS vector, id FROM items",
	"INSERT INTO items (id, vector) VALUES ({{id}}, {{vector}})",
	"INSERT INTO vector (id) VALUES ({{id}})",
	"UPDATE items SET vector = {{vector}} WHERE id = {{id}}",
	"SELECT vector.id FROM items AS vector",
	"SELECT id FROM items WHERE kind = 'vector(3) <=> AS vector USING hnsw' -- l2_distance(a, b)",
	`SELECT "vector(3)", "halfvec" FROM items /* SET hnsw.ef_search = 1 */`,
	"SELECT id FROM items WHERE a <> b AND c <= d AND e >= f AND g < -h ORDER BY id",
	"SELECT count(*) FROM items WHERE a % 2 = 0 AND b ~ 'x' AND c + d > 0",
	"CREATE INDEX items_embedding ON items USING btree (embedding)",
	"SELECT id, subvectors, vectorize, distance FROM items",
}

func resolve(path string) (fs.FS, error) {
	if path != module {
		return nil, fmt.Errorf("%s is not %s", path, module)
	}
	return os.DirFS(".."), nil
}

func formName(message string) (string, bool) {
	quoted, err := strconv.QuotedPrefix(message)
	if err != nil {
		return "", false
	}
	rest, ok := strings.CutPrefix(message[len(quoted):], " (")
	if !ok {
		return "", false
	}
	name, _, ok := strings.Cut(rest, ", from "+module+") in a standard-tier file")
	return name, ok
}

func lint(t *testing.T, statements []string) [][]string {
	t.Helper()
	fsys := fstest.MapFS{
		sqlint.File:             {Data: []byte(config)},
		"engine/" + sqlint.File: {Data: []byte("[export]\nnative_forms = {}\n")},
	}
	index := make(map[string]int, len(statements))
	for i, sql := range statements {
		p := fmt.Sprintf("samples/sample_%03d.sql", i)
		fsys[p] = &fstest.MapFile{Data: []byte("--| tier: standard\n" + sql)}
		index[p] = i
	}
	cfg, err := sqlint.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	names := make([][]string, len(statements))
	for _, f := range sqlint.Lint(fsys, cfg, resolve) {
		i, ok := index[f.Path]
		name, named := formName(f.Message)
		if !ok || !named {
			t.Errorf("finding %s, want only pgvector native forms in the samples", f)
			continue
		}
		if !slices.Contains(names[i], name) {
			names[i] = append(names[i], name)
		}
	}
	for _, n := range names {
		slices.Sort(n)
	}
	return names
}

func TestForms_AreTheInventory(t *testing.T) {
	cfg, err := sqlint.Load(os.DirFS(".."))
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(maps.Keys(cfg.Export.NativeForms))
	want := slices.Sorted(maps.Keys(positives))
	if !slices.Equal(got, want) {
		t.Fatalf("native_forms names %v, want %v", got, want)
	}
}

func TestForms_EachMatchesItsSampleAlone(t *testing.T) {
	var statements, want []string
	for _, name := range slices.Sorted(maps.Keys(positives)) {
		for _, sql := range positives[name] {
			statements = append(statements, sql)
			want = append(want, name)
		}
	}
	for i, got := range lint(t, statements) {
		if !slices.Equal(got, []string{want[i]}) {
			t.Errorf("%s matches %v, want [%s]", statements[i], got, want[i])
		}
	}
}

func TestForms_MatchNoPortableStatement(t *testing.T) {
	for i, got := range lint(t, portables) {
		if len(got) > 0 {
			t.Errorf("%s matches %v, want none", portables[i], got)
		}
	}
}
