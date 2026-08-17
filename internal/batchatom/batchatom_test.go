package batchatom_test
import ("testing"; "github.com/LYH2263/go-batch-atom/internal/batchatom")
func TestCommitAtomic(t *testing.T) {
	dir := t.TempDir()
	b := batchatom.Open(dir)
	b.Put("a", "1")
	b.Put("b", "2")
	if err := b.Commit(); err != nil { t.Fatal(err) }
	if batchatom.LineCount(dir) != 2 { t.Fatalf("partial commit") }
}
