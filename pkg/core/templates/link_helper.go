package template

import (
	"bytes"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func ValidateModuleStructure(templateFiles map[string]string, config ModuleConfig) error {
	required := []string{
		fmt.Sprintf("internal/%s/model/model.go", config.Name),
		fmt.Sprintf("internal/%s/handler/handler.go", config.Name),
		fmt.Sprintf("internal/%s/repository/repository.go", config.Name),
		fmt.Sprintf("internal/%s/usecase/usecase.go", config.Name),
		fmt.Sprintf("internal/%s/module.go", config.Name),
	}
	moduleFiles := make(map[string][]string)
	migrationFiles := []string{}
	hasSharedDomain := false
	for path := range templateFiles {
		// Kiểm tra migration files - nằm trong domain
		pathMigrate := fmt.Sprintf("internal/%s/migrate/migrations", config.Name)
		if strings.HasPrefix(path, pathMigrate) {
			migrationFiles = append(migrationFiles, path)
			continue
		}
		// Kiểm tra shared domain
		sharedDomainPath := fmt.Sprintf("internal/shared/domain/%s.go", config.Name)
		if path == sharedDomainPath {
			hasSharedDomain = true
			continue
		}
		// Kiểm tra internal files
		parts := strings.Split(strings.TrimPrefix(path, "internal/"), "/")
		if len(parts) < 2 {
			continue
		}
		module := parts[0]
		filename := strings.Join(parts[1:], "/")
		moduleFiles[module] = append(moduleFiles[module], filename)
	}
	// Validate internal files
	for module, files := range moduleFiles {
		hasRequiredFiles := true
		for _, requiredFile := range required {
			expected := strings.TrimPrefix(requiredFile, "internal/"+module+"/")
			found := false

			for _, f := range files {
				if f == expected {
					found = true
					break
				}
			}

			if !found {
				hasRequiredFiles = false
				break
			}
		}

		if hasRequiredFiles {
			fmt.Printf("  Module '%s' has all required files\n", module)
		} else {
			fmt.Printf("  Module '%s' missing some files\n", module)
		}
	}
	// Check migration files
	if len(migrationFiles) > 0 {
		fmt.Printf("  Found %d migration files in internal/%s/migrate/migrations/\n", len(migrationFiles), config.Name)
		for _, mf := range migrationFiles {
			fmt.Printf("    - %s\n", mf)
		}
	} else {
		fmt.Printf("  No migration files found in internal/%s/migrate/migrations/\n", config.Name)
	}
	// Check shared domain
	if hasSharedDomain {
		fmt.Printf("  Found internal/shared/domain/%s.go\n", config.Name)
	}
	if len(moduleFiles) == 0 && len(migrationFiles) == 0 && !hasSharedDomain {
		return fmt.Errorf("no module files, migration files, or shared domain found")
	}
	return nil
}

func RewriteModuleImports(filePath, sourceModule, targetModule string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		return err
	}
	changed := false
	for _, imp := range node.Imports {
		oldPath := strings.Trim(imp.Path.Value, `"`)
		newPath := NormalizeImportPath(oldPath, sourceModule, targetModule)
		if newPath != oldPath {
			imp.Path.Value = fmt.Sprintf(`"%s"`, newPath)
			changed = true
			fmt.Printf("    %s → %s\n", oldPath, newPath)
		}
	}
	if !changed {
		return nil
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, node); err != nil {
		return err
	}
	return os.WriteFile(filePath, buf.Bytes(), 0644)
}
func FixAllImports(projectDir, sourceModule, targetModule string) error {
	if targetModule == "" {
		var err error
		targetModule, err = GetCurrentModule(projectDir)
		if err != nil {
			return fmt.Errorf("failed to get target module: %w", err)
		}

		fmt.Printf("  Using target module from go.mod: %s\n", targetModule)
	}

	fmt.Printf("Fixing all imports from '%s' to '%s'...\n", sourceModule, targetModule)

	var filesFixed int

	err := filepath.Walk(projectDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info == nil {
			return nil
		}

		if info.IsDir() {
			switch info.Name() {
			case ".git", "logs", "swagger", "vendor", "node_modules", "tmp":
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(path, ".go") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		fmt.Printf("  Checking: %s\n", path)

		if sourceModule != "" &&
			!strings.Contains(string(content), sourceModule) {
			fmt.Printf("    Skip: source module not found\n")
			return nil
		}

		fset := token.NewFileSet()

		node, err := parser.ParseFile(fset, path, content, parser.ParseComments)
		if err != nil {
			return err
		}

		changed := false

		for _, imp := range node.Imports {
			oldPath := strings.Trim(imp.Path.Value, `"`)
			newPath := NormalizeImportPath(oldPath, sourceModule, targetModule)

			if newPath == oldPath {
				continue
			}

			imp.Path.Value = fmt.Sprintf(`"%s"`, newPath)
			changed = true

			fmt.Printf("    %s → %s\n", oldPath, newPath)
		}

		if !changed {
			return nil
		}

		var buf bytes.Buffer

		if err := format.Node(&buf, fset, node); err != nil {
			return err
		}

		if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
			return err
		}

		filesFixed++

		return nil
	})
	fmt.Printf("  Fixed %d files\n", filesFixed)

	return err
}

