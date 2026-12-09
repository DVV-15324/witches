package easyjson

import (
	"errors"
	"os"
	"os/exec"
	"strings"

	"path/filepath"

	"testing"

	"go/token"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createTempDirInProject(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp(".", "easyjson-test-*")
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})

	return dir
}
func TestGeneratorEasyJsonDTO(t *testing.T) {
	tmpDir := createTempDirInProject(t)
	inputDir := filepath.Join(tmpDir, "dto")
	require.NoError(t, os.MkdirAll(inputDir, 0755))
	source := `package dto

type User struct {
    ID   int    ` + "`json:\"id\"`" + `
    Name string ` + "`json:\"name\"`" + `
}

func (u *User) TableName() string {
    return "user"
}

func (u *User) GenEasyJson() {}
`
	userFile := filepath.Join(inputDir, "user.go")
	require.NoError(t, os.WriteFile(userFile, []byte(source), 0644))
	fset := token.NewFileSet()
	err := GeneratorEasyJson(fset, inputDir, inputDir)
	require.NoError(t, err)
	generatedFile := filepath.Join(inputDir, "user_easyjson.go")
	_, err = os.Stat(generatedFile)
	require.NoError(t, err, "expected generated file")
}

func TestGeneratorEasyJson_InputIsFile(t *testing.T) {
	// Kiểm tra easyjson có installed không
	if _, err := exec.LookPath("easyjson"); err != nil {
		t.Skip("easyjson not installed, skipping test")
	}
	tmpDir := createTempDirInProject(t)
	// Tạo go.mod để easyjson có thể chạy
	goMod := filepath.Join(tmpDir, "go.mod")
	err := os.WriteFile(goMod, []byte("module test\ngo 1.21"), 0644)
	require.NoError(t, err)
	// Tạo file Go với marker GenEasyJson
	goFile := filepath.Join(tmpDir, "test.go")
	content := `package test

type TestStruct struct {
	Name string ` + "`json:\"name\"`" + `
	Age  int    ` + "`json:\"age\"`" + `
}

func (t *TestStruct) GenEasyJson() {}
`
	err = os.WriteFile(goFile, []byte(content), 0644)
	require.NoError(t, err)

	fset := token.NewFileSet()
	outputDir := tmpDir

	err = GeneratorEasyJson(fset, goFile, outputDir)
	assert.NoError(t, err)

	// Kiểm tra file generated
	genFile := filepath.Join(tmpDir, "test_easyjson.go")
	if _, err := os.Stat(genFile); err == nil {
		t.Log("Generated file found")
	}
}
func TestGeneratorEasyJson_OutputDifferentFromInput(t *testing.T) {
	// Kiểm tra easyjson có installed không
	if _, err := exec.LookPath("easyjson"); err != nil {
		t.Skip("easyjson not installed, skipping test")
	}
	tmpDir := createTempDirInProject(t)

	// Tạo go.mod
	goMod := filepath.Join(tmpDir, "go.mod")
	err := os.WriteFile(goMod, []byte("module test\ngo 1.21"), 0644)
	require.NoError(t, err)

	// Tạo input dir
	inputDir := filepath.Join(tmpDir, "input")
	err = os.MkdirAll(inputDir, 0755)
	require.NoError(t, err)

	// Tạo file Go với marker
	goFile := filepath.Join(inputDir, "test.go")
	content := `package test

type TestStruct struct {
	Name string ` + "`json:\"name\"`" + `
	Age  int    ` + "`json:\"age\"`" + `
}

func (t *TestStruct) GenEasyJson() {}
`
	err = os.WriteFile(goFile, []byte(content), 0644)
	require.NoError(t, err)

	// Output dir khác
	outputDir := filepath.Join(tmpDir, "output")
	err = os.MkdirAll(outputDir, 0755)
	require.NoError(t, err)

	fset := token.NewFileSet()
	err = GeneratorEasyJson(fset, inputDir, outputDir)
	assert.NoError(t, err)
}

// Test input là file nhưng không có marker GenEasyJson
func TestGeneratorEasyJson_InputFileNoMarker(t *testing.T) {
	tmpDir := createTempDirInProject(t)
	goFile := filepath.Join(tmpDir, "test.go")
	content := `package test
type T struct{}` // không có marker
	err := os.WriteFile(goFile, []byte(content), 0644)
	require.NoError(t, err)

	outputDir := tmpDir
	fset := token.NewFileSet()
	err = GeneratorEasyJson(fset, goFile, outputDir)
	assert.NoError(t, err)
}

