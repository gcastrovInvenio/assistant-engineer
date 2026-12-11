package state

import "testing"

func TestFolderName(t *testing.T) { // SwR-084
	for in, want := range map[string]string{
		"Mi Tienda de Velas": "mi_tienda_de_velas",
		"Café & Pan 2.0":     "cafe_pan_2_0",
		"¡¡!!":               "project",
		"  Año Nuevo  ":      "ano_nuevo",
		"ÁÉÍÓÚ ÜÑ":           "aeiou_un",
		"a---b":              "a_b",
	} {
		if got := FolderName(in); got != want {
			t.Errorf("FolderName(%q) = %q, want %q", in, got, want)
		}
	}
	long := FolderName("palabra palabra palabra palabra palabra palabra palabra palabra")
	if len(long) > 50 || long[len(long)-1] == '_' {
		t.Errorf("the folder name is at most 50 characters and does not end with a separator: %q", long)
	}
}
