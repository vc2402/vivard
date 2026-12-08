package vue

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/vc2402/vivard/gen"
)

func (cg *ClientGenerator) generateEnumV3(outDir string, e *gen.Enum) error {
	templ, err := template.New("ENUM-V3").
		Funcs(cg.getEnumFuncMap(e)).
		Parse(vue3EnumLookupTemplate)
	if err != nil {
		return fmt.Errorf("while parsing template for Enum '%s': %v", e.Name, err)
	}
	parts := map[string]*bytes.Buffer{}
	for _, part := range []string{"V3-HEADER", "V3-SCRIPT", "V3-HTML"} {
		buffer := &bytes.Buffer{}
		err = templ.ExecuteTemplate(buffer, part, e)
		if err != nil {
			return fmt.Errorf("while executing template %s for Enum '%s': %v", part, e.Name, err)
		}
		parts[part] = buffer
	}
	p := filepath.Join(outDir, e.Features.String(featureVueKind, fVKLookupComponentPath))
	f, err := os.Create(p)
	if err != nil {
		return fmt.Errorf("while opening file for LookupComponent for %s: %v", e.Name, err)
	}
	defer f.Close()
	return writeVue3SFC(f, parts["V3-HEADER"].String(), parts["V3-SCRIPT"].String(), parts["V3-HTML"].String(), "")
}

const vue3EnumLookupTemplate = `
{{define "V3-HEADER"}}
import { type {{TypeName .}}{{range .Fields}}, {{.Name}}{{end}} } from '{{TypesFilePath .}}';
{{end}}

{{define "V3-SCRIPT"}}
type Value = {{TypeName .}} | {{TypeName .}}[] | null;

const model = defineModel<Value>({ default: null });

withDefaults(
  defineProps<{
    hint?: string;
    label?: string;
    readonly?: boolean;
    disabled?: boolean;
    multiple?: boolean;
    errorMessages?: string | string[];
  }>(),
  {
    hint: undefined,
    label: undefined,
    readonly: false,
    disabled: false,
    multiple: false,
    errorMessages: () => [],
  },
);

const emit = defineEmits<{
  change: [value: Value];
}>();

const items = [{{range .Fields}}
  { title: "{{FieldLabel .}}", value: {{.Name}} },{{end}}
];
{{end}}

{{define "V3-HTML"}}
<template>
  <div class="d-flex flex-row">
    <v-select
      v-model="model"
      :hint="hint"
      :items="items"
      :readonly="readonly"
      :disabled="disabled"
      :label="label"
      :error-messages="errorMessages"
      :return-object="false"
      :multiple="multiple"
      :chips="multiple"
      :closable-chips="multiple"
      hide-no-data
      hide-details="auto"
      @update:model-value="emit('change', $event)"
    />
  </div>
</template>
{{end}}
`