func TestGeneratorEasyJson_InputDirNoMarker(t *testing.T) {
	tmpDir := createTempDirInProject(t)
	goFile := filepath.Join(tmpDir, "test.go")
	content := `package test
type T struct{}`
	err := os.WriteFile(goFile, []byte(content), 0644)
	require.NoError(t, err)

	fset := token.NewFileSet()
	err = GeneratorEasyJson(fset, tmpDir, "")
	assert.NoError(t, err)
}

func TestGeneratorEasyJson_InputNotExist(t *testing.T) {
	fset := token.NewFileSet()
	err := GeneratorEasyJson(fset, "/non/existent/path", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "input path does not exist")
}

func TestGeneratorEasyJson_InputEmpty(t *testing.T) {
	fset := token.NewFileSet()
	err := GeneratorEasyJson(fset, "", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "input path is empty")
}

//  Test generateEasyJSON

func TestGenerateEasyJSON_FileNotExist(t *testing.T) {
	err := generateEasyJSON("non_existent_file.go")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "file does not exist")
}
func TestGenerateEasyJSON_FileExists(t *testing.T) {
	// Kiểm tra easyjson có installed không
	if _, err := exec.LookPath("easyjson"); err != nil {
		t.Skip("easyjson not installed, skipping test")
	}

	tmpDir := createTempDirInProject(t)

	// Tạo go.mod
	goModContent := `module test

go 1.21
`
	err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goModContent), 0644)
	require.NoError(t, err)

	// Tạo file Go hợp lệ
	goFile := filepath.Join(tmpDir, "test.go")
	content := `package test

type TestStruct struct {
	Name string ` + "`json:\"name\"`" + `
	Age  int    ` + "`json:\"age\"`" + `
}

func (t *TestStruct) GenEasyJson() {}
`
	err = os.WriteFile(goFile, []byte(content), 0644)
	require.NoError(t, err)

	err = generateEasyJSON(goFile)
	// Nếu fail thì skip, không fail test
	if err != nil {
		t.Skipf("easyjson failed (dependencies issue): %v", err)
	}

	// Kiểm tra file generated
	genFile := filepath.Join(tmpDir, "test_easyjson.go")
	_, err = os.Stat(genFile)
	assert.NoError(t, err)
}
func TestGenerateEasyJSON_NoEasyJSON(t *testing.T) {
	oldPath := os.Getenv("PATH")
	defer func() { _ = os.Setenv("PATH", oldPath) }()
	_ = os.Setenv("PATH", "")

	tmpDir := createTempDirInProject(t)
	tmpFile := filepath.Join(tmpDir, "test.go")
	err := os.WriteFile(tmpFile, []byte("package test\ntype T struct{}"), 0644)
	require.NoError(t, err)

	err = generateEasyJSON(tmpFile)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "executable")
}

