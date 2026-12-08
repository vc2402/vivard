package vue

import (
	"fmt"
)

// compPath overrides path of the form (for named forms)
func (h *helper) generateGridFormV3(compPath ...string) error {
	baseTempl := vue3TablessFormTemplate
	if h.ctx.withTabs {
		baseTempl = vue3TabbedFormTemplate
	}
	contentTempl := vue3FlexFormTemplate
	if h.ctx.useGrid {
		contentTempl = vue3GridFormTemplate
	}

	if h.e.FB(featureVueKind, fVKFormRequired) || (len(compPath) > 0 && compPath[0] != "") {
		p := h.e.FS(featureVueKind, fVKFormComponentPath)
		if len(compPath) > 0 && compPath[0] != "" {
			p = compPath[0]
		}
		h.parse(baseTempl).
			parse(contentTempl).
			parse(vue3FormFieldTemplate).
			parse(vue3FormInputTemplate).
			parse(vue3FormTextInputTemplate).
			parse(vue3FormTextAreaTemplate).
			parse(vue3FormCustomInputsTemplate).
			parse(vue3FormArrayInputTemplate).
			parse(vue3FormArrayAsListTemplate).
			parse(vue3FormArrayAsChipsTemplate).
			parse(vue3FormLookupInputTemplate).
			parse(vue3FormBoolInputTemplate).
			parse(vue3FormScriptTemplate)
		err := h.generateVue3SFC(p, "FormComponent", false)
		if err != nil {
			return err
		}
	}

	if h.e.FB(featureVueKind, fVKFormListRequired) {
		p := h.e.FS(featureVueKind, fVKFormListComponentPath)
		if p == "" {
			return fmt.Errorf("FormList: form list requested but path not generated for %s", h.e.Name)
		}
		// separate helper: form list does not require components used by form
		lh, err := h.cg.newFormHelper("FORM-LIST", h.e, vueFormAnnotation, "", h.outDir)
		if err != nil {
			return err
		}
		lh.parse(vue3FormListTemplate)
		err = lh.generateVue3SFC(p, "FormListComponent", false)
		if err != nil {
			return err
		}
	}
	return nil
}

const vue3TablessFormTemplate = `
{{define "V3-HTML"}}
<template>
{{template "V3-FORM-CONTENT" .}}
</template>
{{end}}
`

const vue3TabbedFormTemplate = `
{{define "V3-HTML"}}
<template>
  <div>
    <v-tabs v-model="tab">
      {{range Tabs}}<v-tab value="{{TabID .}}"{{template "V3-TAB-IF" .}}>{{TabLable .}}</v-tab>
      {{end}}
    </v-tabs>
    <v-tabs-window v-model="tab">
      {{range Tabs}}<v-tabs-window-item value="{{TabID .}}"{{template "V3-TAB-IF" .}}>
        {{if ne (ComponentForTab (TabID .)) ""}}<{{ComponentForTab (TabID .)}} v-model="value" />{{else}}{{template "V3-FORM-CONTENT" .}}{{end}}
      </v-tabs-window-item>
      {{end}}
    </v-tabs-window>
  </div>
</template>
{{end}}

{{define "V3-TAB-IF"}}{{if NeedRolesSecurity}} v-if="hasAccess('{{TabID .}}')"{{else if NeedResourceSecurity}}{{if ne (ResourceForTab (TabID .)) ""}} v-if="{{TabID .}}Accessible"{{end}}{{end}}{{end}}
`