// GetModuleNameFromRepo lấy module name từ repo URL
func GetModuleNameFromRepo(repoURL string) string {
	repoURL = strings.TrimPrefix(repoURL, "https://")
	repoURL = strings.TrimPrefix(repoURL, "http://")
	repoURL = strings.TrimSuffix(repoURL, ".git")
	return repoURL
}

// GetCurrentModule lấy module name từ go.mod của project
func GetCurrentModule(projectDir string) (string, error) {
	goModPath := filepath.Join(projectDir, "go.mod")
	content, err := os.ReadFile(goModPath)
	if err != nil {
		return "", fmt.Errorf("failed to read go.mod: %w", err)
	}
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			moduleName := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			return moduleName, nil
		}
	}
	return "", fmt.Errorf("module directive not found in go.mod")
}

// NormalizeImportPath chuẩn hóa import path dựa trên source và target module
func NormalizeImportPath(oldPath, sourceModule, targetModule string) string {
	if oldPath == "" || targetModule == "" {
		return oldPath
	}

	// GIỮ NGUYÊN EXTERNAL PKG (chứa /pkg/)
	// Ví dụ: github.com/DVV-15324/witches-book/pkg/redis -> giữ nguyên
	if strings.Contains(oldPath, "/pkg/") {
		return oldPath
	}

	// GIỮ NGUYÊN CÁC THƯ VIỆN EXTERNAL KHÁC
	externalPrefixes := []string{
		"github.com/",
		"gitlab.com/",
		"golang.org/",
		"go.uber.org/",
		"google.golang.org/",
		"gopkg.in/",
	}

	// Kiểm tra nếu là external library (không phải sourceModule)
	isExternal := false
	for _, prefix := range externalPrefixes {
		if strings.HasPrefix(oldPath, prefix) {
			// Nếu là sourceModule (witches-book) thì KHÔNG skip
			if sourceModule != "" && strings.Contains(oldPath, sourceModule) {
				// Kiểm tra nếu có /internal/ thì vẫn sửa
				if strings.Contains(oldPath, "/internal/") {
					isExternal = false
					break
				}

				// Kiểm tra nếu có /cmd/ thì vẫn sửa
				if strings.Contains(oldPath, "/cmd/") {
					isExternal = false
					break
				}

				// Nếu là /pkg/ thì skip (đã xử lý ở trên)
				if strings.Contains(oldPath, "/pkg/") {
					isExternal = true
					break
				}
			}
			isExternal = true
			break
		}
	}
	if isExternal {
		return oldPath
	}

	// THAY THẾ SOURCE MODULE -> TARGET MODULE (cho internal code)
	if sourceModule != "" && strings.Contains(oldPath, sourceModule) {
		return strings.Replace(oldPath, sourceModule, targetModule, -1)
	}

	// XỬ LÝ IMPORT TƯƠNG ĐỐI (internal/, cmd/, pkg/)
	if !strings.HasPrefix(oldPath, targetModule) {
		if strings.HasPrefix(oldPath, "internal/") ||
			strings.HasPrefix(oldPath, "cmd/") ||
			strings.HasPrefix(oldPath, "pkg/") {
			return targetModule + "/" + oldPath
		}
	}

	return oldPath
}

