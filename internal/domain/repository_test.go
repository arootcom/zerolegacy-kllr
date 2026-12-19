package domain

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestParseRepoPath(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{"путь с группой", "rnd/kllr", "rnd/kllr", nil},
		{"вложенная группа", "rnd/platform/kllr", "rnd/platform/kllr", nil},
		{"путь без группы", "kllr", "kllr", nil},
		{"пробелы по краям отбрасываются", "  rnd/kllr \t", "rnd/kllr", nil},
		{"крайние слэши отбрасываются", "/rnd/kllr/", "rnd/kllr", nil},
		{"буквы вне ASCII допустимы", "rnd/пример", "rnd/пример", nil},
		{"пустая строка", "", "", ErrEmptyRepoPath},
		{"только пробелы", "   ", "", ErrEmptyRepoPath},
		{"только слэши", " /// ", "", ErrEmptyRepoPath},
		{"пустая часть пути", "rnd//kllr", "", ErrInvalidRepoPath},
		{"пробел внутри", "rnd/my kllr", "", ErrInvalidRepoPath},
		{"текущий каталог", "rnd/.", "", ErrInvalidRepoPath},
		{"родительский каталог", "../kllr", "", ErrInvalidRepoPath},
		{"символы адреса", "rnd/kllr?ref=main", "", ErrInvalidRepoPath},
		{"обратный слэш", `rnd\kllr`, "", ErrInvalidRepoPath},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseRepoPath(tc.raw)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("ParseRepoPath(%q) error = %v, want %v", tc.raw, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("ParseRepoPath(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestRepoName(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"rnd/kllr", "kllr"},
		{"rnd/platform/kllr", "kllr"},
		{"kllr", "kllr"},
		{"/rnd/kllr/", "kllr"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := RepoName(tc.path); got != tc.want {
			t.Errorf("RepoName(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestGitLabProject_Name(t *testing.T) {
	project := GitLabProject{Path: "rnd/kllr", DefaultBranch: "main"}
	if got := project.Name(); got != "kllr" {
		t.Errorf("Name() = %q, want %q", got, "kllr")
	}
}

func TestRepoURL(t *testing.T) {
	cases := []struct {
		baseURL string
		path    string
		want    string
	}{
		{"https://gitlab.example.com", "rnd/kllr", "https://gitlab.example.com/rnd/kllr.git"},
		{"https://gitlab.example.com/", "rnd/kllr", "https://gitlab.example.com/rnd/kllr.git"},
		{"https://gitlab.example.com/gitlab", "kllr", "https://gitlab.example.com/gitlab/kllr.git"},
		{"https://gitlab.example.com", "rnd/пример", "https://gitlab.example.com/rnd/%D0%BF%D1%80%D0%B8%D0%BC%D0%B5%D1%80.git"},
	}
	for _, tc := range cases {
		if got := RepoURL(tc.baseURL, tc.path); got != tc.want {
			t.Errorf("RepoURL(%q, %q) = %q, want %q", tc.baseURL, tc.path, got, tc.want)
		}
	}
}

func TestRepoAPIPath(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"rnd/kllr", "/api/v4/projects/rnd%2Fkllr"},
		{"kllr", "/api/v4/projects/kllr"},
	}
	for _, tc := range cases {
		if got := RepoAPIPath(tc.path); got != tc.want {
			t.Errorf("RepoAPIPath(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

// Ошибка удаления — отдельная ошибка домена: по ней окно узнает, что клон не удалился,
// а не то, что он не клонировался. Ошибка узнается и в обертке — сценарии и хранилище
// заворачивают ее.
func TestRepositoryDeleteError(t *testing.T) {
	if errors.Is(ErrRepositoryDelete, ErrRepositoryClone) {
		t.Errorf("ErrRepositoryDelete is matched as ErrRepositoryClone, want separate errors")
	}
	if !errors.Is(fmt.Errorf("delete repository: %w", ErrRepositoryDelete), ErrRepositoryDelete) {
		t.Errorf("wrapped ErrRepositoryDelete is not matched by errors.Is")
	}
}

// RepoAPIPath обязан давать один элемент адреса: иначе запрос уйдет не к проекту.
func TestRepoAPIPath_SingleSegment(t *testing.T) {
	path := strings.TrimPrefix(RepoAPIPath("rnd/kllr"), "/api/v4/projects/")
	if strings.Contains(path, "/") {
		t.Errorf("RepoAPIPath(%q) keeps a slash: %q", "rnd/kllr", path)
	}
}
