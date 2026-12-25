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

- [可用区（data.huaweicloud_availability_zones）](https://example)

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

- [AZ (data.huaweicloud_availability_zones)](https://example)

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

	nestedZH := stringsReplace(okZH, "../../introductions/prepare_before_deploy.md", "../../../introductions/prepare_before_deploy.md")
	nestedZH = stringsReplace(nestedZH, "ECS基础实例最佳实践源码参考", "DMS Kafka实例配置最佳实践源码参考")
	nestedEN := stringsReplace(okEN, "../../introductions/prepare_before_deploy.md", "../../../introductions/prepare_before_deploy.md")
	nestedEN = stringsReplace(nestedEN, "Best Practice Source Code Reference For ECS Basic Instance", "Best Practice Source Code Reference For DMS Kafka Instance Configuration")
	nested := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/dms/kafka/instance_configuration.md", Content: nestedZH},
		{Path: "docs/en-us/best-practices/dms/kafka/instance_configuration.md", Content: nestedEN},
	}
	if err := ai.ValidatePracticeBodies(nested, "dms", "kafka/instance_configuration"); err != nil {
		t.Fatal(err)
	}
	nested[0].Content = stringsReplace(nestedZH, "../../../introductions/prepare_before_deploy.md", "../../introductions/prepare_before_deploy.md")
	if err := ai.ValidatePracticeBodies(nested, "dms", "kafka/instance_configuration"); err == nil {
		t.Fatal("expected nested prepare path depth to fail")
	}

	dehZH := `# 部署查询资源配额

## 应用场景

本最佳实践将介绍如何使用Terraform自动化查询资源配额。

## 相关资源/数据源

本最佳实践涉及以下主要数据源：

### 数据源

- [配额（data.huaweicloud_deh_quotas）](https://example)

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

This best practice involves the following main data sources:

### Data Sources

- [Quotas (data.huaweicloud_deh_quotas)](https://example)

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
		t.Fatalf("plural DEH lead-in should pass: %v", err)
	}

	singularDEH := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/deh/query_resource_quota.md", Content: dehZH},
		{Path: "docs/en-us/best-practices/deh/query_resource_quota.md", Content: stringsReplace(dehEN, "main data sources", "main data source")},
	}
	if err := ai.ValidatePracticeBodies(singularDEH, "deh", "query_resource_quota"); err == nil {
		t.Fatal("expected singular main data source lead-in to fail")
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

	missingServiceAnchor := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/deh/query_resource_quota.md", Content: dehZH},
		{Path: "docs/en-us/best-practices/deh/query_resource_quota.md", Content: stringsReplace(dehEN, "Best Practice Source Code Reference For DEH Query Resource Quota", "Best Practice Source Code Reference For Query Resource Quota")},
	}
	if err := ai.ValidatePracticeBodies(missingServiceAnchor, "deh", "query_resource_quota"); err == nil {
		t.Fatal("expected English source anchor without service name to fail")
	}

	missingDataPrefix := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: stringsReplace(okZH, "data.huaweicloud_availability_zones", "huaweicloud_availability_zones")},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okEN},
	}
	if err := ai.ValidatePracticeBodies(missingDataPrefix, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected data source display name without data. prefix to fail")
	}

	badScene := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: stringsReplace(okZH, "本最佳实践将介绍如何使用Terraform", "本实践将介绍如何使用Terraform")},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okEN},
	}
	if err := ai.ValidatePracticeBodies(badScene, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected Application Scenario lead-in mismatch to fail")
	}

	badH1Suffix := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: stringsReplace(okZH, "# 部署基础实例", "# 部署基础实例最佳实践")},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okEN},
	}
	if err := ai.ValidatePracticeBodies(badH1Suffix, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected Chinese H1 ending with 最佳实践 to fail")
	}

	shortRegionZH := okZH + "\n```hcl\n# 在指定region下创建实例\nresource \"huaweicloud_compute_instance\" \"test\" {\n  name = var.name\n}\n```\n"
	shortRegion := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: shortRegionZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okEN},
	}
	if err := ai.ValidatePracticeBodies(shortRegion, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected short region comment to fail")
	}

	mixedRegionEN := okEN + "\n```hcl\n# Get availability zones in the specified region (if the region parameter is omitted, it inherits the region specified in the current provider block)\ndata \"huaweicloud_availability_zones\" \"test\" {}\n```\n```hcl\n# Create instance in the specified region (defaults to the region specified in the current provider block when region parameter is omitted)\nresource \"huaweicloud_compute_instance\" \"test\" {\n  name = var.name\n}\n```\n"
	mixedRegion := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: mixedRegionEN},
	}
	if err := ai.ValidatePracticeBodies(mixedRegion, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected mixed English region comments to fail")
	}

	defaultsInheritingEN := okEN + "\n```hcl\n# Create instance in the specified region (when the region parameter is omitted, it defaults to inheriting the region specified in the current provider block)\nresource \"huaweicloud_compute_instance\" \"test\" {\n  name = var.name\n}\n```\n"
	defaultsInheriting := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: defaultsInheritingEN},
	}
	if err := ai.ValidatePracticeBodies(defaultsInheriting, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected defaults-to-inheriting region comment to fail")
	}

	shortInheritEN := okEN + "\n```hcl\n# Create instance in the specified region (inherits the region from the current provider block when the region parameter is omitted)\nresource \"huaweicloud_compute_instance\" \"test\" {\n  name = var.name\n}\n```\n"
	shortInherit := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: shortInheritEN},
	}
	if err := ai.ValidatePracticeBodies(shortInherit, "ecs", "simple_instance"); err == nil {
		t.Fatal("expected shortened inherits-the-region-from comment to fail")
	}

	okRegionEN := okEN + "\n```hcl\n# Create instance in the specified region (if the region parameter is omitted, it inherits the region specified in the current provider block)\nresource \"huaweicloud_compute_instance\" \"test\" {\n  name = var.name\n}\n```\n"
	okRegionZH := okZH + "\n```hcl\n# 在指定region（region参数缺省时默认继承当前provider块中所指定的region）下创建实例\nresource \"huaweicloud_compute_instance\" \"test\" {\n  name = var.name\n}\n```\n"
	okRegion := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ecs/simple_instance.md", Content: okRegionZH},
		{Path: "docs/en-us/best-practices/ecs/simple_instance.md", Content: okRegionEN},
	}
	if err := ai.ValidatePracticeBodies(okRegion, "ecs", "simple_instance"); err != nil {
		t.Fatalf("canonical region comments should pass: %v", err)
	}

	kafkaZH := stringsReplace(okZH, "../../introductions/prepare_before_deploy.md", "../../../introductions/prepare_before_deploy.md")
	kafkaZH = stringsReplace(kafkaZH, "# 部署基础实例", "# 部署Kafka实例配置")
	kafkaZH = stringsReplace(kafkaZH, "ECS基础实例最佳实践源码参考", "实例配置最佳实践源码参考")
	kafkaEN := stringsReplace(okEN, "../../introductions/prepare_before_deploy.md", "../../../introductions/prepare_before_deploy.md")
	kafkaEN = stringsReplace(kafkaEN, "# Deploy Basic Instance", "# Deploy Kafka Instance Configuration")
	kafkaEN = stringsReplace(kafkaEN, "Best Practice Source Code Reference For ECS Basic Instance", "Best Practice Source Code Reference For Instance Configuration")
	kafkaMissing := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/dms/kafka/instance_configuration.md", Content: kafkaZH},
		{Path: "docs/en-us/best-practices/dms/kafka/instance_configuration.md", Content: kafkaEN},
	}
	if err := ai.ValidatePracticeBodies(kafkaMissing, "dms", "kafka/instance_configuration"); err == nil {
		t.Fatal("expected Kafka source anchors without DMS/Kafka service name to fail")
	}

	kafkaOKZH := stringsReplace(kafkaZH, "实例配置最佳实践源码参考", "DMS Kafka实例配置最佳实践源码参考")
	kafkaOKEN := stringsReplace(kafkaEN, "Best Practice Source Code Reference For Instance Configuration", "Best Practice Source Code Reference For DMS Kafka Instance Configuration")
	kafkaOK := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/dms/kafka/instance_configuration.md", Content: kafkaOKZH},
		{Path: "docs/en-us/best-practices/dms/kafka/instance_configuration.md", Content: kafkaOKEN},
	}
	if err := ai.ValidatePracticeBodies(kafkaOK, "dms", "kafka/instance_configuration"); err != nil {
		t.Fatalf("Kafka anchors with DMS service name should pass: %v", err)
	}
}

