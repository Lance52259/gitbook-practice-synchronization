package ai_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chnsz/gitbook-practice-synchronization/internal/ai"
	"github.com/chnsz/gitbook-practice-synchronization/internal/config"
	"github.com/chnsz/gitbook-practice-synchronization/internal/model"
)

func stringsReplace(s, old, new string) string {
	return strings.Replace(s, old, new, 1)
}

func TestExtractJSON(t *testing.T) {
	m, err := ai.ExtractJSON(`{"a": 1}`)
	if err != nil || int(m["a"].(float64)) != 1 {
		t.Fatalf("%v %v", m, err)
	}
	m, err = ai.ExtractJSON("```json\n{\"a\": 2}\n```")
	if err != nil || int(m["a"].(float64)) != 2 {
		t.Fatalf("%v %v", m, err)
	}
	// preamble + balanced object
	m, err = ai.ExtractJSON("Here is the result:\n{\"a\": 3, \"b\": \"x\"}\nThanks.")
	if err != nil || int(m["a"].(float64)) != 3 {
		t.Fatalf("preamble: %v %v", m, err)
	}
	// trailing comma repair
	m, err = ai.ExtractJSON(`{"a": 4, "files": [{"path": "x.md", "content": "hi",},],}`)
	if err != nil || int(m["a"].(float64)) != 4 {
		t.Fatalf("trailing comma: %v %v", m, err)
	}
	// smart quotes
	m, err = ai.ExtractJSON("{\u201ca\u201d: 5}")
	if err != nil || int(m["a"].(float64)) != 5 {
		t.Fatalf("smart quotes: %v %v", m, err)
	}
	if _, err := ai.ExtractJSON(""); err == nil {
		t.Fatal("expected empty error")
	}
	if _, err := ai.ExtractJSON("not json at all"); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestValidatePaths(t *testing.T) {
	err := ai.ValidatePaths([]model.DocFileChange{{Path: "docs/best-practices/x.md", Content: "hi", Action: "create"}}, []string{"docs/"})
	if err != nil {
		t.Fatal(err)
	}
	err = ai.ValidatePaths([]model.DocFileChange{{Path: "etc/passwd", Content: "x", Action: "create"}}, []string{"docs/"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestResolveTargetPath(t *testing.T) {
	s := &config.Settings{
		SkillID:   "best-practice-doc",
		CDocsRoot: "docs/zh-cn/best-practices",
		Mapping: config.MappingConfig{
			Defaults: config.MappingDefaults{
				TargetPathPattern: "docs/zh-cn/best-practices/{service}/{practice_slug}.md",
				SkillID:           "best-practice-doc",
				Template:          "best_practice_template.md",
			},
			ServiceAliases: map[string]string{"antiddos": "anti-ddos"},
		},
	}
	p := model.Practice{PracticeID: "examples/ecs/foo-bar", SourcePath: "examples/ecs/foo-bar"}
	path, skill, template := ai.ResolveTargetPath(s, p)
	if path != "docs/zh-cn/best-practices/ecs/foo_bar.md" || skill != "best-practice-doc" || template == "" {
		t.Fatalf("%s %s %s", path, skill, template)
	}
	p2 := model.Practice{PracticeID: "examples/antiddos/basic"}
	path2, _, _ := ai.ResolveTargetPath(s, p2)
	if path2 != "docs/zh-cn/best-practices/anti-ddos/basic.md" {
		t.Fatalf("antiddos path=%s", path2)
	}
}

func TestPackSourceContext(t *testing.T) {
	d := filepath.Join(t.TempDir(), "examples", "foo")
	_ = os.MkdirAll(d, 0o755)
	_ = os.WriteFile(filepath.Join(d, "README.md"), []byte("# Hello\n"), 0o644)
	_ = os.WriteFile(filepath.Join(d, "run.sh"), []byte("echo 1\n"), 0o644)
	text, err := ai.PackSourceContext(d, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(text, "file:README.md") || !contains(text, "file:run.sh") {
		t.Fatalf("%s", text)
	}
}

func TestCanonicalizePracticeBodiesNestedKafkaPath(t *testing.T) {
	in := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/dms/instance_configuration.md", Action: "create", Content: "# 部署配置\n"},
		{Path: "docs/en-us/best-practices/dms/instance-configuration.md", Action: "create", Content: "# Deploy Configuration\n"},
		{Path: "docs/zh-cn/SUMMARY.md", Action: "update", Content: "# Summary\n"},
	}
	got := ai.CanonicalizePracticeBodies(in, "dms", "kafka/instance_configuration")
	paths := map[string]string{}
	for _, f := range got {
		paths[f.Path] = f.Content
	}
	if paths["docs/zh-cn/best-practices/dms/kafka/instance_configuration.md"] == "" {
		t.Fatalf("zh body not canonicalized to nested KEEP path: %+v", got)
	}
	if paths["docs/en-us/best-practices/dms/kafka/instance_configuration.md"] == "" {
		t.Fatalf("en body not canonicalized to nested KEEP path: %+v", got)
	}
	if _, ok := paths["docs/zh-cn/best-practices/dms/instance_configuration.md"]; ok {
		t.Fatal("flat Path A zh path should be remapped away")
	}
	if paths["docs/zh-cn/SUMMARY.md"] == "" {
		t.Fatal("non-body files must be preserved")
	}
}

func TestCanonicalizePrepareLinksNested(t *testing.T) {
	in := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/dms/kafka/instance_configuration.md", Action: "create", Content: "参考[准备工作](../../introductions/prepare_before_deploy.md)\n"},
		{Path: "docs/en-us/best-practices/dms/kafka/instance_configuration.md", Action: "create", Content: "See [prep](../../introductions/prepare_before_deploy.md)\n"},
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Action: "create", Content: "参考[准备工作](../../introductions/prepare_before_deploy.md)\n"},
	}
	got := ai.CanonicalizePrepareLinks(in, "kafka/instance_configuration")
	if !contains(got[0].Content, "../../../introductions/prepare_before_deploy.md") {
		t.Fatalf("nested zh prepare link: %s", got[0].Content)
	}
	if !contains(got[1].Content, "../../../introductions/prepare_before_deploy.md") {
		t.Fatalf("nested en prepare link: %s", got[1].Content)
	}
	flat := ai.CanonicalizePrepareLinks(in[2:], "simple_instance")
	if !contains(flat[0].Content, "../../introductions/prepare_before_deploy.md") {
		t.Fatalf("service-level prepare link changed: %s", flat[0].Content)
	}
}

func TestValidatePracticeBodies(t *testing.T) {
	okZH := `# 部署基础实例

## 应用场景

本最佳实践将介绍如何使用Terraform自动化部署基础实例。

## 相关资源/数据源

本最佳实践涉及以下主要资源和数据源：

### 数据源

- [可用区](https://example)

### 资源

- [实例](https://example)

## 操作步骤

配置介绍参考[部署华为云资源前的准备工作](../../introductions/prepare_before_deploy.md)一文中的介绍。

### 3. 预设资源部署所需的入参（可选）

## 参考信息

- [ECS基础实例最佳实践源码参考](https://example)
`
	okEN := `# Deploy Basic Instance

## Application Scenario

This best practice will introduce how to use Terraform to deploy a basic instance.

## Related Resources/Data Sources

This best practice involves the following main resources and data sources:

### Data Sources

- [AZ](https://example)

### Resources

- [Instance](https://example)

## Operation Steps

Refer to the [Preparation Before Deploying Huawei Cloud Resources](../../introductions/prepare_before_deploy.md) document.

### 3. Preset Input Parameters Required for Resource Deployment (Optional)

## Reference Information

- [Best Practice Source Code Reference For ECS Basic Instance](https://example)
`
	files := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okEN},
	}
	if err := ai.ValidatePracticeBodies(files, "ecs", "simple_instance"); err != nil {
		t.Fatal(err)
	}

	badH2 := files
	badH2[1].Content = stringsReplace(okEN, "## Related Resources/Data Sources", "## Related Resources and Data Sources")
	if err := ai.ValidatePracticeBodies(badH2, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected renamed H2 to fail")
	}

	badLead := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/anti-ddos/basic.md", Content: `# 部署基础防护

## 应用场景

本最佳实践将介绍如何使用Terraform自动化部署基础防护。

## 相关资源/数据源

本最佳实践涉及以下主要资源和数据源：

### 资源

- [EIP](https://example)

## 操作步骤

配置介绍参考[部署华为云资源前的准备工作](../../introductions/prepare_before_deploy.md)一文中的介绍。

### 3. 预设资源部署所需的入参（可选）

## 参考信息

- [Anti-DDoS基础防护最佳实践源码参考](https://example)
`},
		{Path: "docs/en-us/best-practices/anti-ddos/basic.md", Content: `# Deploy Basic Protection

## Application Scenario

This best practice will introduce how to use Terraform to deploy basic protection.

## Related Resources/Data Sources

This best practice involves the following main resources:

### Resources

- [EIP](https://example)

## Operation Steps

Refer to the [Preparation Before Deploying Huawei Cloud Resources](../../introductions/prepare_before_deploy.md) document.

### 3. Preset Input Parameters Required for Resource Deployment (Optional)

## Reference Information

- [Best Practice Source Code Reference For Anti-DDoS Basic Protection](https://example)
`},
	}
	if err := ai.ValidatePracticeBodies(badLead, "anti-ddos", "basic"); err == nil {
		t.Fatal("expected resources-only lead-in mismatch to fail")
	}

	nested := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/dms/kafka/instance_configuration.md", Content: stringsReplace(okZH, "../../introductions/prepare_before_deploy.md", "../../../introductions/prepare_before_deploy.md")},
		{Path: "docs/en-us/best-practices/dms/kafka/instance_configuration.md", Content: stringsReplace(okEN, "../../introductions/prepare_before_deploy.md", "../../../introductions/prepare_before_deploy.md")},
	}
	if err := ai.ValidatePracticeBodies(nested, "dms", "kafka/instance_configuration"); err != nil {
		t.Fatal(err)
	}
	nested[0].Content = okZH
	if err := ai.ValidatePracticeBodies(nested, "dms", "kafka/instance_configuration"); err == nil {
		t.Fatal("expected nested prepare path depth to fail")
	}

	dehZH := `# 部署查询资源配额

## 应用场景

本最佳实践将介绍如何使用Terraform自动化查询资源配额。

## 相关资源/数据源

本最佳实践涉及以下主要数据源：

### 数据源

- [配额](https://example)

## 操作步骤

配置介绍参考[部署华为云资源前的准备工作](../../introductions/prepare_before_deploy.md)一文中的介绍。

### 3. 预设资源部署所需的入参（可选）

## 参考信息

- [DEH查询资源配额最佳实践源码参考](https://example)
`
	dehEN := `# Deploy Query Resource Quota

## Application Scenario

This best practice will introduce how to use Terraform to query resource quotas.

## Related Resources/Data Sources

This best practice involves the following main data source:

### Data Sources

- [Quotas](https://example)

## Operation Steps

Refer to the [Preparation Before Deploying Huawei Cloud Resources](../../introductions/prepare_before_deploy.md) document.

### 3. Preset Input Parameters Required for Resource Deployment (Optional)

## Reference Information

- [Best Practice Source Code Reference For DEH Query Resource Quota](https://example)
`
	deh := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/deh/query_resource_quota.md", Content: dehZH},
		{Path: "docs/en-us/best-practices/deh/query_resource_quota.md", Content: dehEN},
	}
	if err := ai.ValidatePracticeBodies(deh, "deh", "query_resource_quota"); err != nil {
		t.Fatalf("singular live DEH lead-in should pass: %v", err)
	}

	badSteps := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: stringsReplace(okEN, "## Operation Steps", "## Implementation Steps")},
	}
	if err := ai.ValidatePracticeBodies(badSteps, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected Implementation Steps to fail")
	}

	badTFVars := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: stringsReplace(okZH, "预设资源部署所需的入参（可选）", "预设资源部署所需的入参")},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okEN},
	}
	if err := ai.ValidatePracticeBodies(badTFVars, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected missing tfvars optional marker to fail")
	}

	dupVar := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okZH + "\n```hcl\nvariable \"name\" {}\nvariable \"name\" {}\n```\n"},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okEN},
	}
	if err := ai.ValidatePracticeBodies(dupVar, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected duplicate variable declaration to fail")
	}

	badAnchor := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: stringsReplace(okEN, "Best Practice Source Code Reference For ECS Basic Instance", "Best Practice Source Code Reference For Deploy Basic Instance")},
	}
	if err := ai.ValidatePracticeBodies(badAnchor, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected Deploy in English source anchor to fail")
	}
}

func TestResolveTargetPathNestedDMSKafka(t *testing.T) {
	s := &config.Settings{
		SkillID:   "best-practice-doc",
		CDocsRoot: "docs/zh-cn/best-practices",
		Mapping: config.MappingConfig{
			Defaults: config.MappingDefaults{
				TargetPathPattern: "docs/zh-cn/best-practices/{service}/{practice_slug}.md",
				SkillID:           "best-practice-doc",
				Template:          "best_practice_template.md",
			},
		},
	}
	p := model.Practice{PracticeID: "examples/dms/kafka/instance-configuration"}
	path, _, _ := ai.ResolveTargetPath(s, p)
	if path != "docs/zh-cn/best-practices/dms/kafka/instance_configuration.md" {
		t.Fatalf("path=%s", path)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()))
}
