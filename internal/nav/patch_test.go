package nav_test

import (
	"strings"
	"testing"

	"github.com/chnsz/gitbook-practice-synchronization/internal/nav"
)

const sampleSUMMARY = `# Summary

* [产品介绍](introductions/)
  * [Terraform简介](introductions/terraform_introduction.md)
* [最佳实践](best-practices/)
  * [简介](best-practices/README.md)
  * [Anti-DDoS](best-practices/anti-ddos/)
    * [简介](best-practices/anti-ddos/index.md)
    * [部署基础防护](best-practices/anti-ddos/basic.md)
  * [AOM](best-practices/aom/)
    * [简介](best-practices/aom/index.md)
    * [部署AOM告警动作回调](best-practices/aom/action_callback.md)
* [贡献](contribute.md)
`

const sampleEnSUMMARY = `# Summary

* [Product Introduction](introductions/)
* [Best Practices](best-practices/)
  * [Introduction](best-practices/README.md)
  * [Anti-DDoS](best-practices/anti-ddos/)
    * [Introduction](best-practices/anti-ddos/index.md)
    * [Deploy Basic Protection](best-practices/anti-ddos/basic.md)
  * [AOM](best-practices/aom/)
    * [Introduction](best-practices/aom/index.md)
    * [Deploy AOM Alarm Action Callback](best-practices/aom/action_callback.md)
`

func TestPatchSUMMARYExistingService(t *testing.T) {
	got, err := nav.PatchSUMMARY(sampleSUMMARY, "aom", "AOM", "prevent_elb_alarm_storm", "部署AOM防止ELB告警风暴", nav.ZhCN.IntroLabel)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "best-practices/aom/prevent_elb_alarm_storm.md") {
		t.Fatalf("missing practice:\n%s", got)
	}
	if !strings.Contains(got, "best-practices/anti-ddos/basic.md") || !strings.Contains(got, "* [贡献]") {
		t.Fatalf("destroyed existing entries:\n%s", got)
	}
}

func TestPatchSUMMARYNewService(t *testing.T) {
	got, err := nav.PatchSUMMARY(sampleEnSUMMARY, "aad", "AAD", "black_white_lists", "Deploy Black/White Lists", nav.EnUS.IntroLabel)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "  * [AAD](best-practices/aad/)") || !strings.Contains(got, "[Introduction](best-practices/aad/index.md)") {
		t.Fatalf("missing service:\n%s", got)
	}
	aad := strings.Index(got, "best-practices/aad/")
	anti := strings.Index(got, "best-practices/anti-ddos/")
	if aad < 0 || anti < 0 || aad > anti {
		t.Fatalf("service order wrong:\n%s", got)
	}
}

func TestPatchServiceIndex(t *testing.T) {
	base := `# Introduction

## Best Practices List

This section contains the following best practices:

* [Deploy Basic Protection](basic.md) - Basic.
* [Deploy LTS Configuration](lts_config.md) - LTS.

## Reference Materials
`
	got, err := nav.PatchServiceIndex(base, "default_protection_policy", "Deploy Default Protection Policy", "Default policy", nav.EnUS)
	if err != nil {
		t.Fatal(err)
	}
	basic := strings.Index(got, "(basic.md)")
	def := strings.Index(got, "(default_protection_policy.md)")
	lts := strings.Index(got, "(lts_config.md)")
	if basic < 0 || def < 0 || lts < 0 || !(basic < def && def < lts) {
		t.Fatalf("order:\n%s", got)
	}
}

// Filename order would put redis_all_sessions_kill before redis_background_*; title order must be Account → Background → Instance.
func TestPatchSUMMARYByEnglishTitleNotFilename(t *testing.T) {
	base := `# Summary

* [Best Practices](best-practices/)
  * [Introduction](best-practices/README.md)
  * [DCS](best-practices/dcs/)
    * [Introduction](best-practices/dcs/index.md)
    * [Deploy Redis Account](best-practices/dcs/redis_account.md)
    * [Deploy Redis Instance All Sessions Kill](best-practices/dcs/redis_all_sessions_kill.md)
`
	got, err := nav.PatchSUMMARY(base, "dcs", "DCS", "redis_background_task_delete", "Deploy Redis Background Task Delete", nav.EnUS.IntroLabel)
	if err != nil {
		t.Fatal(err)
	}
	account := strings.Index(got, "redis_account.md")
	bg := strings.Index(got, "redis_background_task_delete.md")
	inst := strings.Index(got, "redis_all_sessions_kill.md")
	if account < 0 || bg < 0 || inst < 0 || !(account < bg && bg < inst) {
		t.Fatalf("want Account < Background < Instance by English title:\n%s", got)
	}
	intro := strings.Index(got, "best-practices/dcs/index.md")
	if intro < 0 || !(intro < account) {
		t.Fatalf("Introduction must stay above practices:\n%s", got)
	}
}

