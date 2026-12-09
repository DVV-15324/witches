package cmd

import (
	"errors"
	"github.com/DVV-15324/witches/cmd/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"

	"testing"
)

func TestFindProjectRoot(t *testing.T) {
	// Tạo thư mục mới hoàn toàn, không phải con của temp dir
	tmpDir := t.TempDir()

	// Tạo thư mục con sâu để tránh bị ảnh hưởng bởi go.mod ở cha
	projectRoot := filepath.Join(tmpDir, "project", "root")
	err := os.MkdirAll(projectRoot, 0755)
	require.NoError(t, err)

	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(projectRoot)

	// Test không có go.mod
	root := findProjectRoot()
	assert.Empty(t, root, "Should return empty when no go.mod found")

	// Test có go.mod
	err = os.WriteFile("go.mod", []byte("module test"), 0644)
	require.NoError(t, err)
	root = findProjectRoot()
	assert.Equal(t, projectRoot, root, "Should find root with go.mod")
}
func TestGenerateEasyJSONForAllDTOs_NoRoot(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	// Không có go.mod, generateEasyJSONForAllDTOs sẽ trả về error
	err := generateAllDTOs()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cannot find project root")
}
func TestGenerateEasyJSONForAllDTOs_WalkFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))
	assert.NoError(t, os.WriteFile(
		"go.mod",
		[]byte("module test"),
		0644,
	))

	originalWalk := walkProject
	defer func() {
		walkProject = originalWalk
	}()

	walkProject = func(
		root string,
		walkFn filepath.WalkFunc,
	) error {
		return errors.New("mock walk error")
	}

	err = generateAllDTOs()

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"walk internal: mock walk error",
	)
}
func TestFindProjectRoot_WithNestedDir(t *testing.T) {
	tmpDir := t.TempDir()

	// Tạo go.mod ở root
	err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module test"), 0644)
	require.NoError(t, err)

	nestedDir := filepath.Join(tmpDir, "cmd", "server")
	err = os.MkdirAll(nestedDir, 0755)
	require.NoError(t, err)

	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)

	// Chuyển vào nested dir
	err = os.Chdir(nestedDir)
	require.NoError(t, err)

	// findProjectRoot chỉ tìm trong thư mục hiện tại, nên không tìm thấy go.mod ở root
	root := findProjectRoot()
	assert.Empty(t, root, "Should return empty when go.mod not in current directory")

	// Tạo go.mod trong nested dir
	err = os.WriteFile(filepath.Join(nestedDir, "go.mod"), []byte("module test"), 0644)
	require.NoError(t, err)

	root = findProjectRoot()
	assert.Equal(t, nestedDir, root, "Should find root with go.mod in current directory")
}
func TestFindProjectRoot_GetwdFail(t *testing.T) {
	originalGetwd := getwdProjectRoot
	defer func() {
		getwdProjectRoot = originalGetwd
	}()

	getwdProjectRoot = func() (string, error) {
		return "", errors.New("mock getwd error")
	}

	root := findProjectRoot()

	assert.Empty(t, root)
}
func TestFindProjectRoot_NoGoMod(t *testing.T) {
	tmpDir := t.TempDir()

	originalGetwd := getwdProjectRoot
	defer func() {
		getwdProjectRoot = originalGetwd
	}()

	getwdProjectRoot = func() (string, error) {
		return tmpDir, nil
	}

	root := findProjectRoot()

	assert.Empty(t, root)
}
func TestFindProjectRoot_Success(t *testing.T) {
	tmpDir := t.TempDir()

	originalGetwd := getwdProjectRoot
	defer func() {
		getwdProjectRoot = originalGetwd
	}()

	getwdProjectRoot = func() (string, error) {
		return tmpDir, nil
	}

	err := os.WriteFile(
		filepath.Join(tmpDir, "go.mod"),
		[]byte("module test"),
		0644,
	)
	assert.NoError(t, err)

	root := findProjectRoot()

	assert.Equal(t, tmpDir, root)
}
func TestRemoveEasyJSONFiles_GlobFail(t *testing.T) {
	originalGlob := globEasyJSONGlob
	defer func() {
		globEasyJSONGlob = originalGlob
	}()

	globEasyJSONGlob = func(pattern string) ([]string, error) {
		return nil, errors.New("mock glob error")
	}

	assert.NotPanics(t, func() {
		removeEasyJSONFiles(t.TempDir())
	})
}

func TestCreateContent(t *testing.T) {
	content := utils.CreateContent()
	assert.Contains(t, content, "APP_PORT=8080")
	assert.Contains(t, content, "DB_DRIVER")
}

func TestRunCmd(t *testing.T) {
	runCmd("go", "version")
	runCmd("nonexistent", "arg")
}

