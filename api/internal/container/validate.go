package container

import "regexp"

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)

// ValidateCreate validates client-writable fields against the selected template.
func ValidateCreate(in CreateInput, tpl Template) (CreateParams, error) {
	fields := map[string]string{}
	if in.TemplateID == "" {
		fields["template_id"] = "template wajib dipilih"
	}
	if !namePattern.MatchString(in.Name) {
		fields["name"] = "nama 3-40 karakter, lowercase, angka, atau tanda hubung"
	}

	cpu := tpl.DefaultCPUMillis
	if in.CPUMillis != nil {
		cpu = *in.CPUMillis
	}
	if cpu < 250 || cpu > 2000 {
		fields["cpu_millis"] = "cpu_millis harus 250 sampai 2000"
	}

	memory := tpl.DefaultMemoryMB
	if in.MemoryMB != nil {
		memory = *in.MemoryMB
	}
	if memory < 128 || memory > 2048 {
		fields["memory_mb"] = "memory_mb harus 128 sampai 2048"
	}

	if len(fields) > 0 {
		return CreateParams{}, &ValidationError{Fields: fields}
	}
	return CreateParams{Name: in.Name, CPUMillis: cpu, MemoryMB: memory}, nil
}
