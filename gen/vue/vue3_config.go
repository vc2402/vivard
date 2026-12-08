package vue

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/vc2402/vivard/gen"
)

func (ch *configHelper) generateV3() error {
	tabs := ch.e.Annotations.GetBoolAnnotationDef(gen.AnnotationConfig, vueTabsAnnotation, false)
	if tabs {
		ch.parse(vue3ConfigTabsTemplate)
	} else {
		ch.parse(vue3ConfigTreeTemplate)
	}
	ch.parse(vue3ConfigValueTemplate)
	if ch.err != nil {
		return fmt.Errorf("error while parsing config template: %v", ch.err)
	}
	// template is executed first as required components are collected while executing it
	parts := map[string]*bytes.Buffer{}
	for _, part := range []string{"V3-HTML", "V3-SCRIPT", "V3-HEADER"} {
		buffer := &bytes.Buffer{}
		err := ch.templ.ExecuteTemplate(buffer, part, ch.e)
		if err != nil {
			return fmt.Errorf("while executing config template %s for %s: %v", part, ch.e.Name, err)
		}
		parts[part] = buffer
	}

	p := filepath.Join(ch.outDir, ch.e.FS(featureVueKind, fVKConfComponentPath))
	f, err := os.Create(p)
	if err != nil {
		return fmt.Errorf("error opening file '%s': %v", p, err)
	}
	defer f.Close()
	return writeVue3SFC(f, parts["V3-HEADER"].String(), parts["V3-SCRIPT"].String(), parts["V3-HTML"].String(), "")
}

const vue3ConfigValueTemplate = `
{{define "V3-CONF-VALUE"}}{{if eq .Tip 0}}<{{FormListComponent .}} v-model="value{{.Path}}" />
{{- else if eq .Tip 1}}<{{FormComponent .}} v-model="value{{.Path}}" />
{{- else if eq .Tip 2}}<{{DictComponent .}} />{{end}}{{end}}
`

const vue3ConfigTreeTemplate = `
{{define "V3-HEADER"}}
import { computed, onMounted, ref } from 'vue';
{{ApolloClientImport}}
import { type {{TypeName .}}, {{GetQuery .}}, {{SaveQuery .}} } from '{{TypesFilePath .}}';
{{range RequiredComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}{{range AdditionalComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}
{{end}}

{{define "V3-SCRIPT"}}
type TreeItem = { id: string; name: string; leaf: boolean; children?: TreeItem[] };

{{ApolloClientSetup}}

const items: TreeItem[] = {{GetTreeItems .}};
const activated = ref<TreeItem[]>([]);
const value = ref<{{TypeName .}} | null>(null);
const loading = ref(false);
const problem = ref("");

const active = computed(() => {
  const item = activated.value[0];
  return item && item.leaf ? item : null;
});

async function load() {
  loading.value = true;
  problem.value = "";
  try {
    value.value = await {{GetQuery .}}({{ApolloClient}});
  } catch (exc) {
    problem.value = String(exc);
  }
  loading.value = false;
}

async function save() {
  if (!value.value) {
    return;
  }
  loading.value = true;
  problem.value = "";
  try {
    await {{SaveQuery .}}({{ApolloClient}}, value.value);
  } catch (exc) {
    problem.value = String(exc);
  }
  loading.value = false;
}

onMounted(load);
{{end}}

{{define "V3-HTML"}}
<template>
  <div class="d-flex flex-row" style="height: 100%">
    <div class="d-flex flex-column px-8 pt-2" style="height: 100%; overflow-y: auto">
      <v-treeview
        v-model:activated="activated"
        :items="items"
        item-title="name"
        item-value="id"
        density="compact"
        activatable
        return-object
        rounded
      />
    </div>
    <v-divider vertical />
    <div class="d-flex flex-column flex-grow-1 px-8 py-4">
      <div class="d-flex flex-row py-4">
        <v-btn variant="text" color="primary" prepend-icon="mdi-content-save-all" :loading="loading" @click="save">
          Save
        </v-btn>
        <v-btn variant="text" color="primary" prepend-icon="mdi-refresh" @click="load">
          Reload
        </v-btn>
      </div>
      <v-divider />
      <div v-if="problem" class="text-error">{{"{{"}} problem {{"}}"}}</div>
      <template v-if="!active">
        Select the item
      </template>
      <template v-else-if="value">
        {{range Leafs}}<div v-if="active.id === '{{.}}'{{PathGuard "value" (Leaf .).Path}}">
          {{template "V3-CONF-VALUE" (Leaf .)}}
        </div>
        {{end}}
      </template>
    </div>
  </div>
</template>
{{end}}
`

const vue3ConfigTabsTemplate = `
{{define "V3-HEADER"}}
import { ref } from 'vue';
import { type {{TypeName .}} } from '{{TypesFilePath .}}';
{{end}}

{{define "V3-SCRIPT"}}
const value = defineModel<{{TypeName .}} | null>();

withDefaults(
  defineProps<{
    isNew?: boolean;
  }>(),
  {
    isNew: false,
  },
);

const tab = ref<string>();
{{end}}

{{define "V3-HTML"}}
<template>
  <div>
    <v-tabs v-model="tab">
      {{range .Fields}}<v-tab value="{{FieldName .}}">{{Label .}}</v-tab>
      {{end}}
    </v-tabs>
    <v-tabs-window v-model="tab">
      {{range .Fields}}<v-tabs-window-item value="{{FieldName .}}">{{Label .}}</v-tabs-window-item>
      {{end}}
    </v-tabs-window>
  </div>
</template>
{{end}}
`