const vue3GridFormTemplate = `
{{define "V3-FORM-CONTENT"}}
  <div class="d-flex flex-column" {{FormStyles}}>
    <slot name="pre-fields" />
    {{range Rows .}}<v-row class="justify-space-between align-baseline"{{if Compact}} no-gutters{{end}}>
      {{range .}}<v-col {{GridColAttrs .}}>
        {{template "V3-FORM-FIELD" .}}
      </v-col>
      {{end}}
    </v-row>
    {{end}}
    <v-btn v-if="!value && !disabled" variant="text" color="primary" prepend-icon="mdi-plus" @click="addValue">{{TitleText}}</v-btn>
    <slot name="post-fields" />
  </div>
{{end}}

{{define "V3-FORM-FIELD"}}{{if IsID .}}<div v-if="!isNew">{{"{{"}} value?.{{FieldName .}} {{"}}"}}</div>{{if NotAuto .}}
        <div v-else class="mx-2">
          {{template "V3-INPUT" .}}
        </div>{{end}}{{else}}<div class="mx-2" {{FieldAttrs .}}>
          {{template "V3-INPUT" .}}
        </div>{{end}}{{end}}
`

const vue3FlexFormTemplate = `
{{define "V3-FORM-CONTENT"}}
  <div class="d-flex flex-row {{FlexWrap}} {{FlexJustify}} align-baseline" {{FormStyles}}>
    <slot name="pre-fields" />
    {{range Rows .}}{{range .}}{{template "V3-FORM-FIELD" .}}
    {{end}}{{end}}
    <v-btn v-if="!value && !disabled" variant="text" color="primary" prepend-icon="mdi-plus" @click="addValue">{{TitleText}}</v-btn>
    <slot name="post-fields" />
  </div>
{{end}}

{{define "V3-FORM-FIELD"}}{{if IsID .}}<div v-if="!isNew" {{FlexFieldStyles .}}>{{"{{"}} value?.{{FieldName .}} {{"}}"}}</div>{{if NotAuto .}}
    <div v-else class="mx-2" {{FlexFieldStyles .}}>
      {{template "V3-INPUT" .}}
    </div>{{end}}{{else}}<div class="mx-2" {{FieldAttrs .}} {{FlexFieldStyles .}}>
      {{template "V3-INPUT" .}}
    </div>{{end}}{{end}}
`

const vue3FormFieldTemplate = `
{{define "V3-DISABLED"}}{{if Readonly .}}true{{else}}disabled === true || isFieldDisabled('{{FieldName .}}'){{end}}{{end}}

{{define "V3-INPUT-SLOTS"}}{{if FieldWithAppend .}}
  <template #append>{{range AppendToField .}}
    {{.}}{{end}}
  </template>{{end}}{{if WithPrependIcon .}}
  <template #prepend>
    {{PrependIcon .}}
  </template>{{end}}{{if WithAppendIcon .}}
  <template #append-inner>
    {{AppendIcon .}}
  </template>{{end}}
{{end}}
`

const vue3FormInputTemplate = `
{{define "V3-INPUT"}}{{if ne (CustomComponent .) ""}}<{{CustomComponent .}}
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"
  :disabled="{{template "V3-DISABLED" .}}"
  @change="changed('{{FieldName .}}')"
/>{{else if eq (FormComponentType .) "string"}}{{template "V3-TEXT-INPUT" .}}
{{- else if eq (FormComponentType .) "int"}}{{template "V3-TEXT-INPUT" .}}
{{- else if eq (FormComponentType .) "float"}}{{template "V3-TEXT-INPUT" .}}
{{- else if eq (FormComponentType .) "date"}}{{template "V3-DATE-INPUT" .}}
{{- else if eq (FormComponentType .) "bool"}}{{template "V3-BOOL-INPUT" .}}
{{- else if eq (FormComponentType .) "color"}}{{template "V3-COLOR-INPUT" .}}
{{- else if eq (FormComponentType .) "map"}}{{template "V3-MAP-INPUT" .}}
{{- else if eq (FormComponentType .) "array"}}{{template "V3-ARRAY-INPUT" .}}
{{- else if eq (FormComponentType .) "text-area"}}{{template "V3-TEXT-AREA-INPUT" .}}
{{- else}}{{template "V3-LOOKUP-INPUT" .}}{{end}}{{end}}
`

