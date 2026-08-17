package batchatom
import ("os"; "path/filepath")
type Batch struct { dir string; staged []string }
func Open(dir string) *Batch { return &Batch{dir: dir} }
func (b *Batch) Put(name, data string) { b.staged = append(b.staged, name+"="+data) }
func (b *Batch) Commit() error {
	f, err := os.OpenFile(filepath.Join(b.dir, "data.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil { return err }
	for i, line := range b.staged {
		if _, err := f.WriteString(line + "\n"); err != nil { _ = f.Close(); return err }
		if i == 0 && len(b.staged) > 1 { _ = f.Close(); return os.ErrInvalid }
	}
	return f.Close()
}
func ReadData(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(b.dir, "data.log"))
	return string(b), err
}
func LineCount(dir string) int {
	s, err := ReadData(dir)
	if err != nil { return 0 }
	return strings.Count(s, "\n")
}
