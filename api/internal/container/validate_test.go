package container

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func intPtr(v int) *int { return &v }

func TestValidateCreateName(t *testing.T) {
	tpl := Template{ID: "nginx", DefaultCPUMillis: 250, DefaultMemoryMB: 128}

	for _, name := range []string{"abc", "web-saya", strings.Repeat("a", 40)} {
		params, err := ValidateCreate(CreateInput{Name: name, TemplateID: "nginx"}, tpl)
		if err != nil {
			t.Fatalf("name %q rejected: %v", name, err)
		}
		if params.Name != name {
			t.Fatalf("name = %q, want %q", params.Name, name)
		}
	}

	for _, name := range []string{"", "ab", strings.Repeat("a", 41), "Web", "-web", "web-", "web_saya", "web saya"} {
		_, err := ValidateCreate(CreateInput{Name: name, TemplateID: "nginx"}, tpl)
		var ve *ValidationError
		if err == nil || !asValidation(err, &ve) || ve.Fields["name"] == "" {
			t.Fatalf("name %q: expected name validation error, got %v", name, err)
		}
	}
}

func TestValidateCreateTemplateAndResources(t *testing.T) {
	tpl := Template{ID: "nginx", DefaultCPUMillis: 500, DefaultMemoryMB: 256}

	params, err := ValidateCreate(CreateInput{Name: "web", TemplateID: "nginx"}, tpl)
	if err != nil {
		t.Fatal(err)
	}
	if params.CPUMillis != 500 || params.MemoryMB != 256 {
		t.Fatalf("defaults = %+v", params)
	}

	_, err = ValidateCreate(CreateInput{Name: "web", TemplateID: ""}, tpl)
	var ve *ValidationError
	if err == nil || !asValidation(err, &ve) || ve.Fields["template_id"] == "" {
		t.Fatalf("empty template: got %v", err)
	}

	for _, cpu := range []int{250, 2000} {
		if _, err := ValidateCreate(CreateInput{Name: "web", TemplateID: "nginx", CPUMillis: intPtr(cpu)}, tpl); err != nil {
			t.Fatalf("cpu %d rejected: %v", cpu, err)
		}
	}
	for _, cpu := range []int{249, 2001} {
		_, err := ValidateCreate(CreateInput{Name: "web", TemplateID: "nginx", CPUMillis: intPtr(cpu)}, tpl)
		var ve *ValidationError
		if err == nil || !asValidation(err, &ve) || ve.Fields["cpu_millis"] == "" {
			t.Fatalf("cpu %d: expected cpu_millis error, got %v", cpu, err)
		}
	}

	for _, mem := range []int{128, 2048} {
		if _, err := ValidateCreate(CreateInput{Name: "web", TemplateID: "nginx", MemoryMB: intPtr(mem)}, tpl); err != nil {
			t.Fatalf("memory %d rejected: %v", mem, err)
		}
	}
	for _, mem := range []int{127, 2049} {
		_, err := ValidateCreate(CreateInput{Name: "web", TemplateID: "nginx", MemoryMB: intPtr(mem)}, tpl)
		var ve *ValidationError
		if err == nil || !asValidation(err, &ve) || ve.Fields["memory_mb"] == "" {
			t.Fatalf("memory %d: expected memory_mb error, got %v", mem, err)
		}
	}
}

func TestDeploymentAccessURL(t *testing.T) {
	id := uuid.New()
	d := Deployment{ID: id, ContainerPort: intPtr(80), HostPort: intPtr(18080)}
	got := d.AccessURL("localhost")
	if got == nil || *got != "http://localhost:18080" {
		t.Fatalf("access_url = %v", got)
	}

	noPort := d
	noPort.ContainerPort = nil
	if got := noPort.AccessURL("localhost"); got != nil {
		t.Fatalf("expected nil without container port, got %q", *got)
	}

	zeroPort := d
	zeroPort.HostPort = intPtr(0)
	if got := zeroPort.AccessURL("localhost"); got != nil {
		t.Fatalf("expected nil with zero host port, got %q", *got)
	}

	noHost := d
	noHost.HostPort = nil
	if got := noHost.AccessURL("localhost"); got != nil {
		t.Fatalf("expected nil without host port, got %q", *got)
	}
}

func asValidation(err error, target **ValidationError) bool {
	ve, ok := err.(*ValidationError)
	if !ok {
		return false
	}
	*target = ve
	return true
}