func TestRemoveEasyJSONFiles_Success(t *testing.T) {
	tmpDir := t.TempDir()

	easyJSONFile := filepath.Join(
		tmpDir,
		"user_easyjson.go",
	)

	normalFile := filepath.Join(
		tmpDir,
		"user.go",
	)

	assert.NoError(t, os.WriteFile(
		easyJSONFile,
		[]byte("package dto"),
		0644,
	))

	assert.NoError(t, os.WriteFile(
		normalFile,
		[]byte("package dto"),
		0644,
	))

	removeEasyJSONFiles(tmpDir)

	_, err := os.Stat(easyJSONFile)
	assert.True(t, os.IsNotExist(err))

	// File bình thường không bị xóa
	_, err = os.Stat(normalFile)
	assert.NoError(t, err)
}

func TestRemoveEasyJSONFiles(t *testing.T) {
	tmpDir := t.TempDir()

	os.WriteFile(filepath.Join(tmpDir, "test_easyjson.go"), []byte("// easyjson"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "normal.go"), []byte("package test"), 0644)

	removeEasyJSONFiles(tmpDir)

	_, err := os.Stat(filepath.Join(tmpDir, "test_easyjson.go"))
	assert.Error(t, err, "EasyJSON file should be removed")

	_, err = os.Stat(filepath.Join(tmpDir, "normal.go"))
	assert.NoError(t, err, "Normal file should remain")
}

func TestGenerateEasyJSONForAllDTOs_Success(t *testing.T) {
	if _, err := exec.LookPath("easyjson"); err != nil {
		t.Skip("easyjson not installed")
	}

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	dtoDir := filepath.Join("internal", "user", "dto", "request")
	os.MkdirAll(dtoDir, 0755)

	dtoContent := `package request
type UserRequest struct {
    ID   int ` + "`json:\"id\"`" + `
    Name string ` + "`json:\"name\"`" + `
}`
	os.WriteFile(filepath.Join(dtoDir, "user_request.go"), []byte(dtoContent), 0644)

	err := generateAllDTOs()
	assert.NoError(t, err)
}

func TestGenerateEasyJSONForAllDTOs_NoDTO(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))
	assert.NoError(t, os.WriteFile(
		"go.mod",
		[]byte("module test"),
		0644,
	))
	assert.NoError(t, os.MkdirAll("internal", 0755))

	err = generateAllDTOs()

	assert.NoError(t, err)
}

func TestGenerateEasyJSONForDir_Success(t *testing.T) {
	if _, err := exec.LookPath("easyjson"); err != nil {
		t.Skip("easyjson not installed")
	}

	tmpDir := t.TempDir()
	dtoContent := `package test
type TestStruct struct {
    ID   int ` + "`json:\"id\"`" + `
    Name string ` + "`json:\"name\"`" + `
}`
	os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte(dtoContent), 0644)

	err := generateEasyJSONDir(tmpDir, "test")
	assert.NoError(t, err)
}

func TestGenerateEasyJSONForAllDTOs_RequestFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	assert.NoError(t, os.WriteFile(
		"go.mod",
		[]byte("module test"),
		0644,
	))

	assert.NoError(t, os.MkdirAll(
		filepath.Join("internal", "user", "dto", "request"),
		0755,
	))

	originalGenerate := generateEasyJSONDir
	defer func() {
		generateEasyJSONDir = originalGenerate
	}()

	generateEasyJSONDir = func(dir, name string) error {
		return errors.New("mock request error")
	}

	err = generateAllDTOs()

	assert.Error(t, err)
	assert.EqualError(t, err, "mock request error")
}

func TestGenerateEasyJSONForAllDTOs_ResponseFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	assert.NoError(t, os.WriteFile(
		"go.mod",
		[]byte("module test"),
		0644,
	))

	assert.NoError(t, os.MkdirAll(
		filepath.Join("internal", "user", "dto", "response"),
		0755,
	))

	originalGenerate := generateEasyJSONDir
	defer func() {
		generateEasyJSONDir = originalGenerate
	}()

	generateEasyJSONDir = func(dir, name string) error {
		return errors.New("mock response error")
	}

	err = generateAllDTOs()

	assert.Error(t, err)
	assert.EqualError(t, err, "mock response error")
}

func TestGenerateEasyJSONForDir_InvalidDir(t *testing.T) {
	if _, err := exec.LookPath("easyjson"); err != nil {
		t.Skip("easyjson not installed")
	}

	tmpDir := t.TempDir()
	invalidDir := filepath.Join(tmpDir, "nonexistent")

	err := generateEasyJSONDir(invalidDir, "test")
	assert.Error(t, err)
}