// Title sort must never move Introduction / index.md below Deploy* practices (PR #209).
func TestPatchSUMMARYKeepsIntroductionFirst(t *testing.T) {
	base := `# Summary

* [Best Practices](best-practices/)
  * [Introduction](best-practices/README.md)
  * [DCS](best-practices/dcs/)
    * [Introduction](best-practices/dcs/index.md)
    * [Deploy Redis Account Management](best-practices/dcs/redis_account.md)
    * [Deploy Redis Instance All Sessions Kill](best-practices/dcs/redis_all_sessions_kill.md)
    * [Deploy Single-Node Redis Instance](best-practices/dcs/redis_single_instance.md)
`
	got, err := nav.PatchSUMMARY(base, "dcs", "DCS", "redis_background_task_delete", "Deploy Redis Background Task Delete", nav.EnUS.IntroLabel)
	if err != nil {
		t.Fatal(err)
	}
	svc := strings.Index(got, "  * [DCS](best-practices/dcs/)")
	intro := strings.Index(got, "[Introduction](best-practices/dcs/index.md)")
	firstPractice := strings.Index(got, "redis_account.md")
	if svc < 0 || intro < 0 || firstPractice < 0 || !(svc < intro && intro < firstPractice) {
		t.Fatalf("want DCS → Introduction → practices:\n%s", got)
	}
	if strings.Count(got, "best-practices/dcs/index.md") != 1 {
		t.Fatalf("Introduction duplicated:\n%s", got)
	}
}

func TestPatchSUMMARYFollowOrderForZH(t *testing.T) {
	enOrder := []string{"redis_account.md", "redis_background_task_delete.md", "redis_all_sessions_kill.md"}
	zhBase := `# Summary

* [最佳实践](best-practices/)
  * [简介](best-practices/README.md)
  * [DCS](best-practices/dcs/)
    * [简介](best-practices/dcs/index.md)
    * [部署 Redis 账号](best-practices/dcs/redis_account.md)
    * [部署 Redis 实例杀掉所有会话](best-practices/dcs/redis_all_sessions_kill.md)
`
	got, err := nav.PatchSUMMARYFollowOrder(zhBase, "dcs", "DCS", "redis_background_task_delete", "部署 Redis 后台任务删除", nav.ZhCN.IntroLabel, enOrder)
	if err != nil {
		t.Fatal(err)
	}
	account := strings.Index(got, "redis_account.md")
	bg := strings.Index(got, "redis_background_task_delete.md")
	inst := strings.Index(got, "redis_all_sessions_kill.md")
	if account < 0 || bg < 0 || inst < 0 || !(account < bg && bg < inst) {
		t.Fatalf("ZH must follow EN file order, not Chinese title sort:\n%s", got)
	}
}

func TestPatchServiceIndexByEnglishTitle(t *testing.T) {
	base := `# Introduction

## Best Practices List

This section contains the following best practices:

* [Deploy Redis Account](redis_account.md) - Account.
* [Deploy Redis Instance All Sessions Kill](redis_all_sessions_kill.md) - Kill sessions.

`
	got, err := nav.PatchServiceIndex(base, "redis_background_task_delete", "Deploy Redis Background Task Delete", "Background", nav.EnUS)
	if err != nil {
		t.Fatal(err)
	}
	account := strings.Index(got, "(redis_account.md)")
	bg := strings.Index(got, "(redis_background_task_delete.md)")
	inst := strings.Index(got, "(redis_all_sessions_kill.md)")
	if account < 0 || bg < 0 || inst < 0 || !(account < bg && bg < inst) {
		t.Fatalf("want Account < Background < Instance:\n%s", got)
	}
}

func TestPatchServiceIndexAcceptsSingularBestPracticeList(t *testing.T) {
	base := `# Introduction

## Best Practice List

This section contains the following best practices:

* [Deploy Alarm Template](alarm_template.md) - Alarm template.
* [Deploy Dashboard](dashboard.md) - Dashboard.

## Reference Materials
`
	got, err := nav.PatchServiceIndex(base, "resource_group", "Deploy Resource Group", "Resource group", nav.EnUS)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got, "## Best Practice") != 1 {
		t.Fatalf("must keep the existing singular heading and not append a second list:\n%s", got)
	}
	if !strings.Contains(got, "## Best Practice List") {
		t.Fatalf("existing heading rewritten:\n%s", got)
	}
	if !strings.Contains(got, "(resource_group.md)") {
		t.Fatalf("missing inserted practice:\n%s", got)
	}
	files := nav.PracticeFilesFromIndex(got, nav.EnUS)
	if len(files) != 3 {
		t.Fatalf("PracticeFilesFromIndex=%v", files)
	}
}

