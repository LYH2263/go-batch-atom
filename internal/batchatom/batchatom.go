package batchatom
import ("os"; "path/filepath"; "strings")
type Batch struct { dir string; staged []string; tmp string }
func Open(dir string) *Batch { return &Batch{dir: dir} }
func (b *Batch) Put(name, data string) { b.staged = append(b.staged, name+"="+data) }
func (b *Batch) Commit() error {
	tmp, err := os.CreateTemp(b.dir, "batch-*")
	if err != nil { return err }
	for _, line := range b.staged {
		if _, err := tmp.WriteString(line + "\n"); err != nil { os.Remove(tmp.Name()); return err }
	}
	if err := tmp.Sync(); err != nil { os.Remove(tmp.Name()); return err }
	if err := tmp.Close(); err != nil { return err }
	return os.Rename(tmp.Name(), filepath.Join(b.dir, "data.log"))
}
func ReadData(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "data.log"))
	return string(b), err
}
func LineCount(dir string) int {
	s, err := ReadData(dir)
	if err != nil { return 0 }
	return strings.Count(s, "\n")
}
