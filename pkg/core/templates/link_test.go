package template

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var githubAPIBase = "https://api.github.com"

func TestAddGoDomainFromLink_Golden(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/repos/owner/repo":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"default_branch": "main"}`))
		case r.URL.Path == "/repos/owner/repo/git/trees/main":
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{
				"tree": [
					{"path": "internal/book/module.go", "type": "blob"},
					{"path": "internal/book/model/model.go", "type": "blob"},
					{"path": "internal/book/handler/handler.go", "type": "blob"},
					{"path": "internal/book/repository/repository.go", "type": "blob"},
					{"path": "internal/book/usecase/usecase.go", "type": "blob"},
					{"path": "internal/book/migrate/migrations/1_create_table.up.sql", "type": "blob"},
					{"path": "internal/book/migrate/migrations/1_drop_table.down.sql", "type": "blob"},
					{"path": "internal/shared/domain/book.go", "type": "blob"}
				]
			}`))
		case strings.Contains(r.URL.Path, "/raw.githubusercontent.com/owner/repo/main/internal/"):
			fileName := filepath.Base(r.URL.Path)
			switch fileName {
			case "module.go":
				w.Write([]byte(`package book
type BookModule struct{}`))
			case "model.go":
				w.Write([]byte(`package model
type Book struct{ID string}`))
			case "handler.go":
				w.Write([]byte(`package handler
type BookHandler struct{}`))
			case "repository.go":
				w.Write([]byte(`package repository
type BookRepository struct{}`))
			case "usecase.go":
				w.Write([]byte(`package usecase
type BookUsecase struct{}`))
			case "1_create_table.up.sql":
				w.Write([]byte(`CREATE TABLE books (id SERIAL PRIMARY KEY, title TEXT);`))
			case "1_drop_table.down.sql":
				w.Write([]byte(`DROP TABLE books;`))
			case "book.go":
				w.Write([]byte(`package domain
const BookCollection = "books"`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockServer.Close()

	//  Override GitHub API base để dùng mock server
	originalBase := githubAPIBase
	githubAPIBase = mockServer.URL
	defer func() {
		githubAPIBase = originalBase
	}()

	tmpDir := t.TempDir()
	moduleName := "github.com/example/project"

	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "go.mod"),
		[]byte("module "+moduleName),
		0644,
	))

	// Tạo routers
	routersDir := filepath.Join(tmpDir, "cmd", "server", "routers")
	require.NoError(t, os.MkdirAll(routersDir, 0755))

	modulesContent := `package routers

type Modules struct {
	User *user.UserModule
}

func InitModules() *Modules {
	return &Modules{
		User: &user.UserModule{},
	}
}
`
	require.NoError(t, os.WriteFile(
		filepath.Join(routersDir, "modules.go"),
		[]byte(modulesContent),
		0644,
	))

	routersContent := `package routers

func initModule(modules *Modules) {
}
`
	require.NoError(t, os.WriteFile(
		filepath.Join(routersDir, "routers.go"),
		[]byte(routersContent),
		0644,
	))

	// Tạo utils
	utilsDir := filepath.Join(tmpDir, "internal", "shared", "utils")
	require.NoError(t, os.MkdirAll(utilsDir, 0755))

	keyContent := `package utils

var (
	ObjectUser int64 = 1
)
`
	require.NoError(t, os.WriteFile(
		filepath.Join(utilsDir, "key_object.go"),
		[]byte(keyContent),
		0644,
	))

	// Chạy AddGoDomainFromLink với mock server
	err := AddGoDomainFromLink(
		tmpDir,
		moduleName,
		"book",
		"https://github.com/DVV-15324/witches-book",
	)
	assert.NoError(t, err)

	// Golden test cho các file đã tạo/sửa
	filesToCheck := []string{
		"internal/book/module.go",
		"internal/book/model/model.go",
		"internal/book/handler/handler.go",
		"internal/book/repository/repository.go",
		"internal/book/usecase/usecase.go",
		"internal/book/migrate/migrations/1_create_table.up.sql",
		"internal/book/migrate/migrations/1_drop_table.down.sql",
		"internal/shared/domain/book.go",
		"cmd/server/routers/modules.go",
		"cmd/server/routers/routers.go",
		"internal/shared/utils/key_object.go",
	}

	for _, relPath := range filesToCheck {
		actualPath := filepath.Join(tmpDir, relPath)
		actual, err := os.ReadFile(actualPath)
		require.NoError(t, err, "file should exist: %s", relPath)
		assertGolden(t, "add_domain_link", string(actual), relPath)
	}
}

// ==================== TEST LỖI ====================

func TestAddGoDomainFromLink_InvalidRepo(t *testing.T) {
	tmpDir := t.TempDir()
	moduleName := "github.com/example/project"

	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "go.mod"),
		[]byte("module "+moduleName),
		0644,
	))

	routersDir := filepath.Join(tmpDir, "cmd", "server", "routers")
	require.NoError(t, os.MkdirAll(routersDir, 0755))

	modulesContent := `package routers
type Modules struct{}
func InitModules() *Modules { return &Modules{} }
`
	require.NoError(t, os.WriteFile(
		filepath.Join(routersDir, "modules.go"),
		[]byte(modulesContent),
		0644,
	))

	routersContent := `package routers
func initModule(modules *Modules) {}
`
	require.NoError(t, os.WriteFile(
		filepath.Join(routersDir, "routers.go"),
		[]byte(routersContent),
		0644,
	))

	utilsDir := filepath.Join(tmpDir, "internal", "shared", "utils")
	require.NoError(t, os.MkdirAll(utilsDir, 0755))

	keyContent := `package utils
var (ObjectUser int64 = 1)
`
	require.NoError(t, os.WriteFile(
		filepath.Join(utilsDir, "key_object.go"),
		[]byte(keyContent),
		0644,
	))

	err := AddGoDomainFromLink(tmpDir, moduleName, "book", "https://invalid-url")
	assert.Error(t, err)
}

func TestAddGoDomainFromLink_NoGoMod(t *testing.T) {
	resetAddGoDomainSeams(t)

	fetchTemplateFilesFromGitFunc = func(repoURL string, target string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model\n",
		}, nil
	}

	getCurrentModuleFunc = func(project string) (string, error) {
		return "", fmt.Errorf("failed to read go.mod")
	}

	err := AddGoDomainFromLink(
		t.TempDir(),
		"project",
		"book",
		"https://github.com/owner/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get target module")
}

// ==================== BENCHMARK ====================

func BenchmarkAddGoDomainFromLink(b *testing.B) {
	tmpDir := b.TempDir()
	moduleName := "github.com/example/project"

	os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module "+moduleName), 0644)

	routersDir := filepath.Join(tmpDir, "cmd", "server", "routers")
	os.MkdirAll(routersDir, 0755)

	modulesContent := `package routers
type Modules struct {
	User *user.UserModule
}
func InitModules() *Modules { return &Modules{User: &user.UserModule{}} }
`
	os.WriteFile(filepath.Join(routersDir, "modules.go"), []byte(modulesContent), 0644)

	routersContent := `package routers
func initModule(modules *Modules) {}
`
	os.WriteFile(filepath.Join(routersDir, "routers.go"), []byte(routersContent), 0644)

	utilsDir := filepath.Join(tmpDir, "internal", "shared", "utils")
	os.MkdirAll(utilsDir, 0755)

	keyContent := `package utils
var (ObjectUser int64 = 1)
`
	os.WriteFile(filepath.Join(utilsDir, "key_object.go"), []byte(keyContent), 0644)

	b.ResetTimer()
	for b.Loop() {
		_ = AddGoDomainFromLink(tmpDir, moduleName, "book", "https://github.com/owner/repo")
	}
}
func resetAddGoDomainSeams(t *testing.T) {
	t.Helper()

	fetchTemplateFilesFromGitFunc = fetchTemplateFilesFromGit
	getCurrentModuleFunc = GetCurrentModule
	validateModuleStructureFunc = ValidateModuleStructure

	mkdirAllFunc = os.MkdirAll
	writeFileFunc = os.WriteFile
	statFunc = os.Stat

	addModuleFieldFunc = AddModuleField
	addModuleInitFunc = AddModuleInit
	addRouteRegistrationFunc = AddRouteRegistration
	updateKeyObjectFunc = updateKeyObject
	fixAllImportsFunc = FixAllImports

	t.Cleanup(func() {
		fetchTemplateFilesFromGitFunc = fetchTemplateFilesFromGit
		getCurrentModuleFunc = GetCurrentModule
		validateModuleStructureFunc = ValidateModuleStructure

		mkdirAllFunc = os.MkdirAll
		writeFileFunc = os.WriteFile
		statFunc = os.Stat

		addModuleFieldFunc = AddModuleField
		addModuleInitFunc = AddModuleInit
		addRouteRegistrationFunc = AddRouteRegistration
		updateKeyObjectFunc = updateKeyObject
		fixAllImportsFunc = FixAllImports
	})
}
func TestAddGoDomainFromLink_GetCurrentModuleError(t *testing.T) {
	resetAddGoDomainSeams(t)

	fetchTemplateFilesFromGitFunc = func(repoURL string, targetDomain string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model\n",
		}, nil
	}

	getCurrentModuleFunc = func(project string) (string, error) {
		return "", fmt.Errorf("mock go.mod error")
	}

	err := AddGoDomainFromLink(
		t.TempDir(),
		"project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get target module")
	assert.Contains(t, err.Error(), "mock go.mod error")
}
func TestAddGoDomainFromLink_NoTemplateFiles(t *testing.T) {
	resetAddGoDomainSeams(t)

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{}, nil
	}

	err := AddGoDomainFromLink(
		t.TempDir(),
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no files found")
}
func TestAddGoDomainFromLink_InvalidModuleStructure(t *testing.T) {
	resetAddGoDomainSeams(t)

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return errors.New("invalid structure")
	}

	err := AddGoDomainFromLink(
		t.TempDir(),
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid module structure")
}
func TestAddGoDomainFromLink_SharedDomainMkdirError(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	mkdirAllFunc = func(string, os.FileMode) error {
		return errors.New("mkdir shared domain failed")
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create shared domain directory")
}
func TestAddGoDomainFromLink_SkipUnknownTemplatePath(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"README.md": "ignored",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.NoError(t, err)
}
func TestAddGoDomainFromLink_InvalidPathStructure(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book": "invalid",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid path structure")
}
func TestAddGoDomainFromLink_WrongDomain(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/user/model.go": "package model",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "template belongs to another domain")
}
func TestAddGoDomainFromLink_TemplateParseError(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go.tmpl": "{{ if }}",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse template")
}
func TestAddGoDomainFromLink_TemplateExecuteError(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go.tmpl": "{{.DoesNotExist}}",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "execute template")
}
func TestAddGoDomainFromLink_NonTemplateFile(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model\n",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.NoError(t, err)

	content, err := os.ReadFile(
		filepath.Join(project, "internal", "book", "model", "model.go"),
	)
	require.NoError(t, err)

	assert.Equal(t, "package model\n", string(content))
}
func TestAddGoDomainFromLink_WriteFileError(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model\n",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	writeFileFunc = func(
		string,
		[]byte,
		os.FileMode,
	) error {
		return errors.New("write failed")
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to write file")
}
func TestAddGoDomainFromLink_ModulesFileNotFound(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model\n",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	// tránh các dependency cuối function
	updateKeyObjectFunc = func(string, ModuleConfig) error {
		return nil
	}

	fixAllImportsFunc = func(string, string, string) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.NoError(t, err)
}
func TestAddGoDomainFromLink_RoutersFileNotFound(t *testing.T) {
	resetAddGoDomainSeams(t)

	project := t.TempDir()

	getCurrentModuleFunc = func(string) (string, error) {
		return "github.com/example/project", nil
	}

	fetchTemplateFilesFromGitFunc = func(string, string) (map[string]string, error) {
		return map[string]string{
			"internal/book/model/model.go": "package model\n",
		}, nil
	}

	validateModuleStructureFunc = func(
		map[string]string,
		ModuleConfig,
	) error {
		return nil
	}

	updateKeyObjectFunc = func(string, ModuleConfig) error {
		return nil
	}

	fixAllImportsFunc = func(string, string, string) error {
		return nil
	}

	err := AddGoDomainFromLink(
		project,
		"github.com/example/project",
		"book",
		"https://github.com/example/repo",
	)

	require.NoError(t, err)
}
func TestAddGoDomainFromLink_FetchError(t *testing.T) {
	resetAddGoDomainSeams(t)

	fetchTemplateFilesFromGitFunc = func(
		repoURL, domainName string,
	) (map[string]string, error) {
		return nil, errors.New("fetch failed")
	}

	err := AddGoDomainFromLink(
		t.TempDir(),
		"github.com/example/project",
		" My Book ",
		"https://github.com/example/repo",
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "fetch templates")
}
func TestAddGoDomainFromPath_SourceNotExist(t *testing.T) {
	err := AddGoDomainFromPath(
		t.TempDir(),
		"project",
		"book",
		filepath.Join(t.TempDir(), "not-exist"),
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "source path")
}
func TestAddGoDomainFromPath_SourceIsFile(t *testing.T) {
	sourceFile := filepath.Join(t.TempDir(), "source.go")
	require.NoError(t, os.WriteFile(sourceFile, []byte("package main"), 0644))

	err := AddGoDomainFromPath(
		t.TempDir(),
		"project",
		"book",
		sourceFile,
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "source path must be a directory")
}
func TestAddGoDomainFromPath_NoGoMod(t *testing.T) {
	sourceDir := t.TempDir()

	err := AddGoDomainFromPath(
		t.TempDir(),
		"project",
		"book",
		sourceDir,
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "detect source module")
}
func TestAddGoDomainFromPath_NoTemplateFiles(t *testing.T) {
	sourceDir := t.TempDir()
	projectDir := t.TempDir()

	require.NoError(t, os.WriteFile(
		filepath.Join(sourceDir, "go.mod"),
		[]byte("module github.com/example/source\n"),
		0644,
	))

	require.NoError(t, os.WriteFile(
		filepath.Join(projectDir, "go.mod"),
		[]byte("module github.com/example/project\n"),
		0644,
	))

	err := AddGoDomainFromPath(
		projectDir,
		"project",
		"book",
		sourceDir,
	)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no files found")
}
func TestAddGoDomainFromPath_Success(t *testing.T) {
	sourceDir := t.TempDir()
	projectDir := t.TempDir()

	// go.mod của source
	require.NoError(t, os.WriteFile(
		filepath.Join(sourceDir, "go.mod"),
		[]byte("module github.com/example/source\n"),
		0644,
	))

	// go.mod của project đích
	require.NoError(t, os.WriteFile(
		filepath.Join(projectDir, "go.mod"),
		[]byte("module github.com/example/project\n"),
		0644,
	))

	modelDir := filepath.Join(sourceDir, "internal", "book", "model")
	require.NoError(t, os.MkdirAll(modelDir, 0755))

	require.NoError(t, os.WriteFile(
		filepath.Join(modelDir, "model.go"),
		[]byte("package model\n"),
		0644,
	))

	err := AddGoDomainFromPath(
		projectDir,
		"project",
		"book",
		sourceDir,
	)
	require.NoError(t, err)

	outputFile := filepath.Join(
		projectDir,
		"internal",
		"book",
		"model",
		"model.go",
	)

	_, err = os.Stat(outputFile)
	require.NoError(t, err)
}
func TestGetModuleNameFromPath(t *testing.T) {
	t.Run("empty_module", func(t *testing.T) {
		dir := t.TempDir()
		goModPath := filepath.Join(dir, "go.mod")

		content := []byte("module \"\"\n")

		err := os.WriteFile(goModPath, content, 0644)
		require.NoError(t, err)

		// Kiểm tra nội dung thực tế đã ghi.
		actual, err := os.ReadFile(goModPath)
		require.NoError(t, err)
		assert.Equal(t, string(content), string(actual))

		t.Logf("go.mod content: %q", string(actual))

		_, err = GetModuleNameFromPath(dir)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty module name")
	})

	t.Run("module declaration missing", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(
			filepath.Join(dir, "go.mod"),
			[]byte("go 1.23\n"),
			0644,
		))

		_, err := GetModuleNameFromPath(dir)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "module declaration not found")
	})

	t.Run("quoted module name", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(
			filepath.Join(dir, "go.mod"),
			[]byte(`module "github.com/example/source"`+"\n"),
			0644,
		))

		got, err := GetModuleNameFromPath(dir)
		require.NoError(t, err)
		assert.Equal(t, "github.com/example/source", got)
	})
}