const vue3FormTextInputTemplate = `
{{define "V3-TEXT-INPUT"}}<v-text-field
  v-if="value"
  v-model{{if IsNumber .}}.number{{end}}="value.{{FieldName .}}"
  label="{{Label .}}"
  {{InputAttrs .}}
  :disabled="{{template "V3-DISABLED" .}}"
  :error-messages="fieldErrors('{{FieldName .}}')"{{if IsIcon .}}
  :append-inner-icon="value.{{FieldName .}}"{{end}}
  @change="changed('{{FieldName .}}')"
>{{template "V3-INPUT-SLOTS" .}}</v-text-field>{{end}}
`

const vue3FormTextAreaTemplate = `
{{define "V3-TEXT-AREA-INPUT"}}<v-textarea
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"
  {{InputAttrs .}}
  auto-grow
  variant="outlined"
  :rows="{{TextAreaRows .}}"
  :disabled="{{template "V3-DISABLED" .}}"
  :error-messages="fieldErrors('{{FieldName .}}')"{{if IsIcon .}}
  :append-inner-icon="value.{{FieldName .}}"{{end}}
  @change="changed('{{FieldName .}}')"
>{{template "V3-INPUT-SLOTS" .}}</v-textarea>{{end}}
`

const vue3FormCustomInputsTemplate = `
{{define "V3-DATE-INPUT"}}<{{CustomComponent "date"}}
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"
  :disabled="{{template "V3-DISABLED" .}}"
  {{ConponentAddAttrs .}}
  @change="changed('{{FieldName .}}')"
/>{{end}}

{{define "V3-COLOR-INPUT"}}<{{CustomComponent "color"}}
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"
  :disabled="{{template "V3-DISABLED" .}}"
  @change="changed('{{FieldName .}}')"
/>{{end}}

{{define "V3-MAP-INPUT"}}<{{CustomComponent "map"}}
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"
  :disabled="{{template "V3-DISABLED" .}}"
  {{ConponentAddAttrs .}}
  @change="changed('{{FieldName .}}')"
/>{{end}}
`

const vue3FormBoolInputTemplate = `
{{define "V3-BOOL-INPUT"}}<v-checkbox
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"
  :disabled="{{template "V3-DISABLED" .}}"
  hide-details="auto"
  @change="changed('{{FieldName .}}')"
/>{{end}}
`

// V3-LOOKUP-ATTRS: attributes for lookup component; attributes from LookupAttrs are not duplicated
const vue3FormLookupInputTemplate = `
{{define "V3-LOOKUP-ATTRS"}}{{with LookupAttrs .}}
  {{.}}{{end}}{{if and (ByRefField .) (not (Contains (LookupAttrs .) "returnObject"))}}
  :returnObject="false"{{end}}{{if and (HideAddForLookup .) (not (Contains (LookupAttrs .) "hideAdd"))}}
  :hideAdd="true"{{end}}{{end}}

{{define "V3-LOOKUP-INPUT"}}<{{LookupComponent . true}}
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"
  :error-messages="fieldErrors('{{FieldName .}}')"{{template "V3-LOOKUP-ATTRS" .}}
  :disabled="{{template "V3-DISABLED" .}}"
  @change="changed('{{FieldName .}}')"
>{{if FieldWithAppend .}}
  <template #append>{{range AppendToField .}}
    {{.}}{{end}}
  </template>
{{end}}</{{LookupComponent . true}}>{{end}}
`

const vue3FormArrayInputTemplate = `
{{define "V3-ARRAY-INPUT"}}{{if ArrayAsLookup .}}<{{LookupComponent . true}}
  v-if="value"
  v-model="value.{{FieldName .}}"
  label="{{Label .}}"{{template "V3-LOOKUP-ATTRS" .}}
  :disabled="{{template "V3-DISABLED" .}}"
  @change="changed('{{FieldName .}}')"
/>{{else if ArrayAsList .}}{{template "V3-ARRAY-AS-LIST" .}}{{else if ArrayAsChips .}}{{template "V3-ARRAY-AS-CHIPS" .}}{{end}}{{end}}
`