func TestValidateCreatedCategoryIndexes(t *testing.T) {
	okZH := `# 简介

## 什么是Anti-DDoS（Anti-DDoS）

Anti-DDoS是华为云提供的分布式拒绝服务攻击防护服务，能够有效防护针对公网IP的DDoS攻击。

Anti-DDoS服务支持多种攻击类型的防护，包括SYN Flood、UDP Flood等常见类型。

## 最佳实践简述

本章节提供了使用Terraform自动化部署和管理华为云Anti-DDoS的最佳实践示例，帮助您了解如何利用Infrastructure as Code（IaC）的方式高效地管理云上的Anti-DDoS防护资源。

通过本章节的最佳实践，您可以学习到主要的Anti-DDoS防护资源的部署流程，这些最佳实践将帮助您快速上手Anti-DDoS的自动化部署，并为后续的Anti-DDoS管理和运维工作奠定坚实基础。

## 最佳实践列表

本章节包含以下最佳实践：

* [部署基础防护](basic.md) - 介绍如何使用Terraform自动化部署基础防护，包括弹性公网IP和防护配置。

## 参考资料

- [华为云Anti-DDoS产品文档](https://support.huaweicloud.com/antiddos/index.html)
- [Terraform官方文档](https://www.terraform.io/docs/index.html)
`
	okEN := `# Introduction

## What is Anti-DDoS

Anti-DDoS is a distributed denial-of-service attack protection service provided by Huawei Cloud.

Anti-DDoS supports protection against multiple attack types, including SYN Flood and UDP Flood.

## Best Practices Overview

This section provides best practice examples for using Terraform to automatically deploy and manage Huawei Cloud Anti-DDoS, helping you understand how to efficiently manage cloud Anti-DDoS protection resources using Infrastructure as Code (IaC).

Through the best practices in this section, you can learn the main deployment processes for Anti-DDoS protection resources. These best practices will help you quickly get started with automated Anti-DDoS deployment and lay a solid foundation for subsequent Anti-DDoS management and operation work.

## Best Practices List

This section contains the following best practices:

* [Deploy Basic Protection](basic.md) - Introduces how to use Terraform to automatically deploy Anti-DDoS Basic Protection, including Elastic IP and protection configuration.

## Reference Materials

- [Huawei Cloud Anti-DDoS Product Documentation](https://support.huaweicloud.com/antiddos/index.html)
- [Terraform Official Documentation](https://www.terraform.io/docs/index.html)
`
	ok := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/anti-ddos/index.md", Action: "create", Content: okZH},
		{Path: "docs/en-us/best-practices/anti-ddos/index.md", Action: "create", Content: okEN},
	}
	if err := ai.ValidateCreatedCategoryIndexes(ok); err != nil {
		t.Fatal(err)
	}

	updated := []model.DocFileChange{
		{Path: "docs/en-us/best-practices/ces/index.md", Action: "update", Content: "# Introduction\n"},
	}
	if err := ai.ValidateCreatedCategoryIndexes(updated); err != nil {
		t.Fatalf("updated indexes should skip create-time checks: %v", err)
	}

	thin := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/aad/index.md", Action: "create", Content: okZH},
		{Path: "docs/en-us/best-practices/aad/index.md", Action: "create", Content: `# Introduction

## What is Advanced Anti-DDoS (AAD)

Advanced Anti-DDoS (AAD) is a professional DDoS protection service.

## Best Practices Overview

This section provides best practices for deploying AAD instances using Terraform.

## Best Practices List

- [Deploy AAD Black and White Lists](black_white_lists.md)

## Reference Materials

- [Huawei Cloud AAD Product Documentation](https://support.huaweicloud.com/aad/index.html)
- [Huawei Cloud Provider Documentation](https://registry.terraform.io/providers/huaweicloud/huaweicloud/latest/docs)
`},
	}
	if err := ai.ValidateCreatedCategoryIndexes(thin); err == nil {
		t.Fatal("expected thin English index create to fail")
	}

	aliasHeading := []model.DocFileChange{
		{Path: "docs/zh-cn/best-practices/ces/index.md", Action: "create", Content: okZH},
		{Path: "docs/en-us/best-practices/ces/index.md", Action: "create", Content: stringsReplace(okEN, "## Best Practices List", "## Best Practice List")},
	}
	if err := ai.ValidateCreatedCategoryIndexes(aliasHeading); err == nil {
		t.Fatal("expected created English index with Best Practice List to fail")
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
