package vue

// compPath overrides path of the dialog (for named dialogs)
func (h *helper) createDialogV3(compPath ...string) error {
	p := h.e.FS(featureVueKind, fVKDialogComponentPath)
	if len(compPath) > 0 {
		p = compPath[0]
	}
	h.parse(vue3DialogScriptTemplate).
		parse(vue3DialogHTMLTemplate)
	return h.generateVue3SFC(p, "DialogComponent", false)
}

func (h *helper) createDictEditorV3() error {
	p := h.e.FS(featureVueKind, fVKDictEditComponentPath)
	if p == "" {
		return nil
	}
	h.parse(vue3DictScriptTemplate).
		parse(vue3DictHTMLTemplate)
	return h.generateVue3SFC(p, "DictEditComponent", true)
}

func (h *helper) generateHistoryComponentV3() error {
	h.parse(vue3HistoryTemplate)
	return h.generateVue3SFC(h.e.FS(featureVueKind, fVKHistComponentPath), "HistComponent", false)
}

const vue3DialogScriptTemplate = `
{{define "V3-HEADER"}}
import { computed, ref{{if WithValidator}}, reactive{{end}} } from 'vue';
import { useDisplay } from 'vuetify';
{{if not (NotExported Entity)}}{{ApolloClientImport}}{{end}}
import {
  type {{TypeName}},
  {{InstanceGeneratorName}},{{if not (NotExported Entity)}}
  {{GetQuery .}},{{if not Readonly}}
  {{SaveQuery .}},
  {{CreateQuery .}},
  {{DeleteQuery .}},{{end}}{{end}}{{if WithValidator}}
  {{ValidatorClass}},{{end}}
} from '{{TypesFilePath}}';
import {{SelfFormComponent}} from '{{SelfFormComponentPath}}';
{{TypesFromTS}}
{{end}}

{{define "V3-SCRIPT"}}
type Value = {{TypeName}};
type Id = {{IDType .}};

withDefaults(
  defineProps<{
    readonly?: boolean;
    okText?: string;
    deleteText?: string;
    closeText?: string;
    disabled?: boolean | Record<string, boolean>;
  }>(),
  {
    readonly: false,
    okText: "{{Literal "okButton"}}",
    deleteText: "{{Literal "deleteButton"}}",
    closeText: "{{Literal "closeButton"}}",
    disabled: false,
  },
);
{{if not (NotExported Entity)}}
{{ApolloClientSetup}}{{end}}
const { smAndDown{{if DialogWidthAdaptive}}, lgAndUp{{end}} } = useDisplay();

const value = ref<Value | null>(null);
const isNew = ref(false);
const showDialog = ref(false);
const loading = ref(false);
const problem = ref("");
const forDelete = ref(false);{{if WithValidator}}
const validator = reactive(new {{ValidatorClass}}());{{end}}

let resolveResult: (res: Value | null) => void = () => {};
let rejectResult: (err: unknown) => void = () => {};

const title = computed(() => (forDelete.value ? "{{Literal "deleteVerb"}} " + {{Title}} + "?" : {{Title}}));
const maxWidth = computed(() => {{DialogMaxWidth}});
{{if not (NotExported Entity)}}
async function loadAndShow(id: Id) {
  loading.value = true;
  problem.value = "";
  try {
    value.value = await {{GetQuery .}}({{ApolloClient}}, id);
  } catch (exc) {
    problem.value = String(exc);
  }
  loading.value = false;
}
{{end}}
function show(v?: Value | Id | null, newItem?: boolean): Promise<Value | null> {
  showDialog.value = true;
  forDelete.value = false;
  problem.value = "";{{if WithValidator}}
  validator.reset();{{end}}
  if (v === null || v === undefined) {
    value.value = {{InstanceGenerator}};
    isNew.value = true;
  } else if (typeof v === "object") {
    value.value = v;
    isNew.value = newItem === undefined ? !v.{{IDField}} : newItem;
  } else {
    isNew.value = false;{{if NotExported Entity}}
    problem.value = "{{TypeName}} can not be loaded by id";{{else}}
    loadAndShow(v);{{end}}
  }
  return new Promise((resolve, reject) => {
    resolveResult = resolve;
    rejectResult = reject;
  });
}

function showForDelete(v: Value | Id): Promise<Value | null> {
  const ret = show(v);
  forDelete.value = true;
  return ret;
}

function finish(res: Value | null) {
  resolveResult(res);
  showDialog.value = false;
}

async function saveAndClose() {
  {{if or Readonly (NotExported Entity)}}finish(value.value);{{else}}try {
    let res: Value | undefined;
    if (forDelete.value) {
      if (value.value) {
        const deleted = await {{DeleteQuery .}}({{ApolloClient}}, value.value.{{IDField}});
        if (deleted) {
          res = value.value;
        }
      }
    } else if (isNew.value) {
      res = await {{CreateQuery .}}({{ApolloClient}}, value.value!);
    } else {
      res = await {{SaveQuery .}}({{ApolloClient}}, value.value!);
    }
    if (res) {
      finish(res);
    }
  } catch (exc) {
    {{if WithValidator}}if (validator.setFromServerResponse(exc)) {
      return;
    }
    {{end}}problem.value = String(exc);
    rejectResult(exc);
  }{{end}}
}

function close(save?: boolean) {
  if (save) {
    saveAndClose();
  } else {
    finish(null);
  }
}

defineExpose({ show, showForDelete });
{{end}}
`