func TestPatchServiceIndexPreservesH3Groups(t *testing.T) {
	base := `# Introduction

## Best Practices List

This section contains the following best practices:

### Kafka Best Practices

* [Deploy Kafka Instance Configuration](kafka/instance_configuration.md) - Kafka config.
* [Deploy Kafka Topic Message Produce](kafka/topic_message_produce.md) - Kafka topic.

### RocketMQ Best Practices

* [Deploy RocketMQ Basic Instance](rocketmq/basic_instance.md) - RocketMQ.

## Reference Materials
`
	got, err := nav.PatchServiceIndex(base, "kafka/replicate_instance_data", "Deploy Kafka Instance Data Replication", "Kafka replication", nav.EnUS)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "### Kafka Best Practices") || !strings.Contains(got, "### RocketMQ Best Practices") {
		t.Fatalf("H3 grouping lost:\n%s", got)
	}
	kafkaH3 := strings.Index(got, "### Kafka Best Practices")
	kafkaNew := strings.Index(got, "(kafka/replicate_instance_data.md)")
	rocketH3 := strings.Index(got, "### RocketMQ Best Practices")
	rocket := strings.Index(got, "(rocketmq/basic_instance.md)")
	if kafkaH3 < 0 || kafkaNew < 0 || rocketH3 < 0 || rocket < 0 || !(kafkaH3 < kafkaNew && kafkaNew < rocketH3 && rocketH3 < rocket) {
		t.Fatalf("new Kafka practice should stay inside the Kafka group:\n%s", got)
	}
}

func TestPatchServiceIndexFollowOrderPreservesH3Groups(t *testing.T) {
	enOrder := []string{
		"kafka/instance_configuration.md",
		"kafka/replicate_instance_data.md",
		"kafka/topic_message_produce.md",
		"rocketmq/basic_instance.md",
	}
	zhBase := `# 简介

## 最佳实践列表

本章节包含以下最佳实践：

### Kafka最佳实践

* [部署Kafka实例配置](kafka/instance_configuration.md) - Kafka配置。
* [部署Kafka主题消息生产](kafka/topic_message_produce.md) - Kafka主题。

### RocketMQ最佳实践

* [部署RocketMQ基础实例](rocketmq/basic_instance.md) - RocketMQ。

## 参考资料
`
	got, err := nav.PatchServiceIndexFollowOrder(zhBase, "kafka/replicate_instance_data", "部署Kafka实例数据复制", "Kafka复制", nav.ZhCN, enOrder)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "### Kafka最佳实践") || !strings.Contains(got, "### RocketMQ最佳实践") {
		t.Fatalf("ZH H3 grouping lost:\n%s", got)
	}
	cfg := strings.Index(got, "(kafka/instance_configuration.md)")
	repl := strings.Index(got, "(kafka/replicate_instance_data.md)")
	topic := strings.Index(got, "(kafka/topic_message_produce.md)")
	rocketH3 := strings.Index(got, "### RocketMQ最佳实践")
	if cfg < 0 || repl < 0 || topic < 0 || rocketH3 < 0 || !(cfg < repl && repl < topic && topic < rocketH3) {
		t.Fatalf("ZH Kafka group must follow EN file order and keep RocketMQ heading:\n%s", got)
	}
}

func TestPatchBestPracticesREADME(t *testing.T) {
	base := `# Center

## Documentation Navigation

### [Anti-DDoS Best Practices](anti-ddos/index.md)

Anti-DDoS.

### [AOM Best Practices](aom/index.md)

AOM.

## Other
`
	got, err := nav.PatchBestPracticesREADME(base, "aad", "AAD Best Practices", "AAD intro.", nav.EnUS)
	if err != nil {
		t.Fatal(err)
	}
	aad := strings.Index(got, "(aad/index.md)")
	anti := strings.Index(got, "(anti-ddos/index.md)")
	if aad < 0 || anti < 0 || aad > anti {
		t.Fatalf("nav order:\n%s", got)
	}
	if !strings.Contains(got, "## Other") {
		t.Fatalf("lost suffix:\n%s", got)
	}
}

func TestPatchBestPracticesREADMERefreshesExisting(t *testing.T) {
	base := `# Center

## Documentation Navigation

### [Advanced Anti-DDoS (AAD) Best Practices](aad/index.md)

Advanced Anti-DDoS (AAD) is a professional DDoS protection service provided by Huawei Cloud.

### [Anti-DDoS Best Practices](anti-ddos/index.md)

Anti-DDoS.
`
	full := "Advanced Anti-DDoS (AAD) is a professional DDoS protection service provided by Huawei Cloud. It is designed to protect Internet servers."
	got, err := nav.PatchBestPracticesREADME(base, "aad", "Advanced Anti-DDoS (AAD) Best Practices", full, nav.EnUS)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "It is designed to protect") {
		t.Fatalf("should refresh blurb:\n%s", got)
	}
	if strings.Count(got, "(aad/index.md)") != 1 {
		t.Fatalf("duplicate aad block:\n%s", got)
	}
}

func TestIsDestructiveUpdate(t *testing.T) {
	if !nav.IsDestructiveUpdate(sampleSUMMARY, "# 目录\n\n* [AAD](best-practices/aad/)\n") {
		t.Fatal("expected destructive")
	}
	patched, _ := nav.PatchSUMMARY(sampleSUMMARY, "aad", "AAD", "black_white_lists", "部署黑白名单防护", nav.ZhCN.IntroLabel)
	if nav.IsDestructiveUpdate(sampleSUMMARY, patched) {
		t.Fatal("surgical patch should not be destructive")
	}
}
