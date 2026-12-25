package ai

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chnsz/gitbook-practice-synchronization/internal/model"
)

var (
	prepareLinkRe     = regexp.MustCompile(`\((?:\.\./)+introductions/prepare_before_deploy\.md\)`)
	variableDeclRe    = regexp.MustCompile(`variable\s+"([^"]+)"`)
	hclBlockRe        = regexp.MustCompile("(?s)```hcl\\n(.*?)```")
	hclRegionArgRe    = regexp.MustCompile(`(?m)^\s*region\s*=`)
	hclResourceDataRe = regexp.MustCompile(`(?m)^\s*(resource|data)\s+"`)
	mdLinkTextRe      = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	dataSourceTypeRe  = regexp.MustCompile(`(?i)(?:data\.)?huaweicloud_[a-z0-9_]+`)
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
	if err := validateOnePracticeBody(zhBody, true, slug, service); err != nil {
		return fmt.Errorf("%s: %w", zhPath, err)
	}
	if err := validateOnePracticeBody(enBody, false, slug, service); err != nil {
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

func validateOnePracticeBody(content string, chinese bool, slug, service string) error {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	h1 := firstMarkdownH1(content)
	if chinese {
		if !strings.HasPrefix(h1, "部署") {
			return fmt.Errorf("H1 must start with 部署, got %q", h1)
		}
		if strings.HasSuffix(h1, "最佳实践") {
			return fmt.Errorf("H1 must not end with 最佳实践, got %q", h1)
		}
	} else if !strings.HasPrefix(h1, "Deploy") {
		return fmt.Errorf("H1 must start with Deploy, got %q", h1)
	}
	if err := validateScenarioLeadIn(content, chinese); err != nil {
		return err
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
	if err := validateDataSourcePrefixes(section, chinese); err != nil {
		return err
	}
	if err := validateRegionComments(content, chinese); err != nil {
		return err
	}
	return validateSourceAnchor(content, chinese, h1, service)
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
			if !strings.Contains(lower, "main data sources") {
				return fmt.Errorf("data-source-only lead-in must mention main data sources")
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

func validateSourceAnchor(content string, chinese bool, h1, service string) error {
	if chinese {
		found := false
		for _, m := range mdLinkTextRe.FindAllStringSubmatch(content, -1) {
			text := strings.TrimSpace(m[1])
			if !strings.Contains(text, "最佳实践源码参考") {
				continue
			}
			found = true
			if !anchorHasServiceName(text, service) {
				return fmt.Errorf("Chinese source anchor must include the service name")
			}
		}
		if !found {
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
	object := strings.TrimSpace(strings.TrimPrefix(h1, "Deploy "))
	if object == "" {
		object = strings.TrimSpace(strings.TrimPrefix(h1, "Deploy"))
	}
	for _, m := range mdLinkTextRe.FindAllStringSubmatch(content, -1) {
		text := strings.TrimSpace(m[1])
		const prefix = "Best Practice Source Code Reference For "
		if !strings.HasPrefix(text, prefix) {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(text, prefix))
		if object != "" && strings.EqualFold(rest, object) {
			return fmt.Errorf("English source anchor must include the service name")
		}
		if object != "" && strings.HasSuffix(strings.ToLower(object), strings.ToLower(rest)) && !strings.EqualFold(rest, object) {
			return fmt.Errorf("English source anchor must include the service name")
		}
		if !anchorHasServiceName(rest, service) {
			return fmt.Errorf("English source anchor must include the service name")
		}
	}
	return nil
}

func anchorHasServiceName(anchor, service string) bool {
	lower := strings.ToLower(anchor)
	for _, tok := range serviceNameTokens(service) {
		if tok != "" && strings.Contains(lower, strings.ToLower(tok)) {
			return true
		}
	}
	return false
}

func serviceNameTokens(service string) []string {
	service = strings.TrimSpace(strings.ToLower(service))
	if service == "" {
		return nil
	}
	tokens := []string{
		service,
		strings.ReplaceAll(service, "-", ""),
		strings.ReplaceAll(service, "-", " "),
	}
	aliases := map[string][]string{
		"anti-ddos":       {"anti-ddos", "antiddos"},
		"apig":            {"apig", "api gateway", "api网关"},
		"aad":             {"aad", "advanced anti-ddos", "ddos高防"},
		"cbh":             {"cbh", "cloud bastion host", "云堡垒机"},
		"cceautopilot":    {"cce autopilot", "cceautopilot", "autopilot"},
		"eg":              {"eg", "eventgrid", "event grid", "事件网格"},
		"fgs":             {"fgs", "functiongraph", "函数工作流"},
		"identity-center": {"identity center", "identity-center", "身份中心"},
		"sfs-turbo":       {"sfs turbo", "sfs-turbo", "sfsturbo"},
		"servicestage":    {"servicestage"},
		"workspace":       {"workspace", "云桌面"},
		"organizations":   {"organizations"},
		"dataarts":        {"dataarts"},
		"modelarts":       {"modelarts"},
		"secmaster":       {"secmaster"},
		"dms":             {"dms"},
	}
	if extra, ok := aliases[service]; ok {
		tokens = append(tokens, extra...)
	}
	return tokens
}

func validateScenarioLeadIn(content string, chinese bool) error {
	if chinese {
		if !strings.Contains(content, "本最佳实践将介绍如何使用Terraform") {
			return fmt.Errorf("Application Scenario must start the practice paragraph with 本最佳实践将介绍如何使用Terraform")
		}
		return nil
	}
	if !strings.Contains(content, "This best practice will introduce how to use Terraform") {
		return fmt.Errorf("Application Scenario must start the practice paragraph with This best practice will introduce how to use Terraform")
	}
	return nil
}

func validateDataSourcePrefixes(section string, chinese bool) error {
	heading := "### Data Sources"
	if chinese {
		heading = "### 数据源"
	}
	block, ok := markdownSubSection(section, heading)
	if !ok {
		return nil
	}
	for _, line := range strings.Split(block, "\n") {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "- [") && !strings.HasPrefix(trim, "* [") {
			continue
		}
		for _, m := range mdLinkTextRe.FindAllStringSubmatch(trim, -1) {
			label := m[1]
			if !dataSourceTypeRe.MatchString(label) {
				continue
			}
			if !strings.Contains(strings.ToLower(label), "data.huaweicloud_") {
				return fmt.Errorf("data source display name must include data. prefix, got %q", label)
			}
		}
	}
	return nil
}

func validateRegionComments(content string, chinese bool) error {
	const zhFull = "region参数缺省时默认继承当前provider块中所指定的region"
	const enFull = "inherits the region specified in the current provider block"
	for _, m := range hclBlockRe.FindAllStringSubmatch(content, -1) {
		block := m[1]
		if !hclResourceDataRe.MatchString(block) {
			continue
		}
		if hclRegionArgRe.MatchString(block) {
			continue
		}
		if chinese {
			if !strings.Contains(block, zhFull) {
				return fmt.Errorf("HCL without region must use the full region inheritance comment")
			}
			continue
		}
		lower := strings.ToLower(block)
		if strings.Contains(lower, "defaults to the region specified") ||
			strings.Contains(lower, "defaults to inheriting") ||
			strings.Contains(lower, "inherits the region from") {
			return fmt.Errorf("HCL without region must use the full region inheritance comment")
		}
		if !strings.Contains(block, enFull) {
			return fmt.Errorf("HCL without region must use the full region inheritance comment")
		}
	}
	return nil
}

func markdownSubSection(section, heading string) (string, bool) {
	lines := strings.Split(section, "\n")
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
		trim := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trim, "## ") || strings.HasPrefix(trim, "### ") {
			end = i
			break
		}
	}
	return strings.Join(lines[start:end], "\n"), true
}

// ValidateCreatedCategoryIndexes checks newly created bilingual category pages.
// Updated live indexes are left unchanged.
func ValidateCreatedCategoryIndexes(files []model.DocFileChange) error {
	for _, f := range files {
		path := filepath.ToSlash(f.Path)
		if filepath.Base(path) != "index.md" || !strings.Contains(path, "/best-practices/") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(f.Action), "create") {
			continue
		}
		chinese := strings.Contains(path, "/zh-cn/")
		if err := validateOneCategoryIndex(f.Content, chinese); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func validateOneCategoryIndex(content string, chinese bool) error {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if chinese {
		if err := requireHeading(content, "# 简介"); err != nil {
			return err
		}
		if err := requireSectionParagraphs(content, "## 什么是", 2); err != nil {
			return err
		}
		if err := requireExactSectionParagraphs(content, "## 最佳实践简述", 2); err != nil {
			return err
		}
		if !strings.Contains(content, "本章节包含以下最佳实践：") {
			return fmt.Errorf("missing index list lead-in 本章节包含以下最佳实践：")
		}
		if err := requireIndexListItems(content); err != nil {
			return err
		}
		if !strings.Contains(content, "Terraform官方文档") {
			return fmt.Errorf("index reference materials must include Terraform官方文档")
		}
		if strings.Contains(content, "华为云Provider文档") {
			return fmt.Errorf("index must not use Provider documentation as a reference")
		}
		return nil
	}
	if err := requireHeading(content, "# Introduction"); err != nil {
		return err
	}
	if err := requireSectionParagraphs(content, "## What is", 2); err != nil {
		return err
	}
	if err := requireExactSectionParagraphs(content, "## Best Practices Overview", 2); err != nil {
		return err
	}
	if !sectionHasHeading(content, "## Best Practices List") {
		return fmt.Errorf("missing required H2 ## Best Practices List")
	}
	if !sectionHasHeading(content, "## Best Practices Overview") {
		return fmt.Errorf("missing required H2 ## Best Practices Overview")
	}
	if !sectionHasHeading(content, "## Reference Materials") {
		return fmt.Errorf("missing required H2 ## Reference Materials")
	}
	if !strings.Contains(content, "This section contains the following best practices:") {
		return fmt.Errorf("missing index list lead-in This section contains the following best practices:")
	}
	if err := requireIndexListItems(content); err != nil {
		return err
	}
	if !strings.Contains(content, "Terraform Official Documentation") {
		return fmt.Errorf("index reference materials must include Terraform Official Documentation")
	}
	if strings.Contains(content, "Huawei Cloud Provider Documentation") {
		return fmt.Errorf("index must not use Provider documentation as a reference")
	}
	return nil
}

func requireHeading(content, heading string) error {
	for _, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) == heading {
			return nil
		}
	}
	return fmt.Errorf("missing required heading %s", heading)
}

func requireSectionParagraphs(content, headingPrefix string, min int) error {
	section, heading, ok := markdownSectionByPrefix(content, headingPrefix)
	if !ok {
		return fmt.Errorf("missing required H2 starting with %s", headingPrefix)
	}
	if n := countParagraphs(section); n < min {
		return fmt.Errorf("%s must contain at least %d paragraphs, got %d", heading, min, n)
	}
	return nil
}

func requireExactSectionParagraphs(content, heading string, min int) error {
	section, ok := markdownSection(content, heading)
	if !ok {
		return fmt.Errorf("missing required H2 %s", heading)
	}
	if n := countParagraphs(section); n < min {
		return fmt.Errorf("%s must contain at least %d paragraphs, got %d", heading, min, n)
	}
	return nil
}

func markdownSectionByPrefix(content, headingPrefix string) (string, string, bool) {
	lines := strings.Split(content, "\n")
	start := -1
	heading := ""
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, headingPrefix) {
			start = i + 1
			heading = trim
			break
		}
	}
	if start < 0 {
		return "", "", false
	}
	end := len(lines)
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "## ") {
			end = i
			break
		}
	}
	return strings.Join(lines[start:end], "\n"), heading, true
}

func countParagraphs(section string) int {
	n := 0
	for _, part := range strings.Split(section, "\n\n") {
		if strings.TrimSpace(part) != "" {
			n++
		}
	}
	return n
}

func requireIndexListItems(content string) error {
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "* [") && strings.Contains(trim, "](") && strings.Contains(trim, ".md)") && strings.Contains(trim, " - ") {
			return nil
		}
	}
	return fmt.Errorf("index list items must use '* [H1](file.md) - description'")
}