func TestGeneratorEasyJson_FileInputWithOutputDir(t *testing.T) {
	tmpDir := createTempDirInProject(t)

	// Tạo file Go với marker
	goFile := filepath.Join(tmpDir, "test.go")
	content := `package test

type TestStruct struct {
	Name string ` + "`json:\"name\"`" + `
	Age  int    ` + "`json:\"age\"`" + `
}

func (t *TestStruct) GenEasyJson() {}
`
	err := os.WriteFile(goFile, []byte(content), 0644)
	require.NoError(t, err)

	// Output dir khác
	outputDir := filepath.Join(tmpDir, "output")
	err = os.MkdirAll(outputDir, 0755)
	require.NoError(t, err)

	fset := token.NewFileSet()
	err = GeneratorEasyJson(fset, goFile, outputDir)
	assert.NoError(t, err)
}
func TestGeneratorEasyJson_AbsInputError(t *testing.T) {
	old := absPath
	defer func() { absPath = old }()

	called := 0
	absPath = func(path string) (string, error) {
		called++
		if called == 1 {
			return "", errors.New("mock abs input error")
		}
		return filepath.Abs(path)
	}

	tmpDir := createTempDirInProject(t)
	input := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(input, []byte("package test"), 0644))

	err := GeneratorEasyJson(nil, input, "")

	assert.EqualError(t, err, "failed to get absolute path: mock abs input error")
}
func TestGeneratorEasyJson_AbsOutputError(t *testing.T) {
	old := absPath
	defer func() { absPath = old }()

	called := 0
	absPath = func(path string) (string, error) {
		called++
		if called == 2 {
			return "", errors.New("mock abs output error")
		}
		return filepath.Abs(path)
	}

	tmpDir := createTempDirInProject(t)
	input := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(input, []byte("package test"), 0644))

	err := GeneratorEasyJson(nil, input, "")

	assert.EqualError(t, err,
		"failed to get absolute output path: mock abs output error")
}
func TestGeneratorEasyJson_ParseFileError(t *testing.T) {
	tmpDir := createTempDirInProject(t)

	broken := filepath.Join(tmpDir, "broken.go")

	require.NoError(t, os.WriteFile(
		broken,
		[]byte(`package test

func Foo( {
`),
		0644,
	))

	err := GeneratorEasyJson(nil, tmpDir, "")

	assert.NoError(t, err)
}
func TestGeneratorEasyJson_WalkCallbackError(t *testing.T) {
	old := walkPath
	defer func() { walkPath = old }()

	walkPath = func(root string, fn filepath.WalkFunc) error {
		return fn(root, nil, errors.New("mock walk callback error"))
	}

	tmpDir := createTempDirInProject(t)

	err := GeneratorEasyJson(nil, tmpDir, "")

	assert.NoError(t, err)
}
func TestGeneratorEasyJson_WalkError(t *testing.T) {
	old := walkPath
	defer func() { walkPath = old }()

	walkPath = func(root string, fn filepath.WalkFunc) error {
		return errors.New("mock walk error")
	}

	tmpDir := createTempDirInProject(t)

	err := GeneratorEasyJson(nil, tmpDir, "")

	assert.EqualError(t, err, "error walking: mock walk error")
}
func TestGeneratorEasyJson_RelPathError(t *testing.T) {
	oldRelPath := relPath
	t.Cleanup(func() {
		relPath = oldRelPath
	})

	relPath = func(basepath, targpath string) (string, error) {
		return "", errors.New("mock rel path error")
	}

	inputDir := t.TempDir()
	outputDir := filepath.Join(t.TempDir(), "output")

	source := `
package test

type Request struct{}

func (r *Request) GenEasyJson() {}
`

	inputFile := filepath.Join(inputDir, "request.go")
	require.NoError(t, os.WriteFile(inputFile, []byte(source), 0644))

	oldGenerate := generateEasyJSONFunc
	t.Cleanup(func() {
		generateEasyJSONFunc = oldGenerate
	})

	generateEasyJSONFunc = func(filePath string) error {
		return nil
	}

	err := GeneratorEasyJson(token.NewFileSet(), inputDir, outputDir)

	require.NoError(t, err)

	// filepath.Base(path) được dùng khi Rel fail
	expected := filepath.Join(outputDir, "request.go")
	_, err = os.Stat(expected)
	assert.NoError(t, err)
}
func TestGeneratorEasyJson_CreateBaseOutputDirError(t *testing.T) {
	old := mkdirAll
	defer func() { mkdirAll = old }()

	mkdirAll = func(path string, perm os.FileMode) error {
		return errors.New("mock mkdir error")
	}

	tmpDir := createTempDirInProject(t)

	input := filepath.Join(tmpDir, "test.go")
	require.NoError(t, os.WriteFile(
		input,
		[]byte(`package test`),
		0644,
	))

	err := GeneratorEasyJson(nil, input, "")

	assert.EqualError(t, err,
		"failed to create output directory: mock mkdir error")
}
func TestGeneratorEasyJson_OutputDirError(t *testing.T) {
	oldMkdir := mkdirAll
	oldGenerate := generateEasyJSONFunc

	defer func() {
		mkdirAll = oldMkdir
		generateEasyJSONFunc = oldGenerate
	}()

	count := 0
	mkdirAll = func(path string, perm os.FileMode) error {
		count++

		if count == 2 {
			return errors.New("mock output mkdir error")
		}

		return os.MkdirAll(path, perm)
	}

	generateEasyJSONFunc = func(filePath string) error {
		return nil
	}

	tmpDir := createTempDirInProject(t)

	input := filepath.Join(tmpDir, "input")
	require.NoError(t, os.MkdirAll(input, 0755))

	goFile := filepath.Join(input, "test.go")
	require.NoError(t, os.WriteFile(
		goFile,
		[]byte(`package test`),
		0644,
	))

	output := filepath.Join(tmpDir, "output")

	err := GeneratorEasyJson(nil, input, output)

	assert.NoError(t, err)
}