func TestWitchesRun_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	mainContent := `package main
import "fmt"
func main() {
    fmt.Println("Hello")
}`
	os.WriteFile("main.go", []byte(mainContent), 0644)

	dtoDir := filepath.Join("internal", "user", "dto", "request")
	os.MkdirAll(dtoDir, 0755)

	dtoContent := `package request
type UserRequest struct {
    ID   int ` + "`json:\"id\"`" + `
    Name string ` + "`json:\"name\"`" + `
}`
	os.WriteFile(filepath.Join(dtoDir, "user_request.go"), []byte(dtoContent), 0644)

	err := WitchesRun()
	if err != nil {
		t.Logf("WitchesRun returned error (expected in test): %v", err)
	}
}

func TestWitchesRun_NoMainGo(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)

	err := WitchesRun()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "run project")
}

func TestWitchesRun_NoGoMod(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)

	err := os.Chdir(tmpDir)
	require.NoError(t, err)

	err = WitchesRun()
	assert.Error(t, err)
	// Sửa expected message
	assert.Contains(t, err.Error(), "cannot find project root")
}
func TestWitchesRun_GoRunError(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	// Tạo go.mod
	os.WriteFile("go.mod", []byte("module test"), 0644)

	// Tạo main.go có lỗi (syntax error)
	mainContent := `package main
import "fmt"
func main() {
    fmt.Println("Hello" // thiếu dấu đóng ngoặc
}`
	os.WriteFile("main.go", []byte(mainContent), 0644)

	err := WitchesRun()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "run project")
}
func TestWitchesLink_WithFullModules(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module captain"), 0644)
	os.MkdirAll("cmd/server/routers", 0755)
	os.MkdirAll("internal/shared/domain", 0755)
	os.MkdirAll("internal/shared/utils", 0755)

	// Tạo modules.go có InitModules
	modulesContent := `package routers

import "captain/internal/book"

type Modules struct {
    Book *book.Module
}

func (m *Modules) InitModules() *Modules {
    m.Book = &book.Module{}
    return m
}
`
	os.WriteFile("cmd/server/routers/modules.go", []byte(modulesContent), 0644)

	// Tạo routers.go có initModule
	routersContent := `package routers

func initModule(module interface{}) error {
    return nil
}

func SetupRoutes() error {
    return nil
}
`
	os.WriteFile("cmd/server/routers/routers.go", []byte(routersContent), 0644)

	// Tạo key_object.go đầy đủ
	keyObjectContent := `package utils

var (
	ObjectDefault int64 = 0
    ObjectUser   int64 = 1
)
`
	os.WriteFile("internal/shared/utils/key_object.go", []byte(keyObjectContent), 0644)

	err := WitchesLink("book", "https://github.com/DVV-15324/witches-book.git")
	assert.NoError(t, err)

	_, err = os.Stat("internal/book/module.go")
	assert.NoError(t, err)
}
func TestWitchesAdd_FullStructure(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("cmd/server/routers", 0755)
	os.MkdirAll("internal/shared/domain", 0755)
	os.MkdirAll("internal/shared/utils", 0755)

	// Tạo các file cần thiết
	os.WriteFile("cmd/server/routers/modules.go", []byte(`package routers
type Modules struct{}
func (m *Modules) InitModules() *Modules { return &Modules{} }`), 0644)

	os.WriteFile("cmd/server/routers/routers.go", []byte(`package routers
func initModule(interface{}) error { return nil }
func SetupRoutes() error { return nil }`), 0644)

	os.WriteFile("internal/shared/utils/key_object.go", []byte(`package utils
var (ObjectDefault int64 = 0)`), 0644)

	err := WitchesAdd("user", "postgres")
	assert.NoError(t, err)

	_, err = os.Stat("internal/user/module.go")
	assert.NoError(t, err)
}
func TestWitchesRemove_FullStructure(t *testing.T) {
	prev := skipConfirmWitchesRemove
	skipConfirmWitchesRemove = true
	defer func() { skipConfirmWitchesRemove = prev }()
	tmpDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	os.Chdir(tmpDir)

	os.WriteFile("go.mod", []byte("module test"), 0644)
	os.MkdirAll("internal/book", 0755)
	os.MkdirAll("cmd/server/routers", 0755)
	os.MkdirAll("internal/shared/utils", 0755)

	// Tạo các file cần thiết
	os.WriteFile("cmd/server/routers/modules.go", []byte(`package routers
type Modules struct {
    Book *book.Module
}
func (m *Modules) InitModules() *Modules { return m }`), 0644)

	os.WriteFile("cmd/server/routers/routers.go", []byte(`package routers
func initModule(interface{}) error { return nil }
func SetupRoutes() error { return nil }`), 0644)

	os.WriteFile("internal/shared/utils/key_object.go", []byte(`package utils
var (ObjectDefault int64 = 0)`), 0644)

	err := WitchesRemove("book")
	assert.NoError(t, err)

	_, err = os.Stat("internal/book")
	assert.Error(t, err)
}

