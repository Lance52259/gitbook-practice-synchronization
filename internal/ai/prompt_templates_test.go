package ai_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chnsz/gitbook-practice-synchronization/internal/ai"
	"github.com/chnsz/gitbook-practice-synchronization/internal/model"
)

func TestBuildMessagesRequiresEnglishBodyTemplate(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "best_practice_template.md"), []byte("# zh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &ai.PromptTemplates{TemplatesDir: dir}
	_, err := p.BuildMessages(ai.BuildMessagesInput{
		Skill:        &ai.Skill{Title: "best-practice-doc", Body: "skill"},
		Practice:     model.Practice{PracticeID: "examples/ecs/basic"},
		TargetPath:   "docs/zh-cn/best-practices/ecs/simple_instance.md",
		TemplateName: "best_practice_template.md",
		DocsRoot:     "docs/zh-cn/best-practices",
	})
	if err == nil {
		t.Fatal("expected missing English body template to fail")
	}
}
