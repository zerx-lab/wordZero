package document

import (
	"path/filepath"
	"reflect"
	"testing"
)

// TestParagraphBorderRoundTrip 验证段落边框在打开、保存并重新打开后保持不变。
func TestParagraphBorderRoundTrip(t *testing.T) {
	doc := New()
	single := &ParagraphBorderConfig{Style: BorderStyleSingle, Size: 12, Color: "123456", Space: 1}
	double := &ParagraphBorderConfig{Style: BorderStyleDouble, Size: 8, Color: "ABCDEF", Space: 2}
	doc.AddParagraph("分隔线").SetBorder(nil, nil, single, nil)
	doc.AddParagraph("边框").SetBorder(single, double, double, single)
	doc.AddParagraph("无边框")

	dir := t.TempDir()
	path := filepath.Join(dir, "input.docx")
	if err := doc.Save(path); err != nil {
		t.Fatal(err)
	}
	opened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(dir, "output.docx")
	if err := opened.Save(path); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got, want := reopened.Body.GetParagraphs(), doc.Body.GetParagraphs()
	if len(got) != len(want) {
		t.Fatalf("段落数量为 %d，期望 %d", len(got), len(want))
	}
	border := func(p *Paragraph) *ParagraphBorder {
		if p.Properties == nil {
			return nil
		}
		return p.Properties.ParagraphBorder
	}
	for i := range want {
		if !reflect.DeepEqual(border(got[i]), border(want[i])) {
			t.Errorf("第 %d 段的边框发生变化，得到 %+v，期望 %+v", i+1, border(got[i]), border(want[i]))
		}
	}
}
