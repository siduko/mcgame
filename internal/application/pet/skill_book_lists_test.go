package pet

import (
	"slices"
	"testing"
)

func TestListedSkillNames(t *testing.T) {
	got := listedSkillNames("Có xác suất học được kỹ năng sơ cấp Hệ Máy: \r\nLai Hồi Công Kích,  \r\nCường Lực Quang Xạ, Hỏa Diệm \r\nXung Kích và Phong Nhận")
	want := []string{"Lai Hồi Công Kích", "Cường Lực Quang Xạ", "Hỏa Diệm Xung Kích", "Phong Nhận"}
	if !slices.Equal(got, want) {
		t.Fatalf("names = %q, want %q", got, want)
	}
	if got := listedSkillNames("Có xác suất học được kỹ năng sơ cấp Hệ BOSS"); got != nil {
		t.Fatalf("names = %q, want none", got)
	}
}