const vue3FormArrayAsListTemplate = `
{{define "V3-ARRAY-AS-LIST"}}<div class="d-flex flex-column mt-2">
  <div class="d-flex flex-row justify-space-around align-center">
    <h3 class="text-title-large">{{Label .}}</h3>{{if not (Readonly .)}}
    <v-btn v-if="!disabled" variant="text" color="primary" prepend-icon="mdi-plus" @click="add{{FieldName . "U"}}">{{Label .}}</v-btn>{{end}}
  </div>
  <div v-if="value && value.{{FieldName .}}">
    <div v-for="(item, idx) in value.{{FieldName .}}" :key="idx" class="d-flex flex-column">
      <div class="d-flex flex-row align-center justify-space-between mt-3">
        <{{LookupComponent . true}}
          v-model="value.{{FieldName .}}[idx]"
          :disabled="{{template "V3-DISABLED" .}}"
          @change="changed('{{FieldName .}}')"
        />{{if not (Readonly .)}}
        <div class="flex-grow-0 flex-shrink-1 ml-2">
          <v-icon v-if="!disabled" color="error" icon="mdi-close-circle" title="delete" @click="remove{{FieldName . "U"}}(idx)" />
        </div>{{end}}
      </div>
      <v-divider v-if="idx < value.{{FieldName .}}.length - 1" />
    </div>
  </div>
</div>{{end}}
`

const vue3FormArrayAsChipsTemplate = `
{{define "V3-ARRAY-AS-CHIPS"}}<div v-if="value" class="d-flex flex-row align-center">
  <span class="mr-3">{{Label .}}:</span>
  <v-chip-group column>
    <v-chip
      v-for="(key, idx) in value.{{FieldName .}}"
      :key="idx"
      :closable="!({{template "V3-DISABLED" .}})"
      color="primary"
      @click:close="removeChip('{{FieldName .}}', idx)"
    >
      {{"{{"}} key {{"}}"}}
    </v-chip>
  </v-chip-group>
  <v-text-field
    v-model="chipInputs.{{FieldName .}}"
    class="mx-3"
    label="Add"
    hide-details
    :disabled="{{template "V3-DISABLED" .}}"
    @keydown.enter="addChip('{{FieldName .}}')"
  >
    <template #append>
      <v-icon :disabled="!chipInputs.{{FieldName .}}" color="success" icon="mdi-plus-box" @click="addChip('{{FieldName .}}')" />
    </template>
  </v-text-field>
</div>{{end}}
`