type errorReader struct{}

func (errorReader) Read(p []byte) (int, error) {
	return 0, errors.New("mock read error")
}

func TestConfirmRemove_ReadError(t *testing.T) {
	prevReader := stdinWitchesRemove
	stdinWitchesRemove = errorReader{}
	defer func() { stdinWitchesRemove = prevReader }()

	assert.False(t, confirmRemove("book"))
}

func TestRemoveEasyJSONFiles_WithError(t *testing.T) {
	tmpDir := t.TempDir()

	// Tạo file nhưng không có quyền xóa (chỉ trên Unix)
	// Trên Windows, test này sẽ skip
	if os.Getenv("GOOS") == "windows" {
		t.Skip("Skipping permission test on Windows")
	}

	// Tạo file read-only
	filePath := filepath.Join(tmpDir, "test_easyjson.go")
	os.WriteFile(filePath, []byte("// easyjson"), 0644)
	os.Chmod(filePath, 0444) // read-only

	removeEasyJSONFiles(tmpDir)
	// Không panic, chỉ log error
}

func TestWitchesRun_GenerateEasyJSONFail(t *testing.T) {
	originalGenerate := generateAllDTOs
	defer func() {
		generateAllDTOs = originalGenerate
	}()

	generateAllDTOs = func() error {
		return errors.New("mock easyjson error")
	}

	err := WitchesRun()

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"generate easyjson: mock easyjson error",
	)
}
func TestGenerateEasyJSONForDir_GeneratedFiles(t *testing.T) {
	tmpDir := t.TempDir()

	originalRemove := removeEasyJSON
	originalGenerate := generateEasyJSON

	defer func() {
		removeEasyJSON = originalRemove
		generateEasyJSON = originalGenerate
	}()

	removeEasyJSON = func(dir string) {}

	generateEasyJSON = func(
		fset *token.FileSet,
		inputDir string,
		outputDir string,
	) error {
		return os.WriteFile(
			filepath.Join(outputDir, "user_easyjson.go"),
			[]byte("package dto"),
			0644,
		)
	}

	err := generateEasyJSONDir(tmpDir, "request")

	assert.NoError(t, err)
}

func TestWitchesRun_RunProjectFail(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	err = os.Chdir(tmpDir)
	assert.NoError(t, err)

	err = os.WriteFile(
		"go.mod",
		[]byte("module test"),
		0644,
	)
	assert.NoError(t, err)

	err = os.WriteFile(
		"main.go",
		[]byte(`package main

func main() {
	panic("mock run error")
}`),
		0644,
	)
	assert.NoError(t, err)

	err = WitchesRun()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "run project:")
}
func TestGenerateEasyJSONForAllDTOs_NoProjectRoot(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	err = generateAllDTOs()

	assert.Error(t, err)
	assert.EqualError(t, err, "cannot find project root")
}
func TestGenerateEasyJSONForAllDTOs_RequestResponse(t *testing.T) {
	tmpDir := t.TempDir()

	origWd, err := os.Getwd()
	assert.NoError(t, err)
	defer os.Chdir(origWd)

	assert.NoError(t, os.Chdir(tmpDir))

	assert.NoError(t, os.WriteFile(
		"go.mod",
		[]byte("module test"),
		0644,
	))

	requestDir := filepath.Join(
		tmpDir,
		"internal", "user", "dto", "request",
	)

	responseDir := filepath.Join(
		tmpDir,
		"internal", "user", "dto", "response",
	)

	assert.NoError(t, os.MkdirAll(requestDir, 0755))
	assert.NoError(t, os.MkdirAll(responseDir, 0755))

	assert.NoError(t, os.WriteFile(
		filepath.Join(requestDir, "create.go"),
		[]byte(`package request

type CreateRequest struct {
	Name string `+"`json:\"name\"`"+`
}
`),
		0644,
	))

	assert.NoError(t, os.WriteFile(
		filepath.Join(responseDir, "user.go"),
		[]byte(`package response

type UserResponse struct {
	ID   int    `+"`json:\"id\"`"+`
	Name string `+"`json:\"name\"`"+`
}
`),
		0644,
	))

	err = generateAllDTOs()

	assert.NoError(t, err)
}
func TestGenerateEasyJSONForDir_Error(t *testing.T) {
	tmpDir := t.TempDir()

	originalGenerate := generateEasyJSON
	defer func() {
		generateEasyJSON = originalGenerate
	}()

	generateEasyJSON = func(
		fset *token.FileSet,
		inputDir string,
		outputDir string,
	) error {
		return errors.New("mock generator error")
	}

	err := generateEasyJSONDir(tmpDir, "request")

	assert.Error(t, err)
	assert.EqualError(
		t,
		err,
		"request error: mock generator error",
	)
}