const vue3DialogHTMLTemplate = `
{{define "V3-HTML"}}
<template>
  <v-dialog
    v-model="showDialog"
    persistent
    scrollable
    :fullscreen="smAndDown"
    :max-width="maxWidth"
  >
    <v-card>
      <v-card-title class="d-flex flex-row align-center">
        <span class="text-headline-small">{{"{{"}} title {{"}}"}}</span>
        <v-spacer />
        <v-btn icon="mdi-close" variant="text" color="primary" @click="close()" />
      </v-card-title>

      <v-card-text>
        <v-progress-linear v-if="loading" indeterminate />
        <div v-if="problem" class="text-error">{{"{{"}} problem {{"}}"}}</div>
        <{{SelfFormComponent}}
          v-model="value"
          :is-new="isNew"
          :disabled="readonly || forDelete || disabled"{{if WithValidator}}
          :validator="validator"{{end}}
        />
      </v-card-text>

      <v-divider />

      <v-card-actions>
        <v-spacer />
        <v-btn
          :color="forDelete ? 'error' : 'primary'"
          variant="flat"
          :disabled="readonly"
          @click="close(true)"
        >
          {{"{{"}} forDelete ? deleteText : okText {{"}}"}}
        </v-btn>
        <v-btn color="primary" variant="text" @click="close()">
          {{"{{"}} closeText {{"}}"}}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>
{{end}}
`

const vue3DictScriptTemplate = `
{{define "V3-HEADER"}}
import { ref, onMounted, useTemplateRef{{if DictWithQualifier .}}, watch{{end}} } from 'vue';
{{ApolloClientImport}}
import { type {{TypeName}}, {{ListQuery}} } from '{{TypesFilePath}}';
{{range RequiredComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}
{{end}}

{{define "V3-SCRIPT"}}
type Item = {{TypeName}};

withDefaults(
  defineProps<{
    readonly?: boolean;
    showAddButton?: boolean;
    hideReload?: boolean;
    canEdit?: boolean;
    canDelete?: boolean;
  }>(),
  {
    readonly: false,
    showAddButton: true,
    hideReload: false,
    canEdit: true,
    canDelete: true,
  },
);

{{ApolloClientSetup}}

const headers = [{{range (GetFields .)}}{{if ShowInTable .}}
  { title: "{{Label .}}", key: "{{TableAttrName .}}" },{{end}}{{end}}
  { title: "", key: "actions", sortable: false },
];
const itemsPerPageOptions = [10, 20, 30, 40, 50, { title: "All", value: -1 }];

const problem = ref("");
const search = ref("");
const items = ref<Item[]>([]);
const loading = ref(false);{{if DictWithQualifier .}}
const qualifier = ref<any>(null);{{end}}
const dialog = useTemplateRef<InstanceType<typeof {{DialogComponent .}}>>("dialog");

async function load() {
  loading.value = true;
  problem.value = "";
  try {
    items.value = await {{ListQuery}}({{ApolloClient}}{{if DictWithQualifier .}}, qualifier.value{{end}});
  } catch (exc) {
    console.error("exception: ", exc);
    problem.value = String(exc);
  }
  loading.value = false;
}

async function openDialog(action: () => Promise<Item | null> | undefined) {
  try {
    const res = await action();
    if (res) {
      load();
    }
  } catch (exc) {
    problem.value = String(exc);
  }
}

function edit(item: Item) {
  return openDialog(() => dialog.value?.show(item.{{IDField}}));
}

function del(item: Item) {
  return openDialog(() => dialog.value?.showForDelete(item.{{IDField}}));
}

function add() {
  return openDialog(() => dialog.value?.show(null));
}
{{if DictWithQualifier .}}
watch(qualifier, load);
{{end}}
onMounted(load);

defineExpose({ load });
{{end}}
`