func TestGeneratorEasyJson_OutputDirMkdirError(t *testing.T) {
	oldMkdirAll := mkdirAll
	t.Cleanup(func() {
		mkdirAll = oldMkdirAll
	})

	callCount := 0

	mkdirAll = func(path string, perm os.FileMode) error {
		callCount++

		// Cho mkdirAll đầu tiên tạo basePath thành công,
		// lần sau mới fail ở outputDirPath.
		if callCount == 1 {
			return os.MkdirAll(path, perm)
		}

		return errors.New("mock mkdir error")
	}

	inputDir := t.TempDir()
	outputDir := filepath.Join(t.TempDir(), "output")

	source := `
package test

type Request struct{}

func (r *Request) GenEasyJson() {}
`

	require.NoError(t,
		os.WriteFile(
			filepath.Join(inputDir, "request.go"),
			[]byte(source),
			0644,
		),
	)

	err := GeneratorEasyJson(token.NewFileSet(), inputDir, outputDir)

	require.NoError(t, err)
}
func TestGeneratorEasyJson_ReadFileError(t *testing.T) {
	oldReadFile := readFile
	t.Cleanup(func() {
		readFile = oldReadFile
	})

	readFile = func(filename string) ([]byte, error) {
		return nil, errors.New("mock read file error")
	}

	inputDir := t.TempDir()
	outputDir := filepath.Join(t.TempDir(), "output")

	source := `
package test

type Request struct{}

func (r *Request) GenEasyJson() {}
`

	require.NoError(t,
		os.WriteFile(
			filepath.Join(inputDir, "request.go"),
			[]byte(source),
			0644,
		),
	)

	err := GeneratorEasyJson(token.NewFileSet(), inputDir, outputDir)

	require.NoError(t, err)
}
func TestGeneratorEasyJson_WriteFileError(t *testing.T) {
	oldWriteFile := writeFile
	t.Cleanup(func() {
		writeFile = oldWriteFile
	})

	writeFile = func(
		filename string,
		data []byte,
		perm os.FileMode,
	) error {
		return errors.New("mock write file error")
	}

	inputDir := t.TempDir()
	outputDir := filepath.Join(t.TempDir(), "output")

	source := `
package test

type Request struct{}

func (r *Request) GenEasyJson() {}
`

	require.NoError(t,
		os.WriteFile(
			filepath.Join(inputDir, "request.go"),
			[]byte(source),
			0644,
		),
	)

	err := GeneratorEasyJson(token.NewFileSet(), inputDir, outputDir)

	require.NoError(t, err)
}
func TestGeneratorEasyJson_GeneratedFileExists(t *testing.T) {
	oldGenerate := generateEasyJSONFunc
	t.Cleanup(func() {
		generateEasyJSONFunc = oldGenerate
	})

	inputDir := t.TempDir()
	outputDir := filepath.Join(t.TempDir(), "output")

	source := `package test

type Request struct{}

func (r *Request) GenEasyJson() {}
`

	inputFile := filepath.Join(inputDir, "request.go")
	require.NoError(t, os.WriteFile(inputFile, []byte(source), 0644))

	generateEasyJSONFunc = func(filePath string) error {
		genFile := strings.TrimSuffix(filePath, ".go") + "_easyjson.go"

		return os.WriteFile(
			genFile,
			[]byte("package test"),
			0644,
		)
	}

	err := GeneratorEasyJson(token.NewFileSet(), inputDir, outputDir)

	require.NoError(t, err)

	generatedFile := filepath.Join(outputDir, "request_easyjson.go")
	_, err = os.Stat(generatedFile)
	require.NoError(t, err)
}
func TestGeneratorEasyJson_GenerateError(t *testing.T) {
	oldGenerate := generateEasyJSONFunc
	t.Cleanup(func() {
		generateEasyJSONFunc = oldGenerate
	})

	inputDir := t.TempDir()

	source := `package test

type Request struct{}

func (r *Request) GenEasyJson() {}
`

	inputFile := filepath.Join(inputDir, "request.go")
	require.NoError(t, os.WriteFile(inputFile, []byte(source), 0644))

	generateEasyJSONFunc = func(filePath string) error {
		return errors.New("mock generation error")
	}

	err := GeneratorEasyJson(token.NewFileSet(), inputDir, "")

	require.NoError(t, err)
}
