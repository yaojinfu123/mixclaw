package sandbox

import (
	"log"
	"strings"

	"github.com/mixclaw/sandbox/pkg/config"
)

// LanguageTemplate 语言执行模板，定义了特定语言的执行配置。
//
// 用途：
//   - 指定语言对应的 Docker 镜像
//   - 定义代码文件的扩展名
//   - 配置代码执行命令
//   - 配置依赖包安装命令
//
// 使用场景：当用户请求执行特定语言的代码时，系统会根据语言类型
// 查找对应的模板，然后按照模板配置创建容器和执行命令。
type LanguageTemplate struct {
	Language      string   // 语言名称（如 "python", "javascript"）
	Image         string   // Docker 镜像名称
	FileExtension string   // 代码文件扩展名（如 ".py", ".js"）
	RunCommand    []string // 执行命令（如 ["python", "/workspace/code.py"]）
	InstallCmd    string   // 包安装命令前缀（如 "pip install"）
}

// TemplateManager 语言模板管理器，负责管理和查询语言执行模板。
//
// 职责：
//   - 初始化和维护语言模板列表
//   - 根据语言类型查找对应的执行模板
//   - 列出所有支持的语言
//
// 并发安全：模板在初始化后只读，可安全并发访问。
type TemplateManager struct {
	cfg       *config.Config               // 全局配置
	templates map[string]*LanguageTemplate // 语言模板映射（按语言名称索引）
}

// NewTemplateManager 创建语言模板管理器实例。
//
// 参数说明：
//   - cfg: 全局配置，包含 Docker 镜像配置
//
// 返回值：模板管理器实例。
//
// 初始化流程：
//  1. 创建空的模板映射
//  2. 调用 initTemplates 初始化所有语言模板
func NewTemplateManager(cfg *config.Config) *TemplateManager {
	tm := &TemplateManager{
		cfg:       cfg,
		templates: make(map[string]*LanguageTemplate),
	}
	tm.initTemplates()
	return tm
}

// initTemplates 初始化所有支持的语言模板。
//
// 支持的语言：
//   - Python: 使用 pip 安装依赖
//   - JavaScript/Node.js: 使用 npm 安装依赖
//   - Go: 使用 go get 安装依赖
//   - Java: 编译后运行
//   - Bash: Shell 脚本
//   - Rust: 编译后运行
//   - C++: 编译后运行
//   - Ruby: 使用 gem 安装依赖
//
// 注意：语言别名（如 "nodejs" -> "javascript"）共享同一个模板。
func (tm *TemplateManager) initTemplates() {

	// Python 模板
	tm.templates["python"] = &LanguageTemplate{
		Language:      "python",
		Image:         tm.getImage("python"),
		FileExtension: ".py",
		RunCommand:    []string{"python", "/workspace/code.py"},
		InstallCmd:    "pip install",
	}

	// JavaScript 模板
	tm.templates["javascript"] = &LanguageTemplate{
		Language:      "javascript",
		Image:         tm.getImage("nodejs"),
		FileExtension: ".js",
		RunCommand:    []string{"node", "/workspace/code.js"},
		InstallCmd:    "npm install",
	}

	// 别名：nodejs -> javascript
	tm.templates["nodejs"] = tm.templates["javascript"]

	// Go 模板
	tm.templates["go"] = &LanguageTemplate{
		Language:      "go",
		Image:         tm.getImage("golang"),
		FileExtension: ".go",
		RunCommand:    []string{"go", "run", "/workspace/code.go"},
		InstallCmd:    "go get",
	}

	// 别名：golang -> go
	tm.templates["golang"] = tm.templates["go"]

	// Java 模板
	tm.templates["java"] = &LanguageTemplate{
		Language:      "java",
		Image:         tm.getImage("java"),
		FileExtension: ".java",
		RunCommand:    []string{"bash", "-c", "javac /workspace/code.java && java -cp /workspace code"},
		InstallCmd:    "",
	}

	// Bash 模板
	tm.templates["bash"] = &LanguageTemplate{
		Language:      "bash",
		Image:         tm.getImage("bash"),
		FileExtension: ".sh",
		RunCommand:    []string{"bash", "/workspace/code.sh"},
		InstallCmd:    "",
	}

	// Rust 模板
	tm.templates["rust"] = &LanguageTemplate{
		Language:      "rust",
		Image:         tm.getImage("rust"),
		FileExtension: ".rs",
		RunCommand:    []string{"bash", "-c", "rustc /workspace/code.rs -o /workspace/code && /workspace/code"},
		InstallCmd:    "cargo install",
	}

	// C++ 模板
	tm.templates["cpp"] = &LanguageTemplate{
		Language:      "cpp",
		Image:         tm.getImage("cpp"),
		FileExtension: ".cpp",
		RunCommand:    []string{"bash", "-c", "g++ /workspace/code.cpp -o /workspace/code && /workspace/code"},
		InstallCmd:    "",
	}

	// Ruby 模板
	tm.templates["ruby"] = &LanguageTemplate{
		Language:      "ruby",
		Image:         tm.getImage("ruby"),
		FileExtension: ".rb",
		RunCommand:    []string{"ruby", "/workspace/code.rb"},
		InstallCmd:    "gem install",
	}

	log.Println("[TemplateManager] 语言模板初始化完成")
}

// getImage 获取语言对应的 Docker 镜像名称。
//
// 参数说明：
//   - language: 语言类型
//
// 返回值：Docker 镜像名称。
//
// 查找顺序：
//  1. 从配置文件的 Docker.Images 中查找
//  2. 如果未找到或为空，使用 bash 镜像作为默认值
func (tm *TemplateManager) getImage(language string) string {
	if image, ok := tm.cfg.Docker.Images[language]; ok && image != "" {
		return image
	}
	return tm.cfg.Docker.Images["bash"]
}

// GetTemplate 根据语言类型获取执行模板。
//
// 参数说明：
//   - language: 语言类型（不区分大小写）
//
// 返回值：
//   - *LanguageTemplate: 语言模板
//   - bool: 是否存在
//
// 使用示例：
//
//	tmpl, ok := tm.GetTemplate("python")
//	if ok {
//	    fmt.Println(tmpl.RunCommand)
//	}
func (tm *TemplateManager) GetTemplate(language string) (*LanguageTemplate, bool) {
	tmpl, ok := tm.templates[strings.ToLower(language)]
	return tmpl, ok
}

// ListLanguages 获取所有支持的语言列表。
//
// 返回值：语言名称列表。
//
// 用途：供前端展示或 API 文档使用。
func (tm *TemplateManager) ListLanguages() []string {
	languages := make([]string, 0, len(tm.templates))
	for lang := range tm.templates {
		languages = append(languages, lang)
	}
	return languages
}