const vue3DictHTMLTemplate = `
{{define "V3-HTML"}}
<template>
  <div>
    <div v-if="problem" class="text-error">{{"{{"}} problem {{"}}"}}</div>
    <div class="d-flex flex-row align-baseline">
      <v-text-field
        v-model="search"
        prepend-inner-icon="mdi-magnify"
        label="Search"
        single-line
        hide-details
      />{{if DictWithQualifier .}}
      <{{LookupForQualifier .}}
        v-model="qualifier"
        class="mx-2"
        :return-object="false"
        :multiple="true"
        :hide-add="true"
        label="{{DictQualifierTitle}}"
      />{{end}}
      <v-btn v-if="!hideReload" icon="mdi-reload" variant="text" color="success" @click="load()" />
      <v-btn v-if="showAddButton" icon="mdi-plus-box" variant="text" color="success" @click="add()" />
    </div>
    <div class="table">
      <v-data-table
        :headers="headers"
        :items="items"
        :search="search"
        :loading="loading"
        density="compact"
        fixed-header
        item-value="{{IDField}}"
        height="calc(100% - 48px)"
        class="ddb-table"
        :items-per-page="20"
        :items-per-page-options="itemsPerPageOptions"
      >
        <template #item="{ item }">
          <tr>
            {{range GetFields .}}{{if ShowInTable .}}<td class="table-cell">
              {{if NeedIconForTable .}}<v-icon :icon="item.{{SafeAttrName (TableIconName .)}}" />{{else if eq (GUITableType .) "color"}}<span class="color-box" :style="{ 'background-color': item.{{SafeAttrName (TableAttrName .)}} }" />{{else if eq (GUITableType .) "custom"}}<{{GUITableComponent .}} :item="item" :header="{ key: '{{TableAttrName .}}' }" :value="item.{{SafeAttrName (TableAttrName .)}}" />{{else if eq (GUITableType .) "bool"}}<v-icon :icon="item.{{SafeAttrName (TableAttrName .)}} ? 'mdi-checkbox-outline' : 'mdi-checkbox-blank-outline'" />{{else if ne (TableAttrName .) ""}}{{"{{"}} item.{{SafeAttrName (TableAttrName .)}} {{"}}"}}{{end}}
            </td>
            {{end}}{{end}}<td>
              <div class="d-flex flex-row">
                <v-btn
                  :icon="readonly || !canEdit ? 'mdi-eye' : 'mdi-pencil'"
                  variant="text"
                  color="success"
                  @click="edit(item)"
                />
                <v-btn
                  v-if="!readonly && canDelete"
                  icon="mdi-delete"
                  variant="text"
                  color="warning"
                  @click="del(item)"
                />
              </div>
            </td>
          </tr>
        </template>
      </v-data-table>
    </div>
    <{{DialogComponent .}} ref="dialog" :readonly="readonly || !canEdit" />
  </div>
</template>
{{end}}

{{define "V3-CSS"}}
<style scoped>
.color-box {
  display: block;
  border-radius: 8px;
  width: 16px;
  height: 16px;
}
</style>
{{end}}
`

const vue3HistoryTemplate = `
{{define "V3-HEADER"}}
import { type {{TypeName}} } from '{{TypesFilePath}}';
{{range RequiredComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}
{{end}}

{{define "V3-SCRIPT"}}
withDefaults(
  defineProps<{
    items?: {{TypeName}}[] | null;
    color?: string;
  }>(),
  {
    items: null,
    color: "primary",
  },
);
{{end}}

{{define "V3-HTML"}}
<template>
  <v-tooltip location="start" open-on-hover>
    <template #activator="{ props: activatorProps }">
      <v-icon v-bind="activatorProps" :color="color" icon="mdi-history" />
    </template>
    <div v-if="items" class="d-flex flex-column">
      <div v-for="(item, idx) in items" :key="idx" class="d-flex flex-column">
        <{{ViewComponent}} :item="item" />
      </div>
    </div>
  </v-tooltip>
</template>
{{end}}
`
