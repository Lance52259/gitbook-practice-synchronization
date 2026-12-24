package ai

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chnsz/gitbook-practice-synchronization/internal/model"
)

var (
	prepareLinkRe  = regexp.MustCompile(`\((?:\.\./)+introductions/prepare_before_deploy\.md\)`)
	variableDeclRe = regexp.MustCompile(`variable\s+"([^"]+)"`)
)

// PrepareRelPath returns the relative link from a practice body to prepare_before_deploy.md.
// Service-level docs use ../../; each extra nested directory adds one more ../.
func PrepareRelPath(slug string) string {
	slug = strings.Trim(strings.TrimSuffix(strings.TrimSpace(slug), ".md"), "/")
	depth := 2 + strings.Count(slug, "/")
	return strings.Repeat("../", depth) + "introductions/prepare_before_deploy.md"
}

// CanonicalizePrepareLinks rewrites prepare_before_deploy.md links in practice bodies
// to the depth required by the practice slug.
func CanonicalizePrepareLinks(files []model.DocFileChange, slug string) []model.DocFileChange {
	if len(files) == 0 {
		return files
	}
	want := "(" + PrepareRelPath(slug) + ")"
	out := make([]model.DocFileChange, len(files))
	for i, f := range files {
		cp := f
		path := filepath.ToSlash(f.Path)
		if isPracticeBodyPath(path) {
			cp.Content = prepareLinkRe.ReplaceAllString(f.Content, want)
		}
		out[i] = cp
	}
	return out
}

// ValidatePracticeBodies checks generated bilingual practice bodies against Skill structure rules.
func ValidatePracticeBodies(files []model.DocFileChange, service, slug string) error {
	service = strings.TrimSpace(service)
	slug = strings.TrimSuffix(strings.TrimSpace(slug), ".md")
	if service == "" || slug == "" {
		return fmt.Errorf("service and slug required")
	}
	zhPath := filepath.ToSlash(filepath.Join("docs/zh-cn/best-practices", service, slug+".md"))
	enPath := filepath.ToSlash(filepath.Join("docs/en-us/best-practices", service, slug+".md"))
	zhBody, enBody := "", ""
	for _, f := range files {
		switch filepath.ToSlash(f.Path) {
		case zhPath:
			zhBody = f.Content
		case enPath:
			enBody = f.Content
		}
	}
	if strings.TrimSpace(zhBody) == "" {
		return fmt.Errorf("missing Chinese practice body %s", zhPath)
	}
	if strings.TrimSpace(enBody) == "" {
		return fmt.Errorf("missing English practice body %s", enPath)
	}
	if err := validateOnePracticeBody(zhBody, true, slug); err != nil {
		return fmt.Errorf("%s: %w", zhPath, err)
	}
	if err := validateOnePracticeBody(enBody, false, slug); err != nil {
		return fmt.Errorf("%s: %w", enPath, err)
	}
	return nil
}

func isPracticeBodyPath(path string) bool {
	if !strings.Contains(path, "/best-practices/") || !strings.HasSuffix(path, ".md") {
		return false
	}
	base := filepath.Base(path)
	return base != "index.md" && base != "README.md"
}

func validateOnePracticeBody(content string, chinese bool, slug string) error {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	h1 := firstMarkdownH1(content)
	if chinese {
		if !strings.HasPrefix(h1, "部署") {
			return fmt.Errorf("H1 must start with 部署, got %q", h1)
		}
	} else if !strings.HasPrefix(h1, "Deploy") {
		return fmt.Errorf("H1 must start with Deploy, got %q", h1)
	}

	wantH2 := "## Related Resources/Data Sources"
	sectionNames := []string{"### Data Sources", "### Resources"}
	forbidden := []string{
		"## Related Resources",
		"## Related Data Sources",
		"## Related Resources and Data Sources",
	}
	if chinese {
		wantH2 = "## 相关资源/数据源"
		sectionNames = []string{"### 数据源", "### 资源"}
		forbidden = []string{"## 相关资源", "## 相关数据源"}
	}
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		for _, bad := range forbidden {
			if trim == bad {
				return fmt.Errorf("resource section H2 must stay %s, got %s", wantH2, bad)
			}
		}
	}
	section, ok := markdownSection(content, wantH2)
	if !ok {
		return fmt.Errorf("missing required H2 %s", wantH2)
	}
	hasDS := sectionHasHeading(section, sectionNames[0])
	hasRes := sectionHasHeading(section, sectionNames[1])
	if !hasDS && !hasRes {
		return fmt.Errorf("resource section must include at least one of %s / %s", sectionNames[0], sectionNames[1])
	}
	if err := validateLeadIn(section, chinese, hasRes, hasDS); err != nil {
		return err
	}
	wantPrepare := PrepareRelPath(slug)
	if !strings.Contains(content, wantPrepare) {
		return fmt.Errorf("prepare link must use %s", wantPrepare)
	}
	if err := validateRequiredSections(content, chinese); err != nil {
		return err
	}
	if err := validateTFVarsTitle(content, chinese); err != nil {
		return err
	}
	if err := validateUniqueVariables(content); err != nil {
		return err
	}
	return validateSourceAnchor(content, chinese)
}

