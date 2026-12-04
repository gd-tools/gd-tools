package agent

import (
	"fmt"
	"os"
	"strings"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/spf13/afero"
)

const (
	fstabName = "fstab"
)

// FstabLine describes one line in /etc/fstab.
type FstabLine struct {
	Raw string

	Device  string
	Point   string
	VfsType string
	MntOps  string
	Freq    string
	PassNo  string
}

// IsComment reports whether the line is a comment or blank line.
func (line FstabLine) IsComment() bool {
	return line.Device == ""
}

// String assembles one fstab line.
func (line FstabLine) String() string {
	if line.IsComment() {
		return line.Raw
	}

	return fmt.Sprintf(
		"%s\t%s\t%s\t%s\t%s\t%s",
		line.Device,
		line.Point,
		line.VfsType,
		line.MntOps,
		line.Freq,
		line.PassNo,
	)
}

// validLine reports whether a non-comment line contains all required fields.
func (line FstabLine) validLine() bool {
	if line.IsComment() {
		return true
	}

	return strings.TrimSpace(line.Device) != "" &&
		strings.TrimSpace(line.Point) != "" &&
		strings.TrimSpace(line.VfsType) != "" &&
		strings.TrimSpace(line.MntOps) != "" &&
		strings.TrimSpace(line.Freq) != "" &&
		strings.TrimSpace(line.PassNo) != ""
}

// FstabFile describes a parsed /etc/fstab file.
type FstabFile struct {
	Lines []FstabLine
}

// String renders the full fstab file.
func (fstab *FstabFile) String() string {
	if fstab == nil {
		panic("missing fstab in String()")
	}

	lines := make([]string, 0, len(fstab.Lines))
	for _, line := range fstab.Lines {
		lines = append(lines, line.String())
	}
	return strings.Join(lines, "\n")
}

// UpdateMountpoint updates the file field of the entry matching oldPoint.
func (fstab *FstabFile) UpdateMountpoint(oldPoint, newPoint string) bool {
	if fstab == nil {
		panic("missing fstab in UpdateMountpoint()")
	}

	oldPoint = strings.TrimSpace(oldPoint)
	newPoint = strings.TrimSpace(newPoint)
	if oldPoint == "" || newPoint == "" {
		return false
	}

	for i := range fstab.Lines {
		line := &fstab.Lines[i]
		if line.IsComment() {
			continue
		}
		if line.Point == oldPoint {
			line.Point = newPoint
			return true
		}
	}
	return false
}

// EnsureLine appends the line if no matching entry exists.
// Exported because swap also uses it.
func (fstab *FstabFile) EnsureLine(newLine FstabLine) bool {
	if fstab == nil {
		panic("missing fstab in EnsureLine()")
	}

	if !newLine.validLine() || newLine.IsComment() {
		return false
	}

	for _, line := range fstab.Lines {
		if line.Device == newLine.Device {
			return false
		}
	}

	fstab.Lines = append(fstab.Lines, newLine)
	return true
}

// ReadFstab reads /etc/fstab from the host layout.
// Missing files are treated as an empty fstab.
func ReadFstab(lyt *layout.Layout) (*FstabFile, error) {
	if lyt == nil {
		lyt = layout.Prod()
	}

	var fstab FstabFile

	path := lyt.EtcPath(fstabName)
	data, err := afero.ReadFile(lyt.FS, path)
	if err != nil {
		if os.IsNotExist(err) {
			return &fstab, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	for _, raw := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(raw)

		if trimmed == "" {
			continue // we remove empty lines
		}

		if strings.HasPrefix(trimmed, "#") {
			fstab.Lines = append(fstab.Lines, FstabLine{
				Raw: raw,
			})
			continue
		}

		fields := strings.Fields(raw)
		if len(fields) != 6 {
			return nil, fmt.Errorf("invalid fstab line %q", raw)
		}

		fstab.Lines = append(fstab.Lines, FstabLine{
			Device:  fields[0],
			Point:   fields[1],
			VfsType: fields[2],
			MntOps:  fields[3],
			Freq:    fields[4],
			PassNo:  fields[5],
		})
	}

	return &fstab, nil
}

// WriteFstab writes /etc/fstab back to the host layout.
func WriteFstab(lyt *layout.Layout, fstab *FstabFile) error {
	if lyt == nil {
		lyt = layout.Prod()
	}
	if fstab == nil {
		panic("missing fstab in WriteFstab()")
	}

	for _, line := range fstab.Lines {
		if !line.validLine() {
			return fmt.Errorf("invalid fstab entry: %q", line.String())
		}
	}

	path := lyt.EtcPath(fstabName)
	data := fstab.String()
	if !strings.HasSuffix(data, "\n") {
		data += "\n"
	}

	if err := afero.WriteFile(lyt.FS, path, []byte(data), 0644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}
