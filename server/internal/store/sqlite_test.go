package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func openTest(t *testing.T) (*SQL, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kubin.db")
	s, err := OpenSQLite(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, path
}

func testSnapshot(id string) Snapshot {
	now := time.Now()
	return Snapshot{
		ID: id, UploadedAt: now, CapturedAt: now, FormatVersion: 1,
		Manifest: []byte(`{"format_version":1}`), BlobKey: "snapshots/" + id, SizeBytes: 10,
	}
}

func count(t *testing.T, s *SQL, query string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrationsRunOnceOnReopen(t *testing.T) {
	s, path := openTest(t)
	_ = s.Close()
	s2, err := OpenSQLite(context.Background(), path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = s2.Close() }()
	files, err := migrations.ReadDir("migrations/sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if n := count(t, s2, `SELECT COUNT(*) FROM schema_migrations`); n != len(files) {
		t.Fatalf("schema_migrations has %d rows, want %d", n, len(files))
	}
}

func TestSnapshotCommitAndRollback(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)

	tx, err := s.BeginSnapshot(ctx, testSnapshot("kept"))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Resource{
		{Group: "core", Version: "v1", Kind: "Namespace", Name: "default", Object: []byte(`{}`)},
		{Group: "core", Version: "v1", Kind: "Pod", Namespace: "default", Name: "web", Object: []byte(`{}`)},
	} {
		if err := tx.AddResource(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback after Commit: %v", err)
	}

	tx, err = s.BeginSnapshot(ctx, testSnapshot("dropped"))
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.AddResource(ctx, Resource{Group: "core", Version: "v1", Kind: "Pod", Namespace: "a", Name: "b", Object: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	if n := count(t, s, `SELECT COUNT(*) FROM snapshots`); n != 1 {
		t.Errorf("snapshots: %d rows, want 1", n)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM resources WHERE snapshot_id = $1`, "kept"); n != 2 {
		t.Errorf("resources for kept: %d, want 2", n)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM resources WHERE snapshot_id = $1`, "dropped"); n != 0 {
		t.Errorf("resources for dropped: %d, want 0", n)
	}
}

func TestDuplicateResourceFails(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)
	tx, err := s.BeginSnapshot(ctx, testSnapshot("dup"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	r := Resource{Group: "core", Version: "v1", Kind: "Pod", Namespace: "a", Name: "b", Object: []byte(`{}`)}
	if err := tx.AddResource(ctx, r); err != nil {
		t.Fatal(err)
	}
	if err := tx.AddResource(ctx, r); err == nil {
		t.Fatal("second insert of the same resource returned nil")
	}
}

func TestReads(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)
	snap := testSnapshot("snap")
	tx, err := s.BeginSnapshot(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Resource{
		{Group: "core", Version: "v1", Kind: "Namespace", Name: "default", Object: []byte(`{"n":1}`)},
		{Group: "core", Version: "v1", Kind: "Event", Namespace: "default", Name: "e1", Object: []byte(`{"core":true}`)},
		{Group: "events.k8s.io", Version: "v1", Kind: "Event", Namespace: "default", Name: "e1", Object: []byte(`{"core":false}`)},
		{Group: "core", Version: "v1", Kind: "Pod", Namespace: "default", Name: "b", Object: []byte(`{}`)},
		{Group: "core", Version: "v1", Kind: "Pod", Namespace: "default", Name: "a", Object: []byte(`{}`)},
		{Group: "core", Version: "v1", Kind: "Pod", Namespace: "other", Name: "c", Object: []byte(`{}`)},
	} {
		if err := tx.AddResource(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetSnapshot(ctx, "snap")
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Manifest) != string(snap.Manifest) || !got.UploadedAt.Equal(snap.UploadedAt) || got.BlobKey != snap.BlobKey {
		t.Errorf("GetSnapshot = %+v, want %+v", got, snap)
	}
	if _, err := s.GetSnapshot(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSnapshot(missing) = %v, want ErrNotFound", err)
	}

	for _, tt := range []struct {
		ns   string
		want []KindCount
	}{
		{"", []KindCount{
			{"core", "v1", "Event", 1}, {"core", "v1", "Namespace", 1}, {"core", "v1", "Pod", 3},
			{"events.k8s.io", "v1", "Event", 1},
		}},
		{"default", []KindCount{
			{"core", "v1", "Event", 1}, {"core", "v1", "Namespace", 1}, {"core", "v1", "Pod", 2},
			{"events.k8s.io", "v1", "Event", 1},
		}},
		{"other", []KindCount{
			{"core", "v1", "Event", 0}, {"core", "v1", "Namespace", 1}, {"core", "v1", "Pod", 1},
			{"events.k8s.io", "v1", "Event", 0},
		}},
		{"empty", []KindCount{
			{"core", "v1", "Event", 0}, {"core", "v1", "Namespace", 1}, {"core", "v1", "Pod", 0},
			{"events.k8s.io", "v1", "Event", 0},
		}},
	} {
		counts, err := s.CountResources(ctx, "snap", tt.ns)
		if err != nil {
			t.Fatalf("CountResources(%q): %v", tt.ns, err)
		}
		if fmt.Sprint(counts) != fmt.Sprint(tt.want) {
			t.Errorf("CountResources(%q) = %v, want %v", tt.ns, counts, tt.want)
		}
	}

	names := func(f Filter) string {
		rs, err := s.ListResources(ctx, "snap", f)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, r := range rs {
			out = append(out, r.Kind+":"+r.Namespace+"/"+r.Name)
		}
		return strings.Join(out, " ")
	}
	for _, tt := range []struct {
		f    Filter
		want string
	}{
		{Filter{Kind: "Pod"}, "Pod:default/a Pod:default/b Pod:other/c"},
		{Filter{Kind: "Pod", Namespace: "other"}, "Pod:other/c"},
		{Filter{ClusterScoped: true}, "Namespace:/default"},
		{Filter{Group: "events.k8s.io"}, "Event:default/e1"},
		{Filter{Kind: "Nope"}, ""},
	} {
		if got := names(tt.f); got != tt.want {
			t.Errorf("ListResources(%+v) = %q, want %q", tt.f, got, tt.want)
		}
	}

	r, err := s.GetResource(ctx, "snap", Key{Kind: "Event", Namespace: "default", Name: "e1"})
	if err != nil || string(r.Object) != `{"core":true}` {
		t.Errorf("GetResource without group = %s, %v; want the core Event", r.Object, err)
	}
	r, err = s.GetResource(ctx, "snap", Key{Group: "events.k8s.io", Kind: "Event", Namespace: "default", Name: "e1"})
	if err != nil || string(r.Object) != `{"core":false}` {
		t.Errorf("GetResource with group = %s, %v; want the events.k8s.io Event", r.Object, err)
	}
	if _, err := s.GetResource(ctx, "snap", Key{Kind: "Pod", Namespace: "default", Name: "zz"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetResource(missing) = %v, want ErrNotFound", err)
	}
}

func TestLogs(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)

	snap := testSnapshot("withlogs")
	snap.LogsBlobKey = "snapshots/withlogs.logs.txt"
	tx, err := s.BeginSnapshot(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	current := Log{LogKey: LogKey{Namespace: "prod", Pod: "web", Container: "app"}, Offset: 0, Size: 10}
	previous := Log{LogKey: LogKey{Namespace: "prod", Pod: "web", Container: "app", Previous: true}, Offset: 10, Size: 5}
	for _, l := range []Log{current, previous} {
		if err := tx.AddLog(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.AddLog(ctx, current); err == nil {
		t.Error("adding the same log twice succeeded")
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetSnapshot(ctx, "withlogs")
	if err != nil {
		t.Fatal(err)
	}
	if got.LogsBlobKey != snap.LogsBlobKey {
		t.Errorf("LogsBlobKey %q, want %q", got.LogsBlobKey, snap.LogsBlobKey)
	}
	for _, want := range []Log{current, previous} {
		l, err := s.GetLog(ctx, "withlogs", want.LogKey)
		if err != nil {
			t.Fatal(err)
		}
		if l != want {
			t.Errorf("GetLog: got %+v, want %+v", l, want)
		}
	}
	for _, k := range []LogKey{
		{Namespace: "prod", Pod: "web", Container: "other"},
		{Namespace: "prod", Pod: "api", Container: "app"},
	} {
		if _, err := s.GetLog(ctx, "withlogs", k); !errors.Is(err, ErrNotFound) {
			t.Errorf("GetLog %+v: got %v, want ErrNotFound", k, err)
		}
	}
	if _, err := s.GetLog(ctx, "missing", current.LogKey); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetLog on a missing snapshot: got %v, want ErrNotFound", err)
	}

	tx, err = s.BeginSnapshot(ctx, testSnapshot("dropped"))
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.AddLog(ctx, current); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM logs WHERE snapshot_id = $1`, "dropped"); n != 0 {
		t.Errorf("rolled back snapshot left %d log rows", n)
	}
}

func bigSnapshotTx(ctx context.Context, s *SQL, id string, n int) error {
	tx, err := s.BeginSnapshot(ctx, testSnapshot(id))
	if err != nil {
		return err
	}
	for i := 0; i < n; i++ {
		r := Resource{Group: "", Version: "v1", Kind: "ConfigMap", Namespace: "default",
			Name: fmt.Sprintf("cm-%d", i), Object: []byte(`{"data":"` + strings.Repeat("x", 2000) + `"}`)}
		if err := tx.AddResource(ctx, r); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func TestConcurrentUploadsAllSucceed(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)
	const uploads = 8
	errs := make(chan error, uploads)
	for i := 0; i < uploads; i++ {
		go func(i int) { errs <- bigSnapshotTx(ctx, s, fmt.Sprintf("snap-%d", i), 600) }(i)
	}
	for i := 0; i < uploads; i++ {
		if err := <-errs; err != nil {
			t.Errorf("upload: %v", err)
		}
	}
	if n := count(t, s, `SELECT COUNT(*) FROM snapshots`); n != uploads {
		t.Fatalf("%d snapshots, want %d", n, uploads)
	}
}

func TestReadsWorkDuringOpenUpload(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)
	if err := bigSnapshotTx(ctx, s, "old", 5); err != nil {
		t.Fatal(err)
	}
	tx, err := s.BeginSnapshot(ctx, testSnapshot("open"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM resources WHERE snapshot_id = 'old'`); n != 5 {
		t.Fatalf("read %d resources, want 5", n)
	}
}

func TestExpiryAndDeleteTokenRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)

	exp := time.Date(2026, 12, 1, 15, 30, 0, 123456000, time.FixedZone("UTC+2", 2*3600))
	withExp := testSnapshot("with-exp")
	withExp.ExpiresAt = &exp
	withExp.DeleteTokenHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	tx, err := s.BeginSnapshot(ctx, withExp)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	noExp := testSnapshot("no-exp")
	tx, err = s.BeginSnapshot(ctx, noExp)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetSnapshot(ctx, "with-exp")
	if err != nil {
		t.Fatal(err)
	}
	if got.ExpiresAt == nil || !got.ExpiresAt.Equal(exp) || got.ExpiresAt.Location() != time.UTC {
		t.Errorf("ExpiresAt = %v, want %v UTC", got.ExpiresAt, exp.UTC())
	}
	if got.DeleteTokenHash != withExp.DeleteTokenHash {
		t.Errorf("DeleteTokenHash = %q, want %q", got.DeleteTokenHash, withExp.DeleteTokenHash)
	}

	gotNoExp, err := s.GetSnapshot(ctx, "no-exp")
	if err != nil {
		t.Fatal(err)
	}
	if gotNoExp.ExpiresAt != nil {
		t.Errorf("no-exp ExpiresAt = %v, want nil", gotNoExp.ExpiresAt)
	}
	if gotNoExp.DeleteTokenHash != "" {
		t.Errorf("no-exp DeleteTokenHash = %q, want empty", gotNoExp.DeleteTokenHash)
	}
}

func TestListExpired(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)

	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	insert := func(id string, exp *time.Time, logsKey string) {
		snap := testSnapshot(id)
		snap.ExpiresAt = exp
		snap.LogsBlobKey = logsKey
		tx, err := s.BeginSnapshot(ctx, snap)
		if err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}

	tOld := base.Add(-2 * time.Hour)
	tExact := base
	tSubsec := base.Add(500 * time.Millisecond)
	tFuture := base.Add(time.Hour)
	// Non-UTC timezone representing 1 hour before base.
	tTZ := base.Add(-time.Hour).In(time.FixedZone("UTC+5", 5*3600))

	insert("no-expiry", nil, "")
	insert("future", &tFuture, "snapshots/future.logs.txt")
	insert("subsec", &tSubsec, "snapshots/subsec.logs.txt")
	insert("exact", &tExact, "snapshots/exact.logs.txt")
	insert("tz", &tTZ, "snapshots/tz.logs.txt")
	insert("old", &tOld, "")

	// Exact boundary includes old, tz, exact in ascending expires_at order, and skips NULL/subsec/future.
	// Use a time with a non-UTC zone to confirm before is normalized.
	got, err := s.ListExpired(ctx, base.In(time.FixedZone("UTC-4", -4*3600)), 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []ExpiredSnapshot{
		{ID: "old", BlobKey: "snapshots/old", LogsBlobKey: ""},
		{ID: "tz", BlobKey: "snapshots/tz", LogsBlobKey: "snapshots/tz.logs.txt"},
		{ID: "exact", BlobKey: "snapshots/exact", LogsBlobKey: "snapshots/exact.logs.txt"},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("ListExpired = %+v, want %+v", got, want)
	}

	// Limit caps the batch size while keeping oldest-first order.
	limited, err := s.ListExpired(ctx, base, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(limited) != 2 || limited[0].ID != "old" || limited[1].ID != "tz" {
		t.Fatalf("ListExpired(limit=2) = %+v, want old then tz", limited)
	}

	// Subsecond comparison and monotonic clock stripping.
	monoNow := time.Now()
	monoExp := monoNow
	insert("mono", &monoExp, "")
	monoGot, err := s.ListExpired(ctx, monoNow.Round(0), 20)
	if err != nil {
		t.Fatal(err)
	}
	foundMono := false
	for _, e := range monoGot {
		if e.ID == "mono" {
			foundMono = true
		}
	}
	if !foundMono {
		t.Errorf("ListExpired missed snapshot whose ExpiresAt had a monotonic clock reading: %+v", monoGot)
	}
}

func TestDeleteSnapshotCascadesAndIsIdempotent(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)

	snap := testSnapshot("gone")
	snap.LogsBlobKey = "snapshots/gone.logs.txt"
	tx, err := s.BeginSnapshot(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.AddResource(ctx, Resource{Group: "core", Version: "v1", Kind: "Pod", Namespace: "default", Name: "web", Object: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if err := tx.AddLog(ctx, Log{LogKey: LogKey{Namespace: "default", Pod: "web", Container: "app"}, Offset: 0, Size: 5}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteSnapshot(ctx, "gone"); err != nil {
		t.Fatalf("DeleteSnapshot: %v", err)
	}
	if _, err := s.GetSnapshot(ctx, "gone"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSnapshot after delete = %v, want ErrNotFound", err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM resources WHERE snapshot_id = $1`, "gone"); n != 0 {
		t.Errorf("resources after delete = %d, want 0", n)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM logs WHERE snapshot_id = $1`, "gone"); n != 0 {
		t.Errorf("logs after delete = %d, want 0", n)
	}
	// Second delete is a no-op.
	if err := s.DeleteSnapshot(ctx, "gone"); err != nil {
		t.Errorf("second DeleteSnapshot = %v, want nil", err)
	}
}

func TestTotalStorageBytes(t *testing.T) {
	ctx := context.Background()
	s, _ := openTest(t)

	got, err := s.TotalStorageBytes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got != 0 {
		t.Fatalf("empty TotalStorageBytes = %d, want 0", got)
	}

	snapA := testSnapshot("a")
	snapA.SizeBytes = 100
	tx, err := s.BeginSnapshot(ctx, snapA)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.SetLogsSize(ctx, 250); err != nil {
		t.Fatal(err)
	}
	inTx, err := tx.TotalStorageBytes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if inTx != 350 {
		t.Fatalf("in-tx TotalStorageBytes = %d, want 350", inTx)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	stored, err := s.GetSnapshot(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if stored.LogsSizeBytes != 250 {
		t.Errorf("LogsSizeBytes = %d, want 250", stored.LogsSizeBytes)
	}

	// Rolled-back snapshot must not change total storage.
	snapB := testSnapshot("b")
	snapB.SizeBytes = 50
	tx, err = s.BeginSnapshot(ctx, snapB)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.SetLogsSize(ctx, 75); err != nil {
		t.Fatal(err)
	}
	inTx, err = tx.TotalStorageBytes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if inTx != 475 {
		t.Fatalf("in-tx TotalStorageBytes with uncommitted b = %d, want 475", inTx)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	got, err = s.TotalStorageBytes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got != 350 {
		t.Fatalf("TotalStorageBytes after rollback = %d, want 350", got)
	}

	// Commit another snapshot and verify deletions decrease the total accurately.
	snapC := testSnapshot("c")
	snapC.SizeBytes = 40
	snapC.LogsSizeBytes = 60
	tx, err = s.BeginSnapshot(ctx, snapC)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if got, err = s.TotalStorageBytes(ctx); err != nil || got != 450 {
		t.Fatalf("TotalStorageBytes with a+c = (%d, %v), want (450, nil)", got, err)
	}

	if err := s.DeleteSnapshot(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if got, err = s.TotalStorageBytes(ctx); err != nil || got != 100 {
		t.Fatalf("TotalStorageBytes after deleting a = (%d, %v), want (100, nil)", got, err)
	}

	if err := s.DeleteSnapshot(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	if got, err = s.TotalStorageBytes(ctx); err != nil || got != 0 {
		t.Fatalf("TotalStorageBytes after deleting all = (%d, %v), want (0, nil)", got, err)
	}
}
