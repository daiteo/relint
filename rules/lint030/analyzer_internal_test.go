package lint030

import "testing"

func TestIsAllowedProtectedRootImport(t *testing.T) {
	tests := []struct {
		name        string
		currentRoot string
		importPath  string
		want        bool
	}{
		{
			name:        "core can import daiteo types",
			currentRoot: "core",
			importPath:  "daiteo.io/daiteo/types",
			want:        true,
		},
		{
			name:        "core can import daiteo permission store",
			currentRoot: "core",
			importPath:  "daiteo.io/daiteo/permissionstore",
			want:        true,
		},
		{
			name:        "core cannot import other daiteo packages",
			currentRoot: "core",
			importPath:  "daiteo.io/daiteo/model",
			want:        false,
		},
		{
			name:        "other roots cannot use exception",
			currentRoot: "shared",
			importPath:  "daiteo.io/daiteo/types",
			want:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAllowedProtectedRootImport(tt.currentRoot, tt.importPath)
			if got != tt.want {
				t.Fatalf("isAllowedProtectedRootImport(%q, %q) = %v, want %v", tt.currentRoot, tt.importPath, got, tt.want)
			}
		})
	}
}