func validateLeadIn(section string, chinese, hasRes, hasDS bool) error {
	switch {
	case hasRes && hasDS:
		if chinese && !strings.Contains(section, "资源和数据源") {
			return fmt.Errorf("lead-in must mention 资源和数据源 when both exist")
		}
		if !chinese && !strings.Contains(strings.ToLower(section), "resources and data sources") {
			return fmt.Errorf("lead-in must mention resources and data sources when both exist")
		}
	case hasRes:
		if chinese {
			if strings.Contains(section, "资源和数据源") {
				return fmt.Errorf("resources-only lead-in must not mention 资源和数据源")
			}
			if !strings.Contains(section, "主要资源") {
				return fmt.Errorf("resources-only lead-in must mention 主要资源")
			}
		} else {
			lower := strings.ToLower(section)
			if strings.Contains(lower, "resources and data sources") {
				return fmt.Errorf("resources-only lead-in must not mention resources and data sources")
			}
			if !strings.Contains(lower, "main resources") {
				return fmt.Errorf("resources-only lead-in must mention main resources")
			}
		}
	case hasDS:
		if chinese {
			if strings.Contains(section, "资源和数据源") {
				return fmt.Errorf("data-source-only lead-in must not mention 资源和数据源")
			}
			if !strings.Contains(section, "主要数据源") {
				return fmt.Errorf("data-source-only lead-in must mention 主要数据源")
			}
		} else {
			lower := strings.ToLower(section)
			if strings.Contains(lower, "resources and data sources") {
				return fmt.Errorf("data-source-only lead-in must not mention resources and data sources")
			}
			if !strings.Contains(lower, "main data source") {
				return fmt.Errorf("data-source-only lead-in must mention main data source(s)")
			}
		}
	}
	return nil
}

func firstMarkdownH1(content string) string {
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trim, "# "))
		}
	}
	return ""
}

func markdownSection(content, heading string) (string, bool) {
	lines := strings.Split(content, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == heading {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return "", false
	}
	end := len(lines)
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "## ") {
			end = i
			break
		}
	}
	return strings.Join(lines[start:end], "\n"), true
}

func sectionHasHeading(section, heading string) bool {
	for _, line := range strings.Split(section, "\n") {
		if strings.TrimSpace(line) == heading {
			return true
		}
	}
	return false
}

func validateRequiredSections(content string, chinese bool) error {
	required := []string{"## Application Scenario", "## Operation Steps", "## Reference Information"}
	forbidden := []string{"## Implementation Steps"}
	if chinese {
		required = []string{"## 应用场景", "## 操作步骤", "## 参考信息"}
		forbidden = nil
	}
	for _, heading := range forbidden {
		if sectionHasHeading(content, heading) {
			return fmt.Errorf("English steps heading must be ## Operation Steps, got %s", heading)
		}
	}
	for _, heading := range required {
		if !sectionHasHeading(content, heading) {
			return fmt.Errorf("missing required H2 %s", heading)
		}
	}
	return nil
}

func validateTFVarsTitle(content string, chinese bool) error {
	want := "Preset Input Parameters Required for Resource Deployment (Optional)"
	if chinese {
		want = "预设资源部署所需的入参（可选）"
	}
	if !strings.Contains(content, want) {
		return fmt.Errorf("tfvars step title must contain %s", want)
	}
	return nil
}

func validateUniqueVariables(content string) error {
	counts := map[string]int{}
	for _, m := range variableDeclRe.FindAllStringSubmatch(content, -1) {
		counts[m[1]]++
		if counts[m[1]] > 1 {
			return fmt.Errorf("variable %q declared more than once", m[1])
		}
	}
	return nil
}

func validateSourceAnchor(content string, chinese bool) error {
	if chinese {
		if !strings.Contains(content, "最佳实践源码参考") {
			return fmt.Errorf("Chinese source anchor must contain 最佳实践源码参考")
		}
		return nil
	}
	if strings.Contains(content, "Best Practice Source Code Reference For Deploy") {
		return fmt.Errorf("English source anchor must not include Deploy")
	}
	if !strings.Contains(content, "Best Practice Source Code Reference For ") {
		return fmt.Errorf("English source anchor must be Best Practice Source Code Reference For {ServiceName} {PracticeObject}")
	}
	return nil
}