const vue3FormScriptTemplate = `
{{define "V3-HEADER"}}
{{with FormVueImports}}import { {{.}} } from 'vue';{{end}}
import { type {{TypeName}}, {{InstanceGeneratorName}} } from '{{TypesFilePath}}';
{{TypesFromTS}}
{{range RequiredComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}{{range AdditionalComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}{{if NeedSecurity}}{{SecurityImport}}{{end}}
{{end}}

{{define "V3-SCRIPT"}}
type Value = {{TypeName}};

const value = defineModel<Value | null>();

const props = withDefaults(
  defineProps<{
    isNew?: boolean;
    disabled?: boolean | Record<string, boolean>;
    validator?: { errors: Record<string, string | string[]> } | null;
  }>(),
  {
    isNew: false,
    disabled: false,
    validator: null,
  },
);

const emit = defineEmits<{
  change: [field: string];
}>();
{{range LateInitRequiredComponents}}
const {{.Comp}} = defineAsyncComponent(() => import('{{.Imp}}'));{{end}}
{{if NeedSecurity}}{{SecurityInject}}{{end}}
{{if WithTabs}}const tab = ref<string>();{{end}}
{{range Tabs}}{{if ne (ResourceForTab (TabID .)) ""}}const {{TabID .}}Accessible = ref(false);
{{end}}{{end}}
{{if HasArrayAsChips}}const chipInputs = reactive<Record<string, string>>({});{{end}}

function changed(field: keyof Value) {
  emit("change", field);
}

function addValue() {
  value.value = {{InstanceGenerator}};
}

function isFieldDisabled(field: string): boolean {
  return typeof props.disabled === "object" && !!props.disabled[field];
}

function fieldErrors(field: string): string | string[] {
  return props.validator?.errors[field] ?? [];
}
{{range (GetFields .)}}{{if and (eq (FormComponentType .) "array") (ArrayAsList .)}}
function add{{FieldName . "U"}}() {
  if (!value.value) {
    addValue();
  }
  const v = value.value!;
  if (!v.{{FieldName .}}) {
    v.{{FieldName .}} = [];
  }
  v.{{FieldName .}}.push({{InstanceGeneratorForField .}});
  changed("{{FieldName .}}");
}

function remove{{FieldName . "U"}}(idx: number) {
  value.value?.{{FieldName .}}?.splice(idx, 1);
  changed("{{FieldName .}}");
}
{{end}}{{end}}{{if HasArrayAsChips}}
function addChip(field: keyof Value) {
  const text = chipInputs[field]?.trim();
  if (!text) {
    return;
  }
  if (!value.value) {
    addValue();
  }
  const v = value.value as Record<string, unknown>;
  const list = (v[field] as string[] | null | undefined) ?? [];
  list.push(text);
  v[field] = list;
  chipInputs[field] = "";
  changed(field);
}

function removeChip(field: keyof Value, idx: number) {
  (value.value?.[field] as string[] | null | undefined)?.splice(idx, 1);
  changed(field);
}
{{end}}{{if NeedRolesSecurity}}
function hasAccess(tab: string): boolean {
  let roles: string[] = [];
  switch (tab) {
    {{range Tabs}}{{if ne (RolesForTab (TabID .)) ""}}case "{{TabID .}}":
      roles = [{{RolesForTab (TabID .)}}];
      break;
    {{end}}{{end}}default:
      return true;
  }
  return roles.some((role) => loginManager.hasRole(role));
}
{{end}}{{if NeedResourceSecurity}}
async function requestAccessRights() {
  const result = await loginManager.getResources([{{range Tabs}}{{if ne (ResourceForTab (TabID .)) ""}}"{{ResourceForTab (TabID .)}}", {{end}}{{end}}]);
  {{range Tabs}}{{if ne (ResourceForTab (TabID .)) ""}}{{TabID .}}Accessible.value = result.resource("{{ResourceForTab (TabID .)}}")?.checkAccessRight("r") || false;
  {{end}}{{end}}
}

onMounted(requestAccessRights);
{{end}}
{{end}}
`

const vue3FormListTemplate = `
{{define "V3-HEADER"}}
import { type {{TypeName}}, {{InstanceGeneratorName}} } from '{{TypesFilePath}}';
{{range RequiredComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}
{{end}}

{{define "V3-SCRIPT"}}
type Value = {{TypeName}};

const value = defineModel<Value[]>({ default: () => [] });

const emit = defineEmits<{
  change: [value: Value[]];
}>();

function onDelItem(idx: number) {
  value.value = value.value.filter((_, i) => i !== idx);
  emit("change", value.value);
}

function onAddItem() {
  value.value = [...(value.value ?? []), {{InstanceGenerator}}];
  emit("change", value.value);
}
{{end}}

{{define "V3-HTML"}}
<template>
  <div>
    <div
      v-for="(item, idx) in value"
      :key="idx"
      class="d-flex flex-row align-baseline justify-space-between"
    >
      <{{FormComponent}} v-model="value[idx]" />
      <v-btn icon="mdi-delete" variant="text" color="warning" @click="onDelItem(idx)" />
    </div>
    <v-btn icon="mdi-plus" variant="text" color="primary" @click="onAddItem" />
  </div>
</template>
{{end}}
`