func addGoDomainFromTemplates(
	project string,
	moduleName string,
	domainName string,
	sourceModule string,
	templateFiles map[string]string,
) error {
	domainName = strings.TrimSpace(domainName)
	domainName = strings.ReplaceAll(domainName, " ", "")
	domainName = strings.ToLower(domainName)

	domainNameCap := cases.Title(
		language.English,
	).String(domainName)

	domainNameCap = strings.ReplaceAll(
		domainNameCap,
		" ",
		"",
	)

	config := ModuleConfig{
		NameCap:     domainNameCap,
		Name:        domainName,
		ProjectName: moduleName,
	}

	targetModule, err := getCurrentModuleFunc(project)
	if err != nil {
		return fmt.Errorf("failed to get target module: %w", err)
	}

	fmt.Printf("Source module: %s\n", sourceModule)
	fmt.Printf("Target module: %s\n", targetModule)

	if len(templateFiles) == 0 {
		return fmt.Errorf(
			"no files found in internal/%s/ or internal/shared/domain/",
			domainName,
		)
	}

	if err := validateModuleStructureFunc(
		templateFiles,
		config,
	); err != nil {
		return fmt.Errorf("invalid module structure: %w", err)
	}

	fmt.Println("Validation passed")
	fmt.Println("Writing files to disk...")
	baseDir := filepath.Join(project, "internal", config.Name)
	const prefix = "internal/"
	sharedDomainDir := filepath.Join(project, "internal", "shared", "domain")
	if err := mkdirAllFunc(sharedDomainDir, 0755); err != nil {
		return fmt.Errorf("failed to create shared domain directory: %w", err)
	}
	for tmplPath, content := range templateFiles {
		var destPath string
		var relPath string
		var isSharedDomain bool
		var isMigration bool
		fmt.Printf("  Processing: %s\n", tmplPath)
		if strings.HasPrefix(tmplPath, "internal/shared/domain/") {
			isSharedDomain = true
			fileName := filepath.Base(tmplPath)
			relPath = filepath.Join("internal", "shared", "domain", fileName)
			destPath = filepath.Join(project, relPath)
		} else if strings.HasPrefix(tmplPath, prefix) {
			relPath = strings.TrimPrefix(tmplPath, prefix)
			if relPath == tmplPath {
				return fmt.Errorf("invalid template path: %s", tmplPath)
			}
			parts := strings.Split(relPath, "/")
			if len(parts) < 2 {
				return fmt.Errorf(
					"invalid path structure: %s",
					relPath,
				)
			}
			if parts[0] != domainName {
				return fmt.Errorf("template belongs to another domain: %s", tmplPath)
			}
			filePath := strings.Join(parts[1:], "/")
			if strings.HasPrefix(filePath, "migrate/migrations/") {
				isMigration = true
			}
			destPath = filepath.Join(baseDir, filePath)
		} else {
			continue
		}
		var buf strings.Builder
		if strings.HasSuffix(tmplPath, ".tmpl") {
			tmpl, err := template.New(filepath.Base(tmplPath)).Parse(content)
			if err != nil {
				return fmt.Errorf("parse template %s: %w", tmplPath, err)
			}

			if err := tmpl.Execute(&buf, config); err != nil {
				return fmt.Errorf("execute template %s: %w", tmplPath, err)
			}
		} else {
			buf.WriteString(content)
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		if err := writeFileFunc(destPath, []byte(buf.String()), 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", destPath, err)
		}

		if isSharedDomain {
			fmt.Printf("  Generated shared domain: %s\n", relPath)

		} else if isMigration {
			fmt.Printf("Generated migration: %s\n", filepath.Join("internal", domainName, strings.TrimPrefix(strings.TrimPrefix(relPath, domainName+"/"), "/")))
		} else {
			fmt.Printf("Generated: %s\n", filepath.Join(domainName, strings.TrimPrefix(relPath, domainName+"/")))
		}
	}

	fmt.Println("\nRewriting imports...")
	fmt.Println("\nAdding shared domain imports...")
	filesToUpdate := []string{
		filepath.Join(project, "internal", domainName, "model", "model.go"),
		filepath.Join(project, "internal", domainName, "repository", "repository.go"),
		filepath.Join(project, "internal", domainName, "usecase", "usecase.go"),
		filepath.Join(project, "internal", domainName, "handler", "handler.go"),
		filepath.Join(project, "internal", domainName, "module.go"),
	}

	for _, file := range filesToUpdate {

		if _, err := statFunc(file); os.IsNotExist(err) {
			fmt.Printf("File not found: %s\n", filepath.Base(file))
			continue
		}
	}

	fmt.Println("\nUpdating modules.go and routers.go...")
	modulesPath := filepath.Join(project, "cmd", "server", "routers", "modules.go")
	if _, err := statFunc(modulesPath); err == nil {
		if err := addModuleFieldFunc(modulesPath, config.Name, config.NameCap, moduleName); err != nil {
			fmt.Printf("Warning: failed to add module field: %v\n", err)
		} else {
			fmt.Println("Updated modules.go: added import and field")
		}
		if err := addModuleInitFunc(modulesPath, config.Name, config.NameCap); err != nil {
			fmt.Printf("Warning: failed to add module init: %v\n", err)
		} else {
			fmt.Println("Updated modules.go: added initialization")
		}
	} else {
		fmt.Printf("modules.go not found at: %s\n", modulesPath)
	}
	routersPath := filepath.Join(project, "cmd", "server", "routers", "routers.go")
	if _, err := os.Stat(routersPath); err == nil {
		if err := addRouteRegistrationFunc(routersPath, config.Name, config.NameCap); err != nil {
			fmt.Printf("Warning: failed to add route registration: %v\n", err)
		} else {
			fmt.Println("Updated routers.go: added route registration for", config.Name)
		}
	} else {
		fmt.Printf("routers.go not found at: %s\n", routersPath)
	}
	if err := updateKeyObjectFunc(project, config); err != nil {
		fmt.Printf("Warning: failed to update key_object.go: %v\n", err)
	} else {
		fmt.Println("Updated key_object.go")
	}
	fmt.Println("\nFixing imports in entire project...")
	if err := fixAllImportsFunc(project, sourceModule, targetModule); err != nil {
		fmt.Printf("Warning: failed to fix all imports: %v\n", err)
	} else {
		fmt.Println("Fixed all imports in project")
	}
	fmt.Printf("\nDomain '%s' generated successfully from external repo!\n", config.Name)
	fmt.Println("\nNext steps:")
	fmt.Printf("1. Check generated files in internal/%s/\n", domainName)
	fmt.Printf("2. Check migration files in internal/%s/migrate/migrations/\n", domainName)
	fmt.Println("3. Review module initialization in cmd/server/routers/modules.go")
	fmt.Println("4. Review routes in cmd/server/routers/routers.go")
	fmt.Println("5. Run 'go mod tidy' to clean up dependencies")
	return nil
}
func fetchTemplateFilesFromPath(sourcePath, domainName string) (map[string]string, error) {
	result := make(map[string]string)

	dirs := []string{
		filepath.Join(sourcePath, "internal", domainName),
		filepath.Join(sourcePath, "internal", "shared", "domain"),
	}

	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return nil, fmt.Errorf("stat directory %s: %w", dir, err)
		}

		err := filepath.WalkDir(dir, func(filePath string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.IsDir() {
				return nil
			}

			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("symlink is not supported: %s", filePath)
			}

			relPath, err := filepath.Rel(sourcePath, filePath)
			if err != nil {
				return err
			}

			content, err := os.ReadFile(filePath)
			if err != nil {
				return fmt.Errorf("read file %s: %w", filePath, err)
			}

			result[filepath.ToSlash(relPath)] = string(content)
			return nil
		})

		if err != nil {
			return nil, fmt.Errorf("walk directory %s: %w", dir, err)
		}
	}

	return result, nil
}
func GetModuleNameFromPath(sourcePath string) (string, error) {
	goModPath := filepath.Join(sourcePath, "go.mod")

	content, err := os.ReadFile(goModPath)
	if err != nil {
		return "", fmt.Errorf("read source go.mod: %w", err)
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "module ") {
			moduleName := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			moduleName = strings.Trim(moduleName, `"'`)

			if moduleName == "" {
				return "", fmt.Errorf("empty module name in %s", goModPath)
			}

			return moduleName, nil
		}
	}

	return "", fmt.Errorf("module declaration not found in %s", goModPath)
}
