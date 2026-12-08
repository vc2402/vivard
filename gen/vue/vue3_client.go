package vue

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"github.com/vc2402/vivard/gen"
	"github.com/vc2402/vivard/gen/js"
)

// Vue 3 (<script setup>) + Vuetify 4 generation; enabled by 'vue3' option

const (
	vcoApolloClientVue3Def       = "resolveClient()"
	vcoApolloClientImportVue3Def = "import { useApolloClient } from '@vue/apollo-composable';"
	vcoApolloClientSetupVue3Def  = "const { resolveClient } = useApolloClient();"
	vue3LoginManagerInject       = "const loginManager = inject<LoginManager>(\"loginManager\")!;"
)

var multipleSpacesRE = regexp.MustCompile(` {2,}`)

const htmlIndent = "  "

func (cg *ClientGenerator) setVue3Defaults() {
	if cg.options.ApolloClientVar == "" {
		cg.options.ApolloClientVar = vcoApolloClientVue3Def
		if cg.options.Vue3ApolloClientImport == "" {
			cg.options.Vue3ApolloClientImport = vcoApolloClientImportVue3Def
		}
		if cg.options.Vue3ApolloClientSetup == "" {
			cg.options.Vue3ApolloClientSetup = vcoApolloClientSetupVue3Def
		}
	}
}

func (cg *ClientGenerator) generateForV3(outDir string, e *gen.Entity) (err error) {
	if e.HasModifier(gen.TypeModifierConfig) {
		ch, err := cg.newConfigHelper("VUE3-CONFIG", e, outDir)
		if err != nil {
			return err
		}
		return ch.generate()
	}
	th, err := cg.newFormHelper("LOOKUP", e, vueLookupAnnotation, "", outDir)
	if err != nil {
		return err
	}
	if th.idField != nil {
		err = th.generateLookupV3()
		if err != nil {
			return err
		}
	}

	if e.FS(featureVueKind, fVKTypeDescriptorPath) != "" {
		th, err = cg.newFormHelper("TABLE", e, vueTableAnnotation, "", outDir)
		if err != nil {
			return err
		}
		err = th.generateTypeDescriptorV3()
		if err != nil {
			return err
		}
	}

	if e.FS(featureVueKind, fVKViewComponentPath) != "" {
		th, err = cg.newFormHelper("VIEW", e, vueViewAnnotation, "", outDir)
		if err != nil {
			return err
		}
		err = th.generateViewV3()
		if err != nil {
			return err
		}
	}

	if e.FB(featureVueKind, fVKDialogRequired) {
		th, err = cg.newFormHelper("DIALOG", e, vueDialogAnnotation, "", outDir)
		if err != nil {
			return err
		}
		err = th.createDialogV3()
		if err != nil {
			return err
		}
	}

	th, err = cg.newFormHelper("GRID", e, vueFormAnnotation, "", outDir)
	if err != nil {
		return err
	}
	err = th.generateGridFormV3()
	if err != nil {
		return err
	}
	for spec := range e.Annotations.ByPrefix(vueFormAnnotation, false) {
		th, err = cg.newFormHelper("GRID:"+spec, e, vueFormAnnotation, spec, outDir)
		if err != nil {
			return err
		}
		if cd, ok := th.ctx.getComponentDescriptor("form"); ok {
			err = th.generateGridFormV3(cd.path)
			if err != nil {
				return err
			}
		}
		th, err = cg.newFormHelper("DIALOG:"+spec, e, vueDialogAnnotation, spec, outDir)
		if err != nil {
			return err
		}
		if cd, ok := th.ctx.getComponentDescriptor("dialog"); ok {
			err = th.createDialogV3(cd.path)
			if err != nil {
				return err
			}
		}
	}
	if e.IsDictionary() {
		th, err = cg.newFormHelper("DICT", e, vueFormAnnotation, "", outDir)
		if err != nil {
			return err
		}
		err = th.createDictEditorV3()
		if err != nil {
			return err
		}
	}
	if e.FS(featureVueKind, fVKHistComponent) != "" {
		th, err = cg.newFormHelper("HISTORY", e, vueFormAnnotation, "", outDir)
		if err != nil {
			return err
		}
		err = th.generateHistoryComponentV3()
		if err != nil {
			return err
		}
	}

	if it, ok := e.Features.GetEntity(gen.FeaturesAPIKind, gen.FAPIFindParamType); ok {
		h, err := cg.newFormHelper("Find", it, vueFormAnnotation, "", outDir)
		if err != nil {
			return err
		}
		err = h.generateGridFormV3()
		if err != nil {
			return err
		}
	}
	return nil
}

// V3-HTML is executed first: required components and types are collected while it is executed
func (h *helper) generateVue3SFC(fileName string, component string, withCSS bool) error {
	if h.err != nil {
		return fmt.Errorf("error while parsing template for %s for %s: %v", component, h.e.Name, h.err)
	}
	html := bytes.Buffer{}
	h.parse(`{{template "V3-HTML" .}}`)
	if h.err != nil {
		return fmt.Errorf("error while parsing template for %s for %s: %v", component, h.e.Name, h.err)
	}
	err := h.templ.Execute(&html, h)
	if err != nil {
		return fmt.Errorf("while executing template for %s for %s: %v", component, h.e.Name, err)
	}
	script := bytes.Buffer{}
	h.parse(`{{template "V3-SCRIPT" .}}`)
	if h.err != nil {
		return fmt.Errorf("error while parsing script template for %s for %s: %v", component, h.e.Name, h.err)
	}
	err = h.templ.Execute(&script, h)
	if err != nil {
		return fmt.Errorf("while executing script template for %s for %s: %v", component, h.e.Name, err)
	}
	header := bytes.Buffer{}
	h.parse(`{{template "V3-HEADER" .}}`)
	if h.err != nil {
		return fmt.Errorf("error while parsing header template for %s for %s: %v", component, h.e.Name, h.err)
	}
	err = h.templ.Execute(&header, h)
	if err != nil {
		return fmt.Errorf("while executing header template for %s for %s: %v", component, h.e.Name, err)
	}
	css := bytes.Buffer{}
	if withCSS {
		h.parse(`{{template "V3-CSS" .}}`)
		if h.err != nil {
			return fmt.Errorf("error while parsing css template for %s for %s: %v", component, h.e.Name, h.err)
		}
		err = h.templ.Execute(&css, h)
		if err != nil {
			return fmt.Errorf("while executing css template for %s for %s: %v", component, h.e.Name, err)
		}
	}

	p := filepath.Join(h.outDir, fileName)
	f, err := os.Create(p)
	if err != nil {
		return fmt.Errorf("while opening file '%s' for %s for %s: %v", p, component, h.e.Name, err)
	}
	defer f.Close()
	return writeVue3SFC(f, header.String(), script.String(), html.String(), css.String())
}

func writeVue3SFC(f *os.File, header string, script string, html string, css string) error {
	out := strings.Builder{}
	out.WriteString("<script setup lang=\"ts\">\n")
	out.WriteString(compactEmptyLines(header))
	out.WriteString("\n\n")
	out.WriteString(compactEmptyLines(script))
	out.WriteString("\n</script>\n\n")
	out.WriteString(strings.TrimSpace(compactHTML(html)))
	out.WriteString("\n")
	if strings.TrimSpace(css) != "" {
		out.WriteString("\n")
		out.WriteString(strings.TrimSpace(css))
		out.WriteString("\n")
	}
	_, err := f.WriteString(out.String())
	return err
}

func compactEmptyLines(text string) string {
	lines := strings.Split(text, "\n")
	ret := make([]string, 0, len(lines))
	empty := false
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			if !empty && len(ret) > 0 {
				ret = append(ret, l)
			}
			empty = true
			continue
		}
		empty = false
		ret = append(ret, l)
	}
	return strings.TrimRight(strings.Join(ret, "\n"), "\n")
}

// compactHTML re-indents html combined from nested templates and removes leftovers of optional attributes
func compactHTML(text string) string {
	lines := strings.Split(text, "\n")
	ret := make([]string, 0, len(lines))
	depth := 0
	inOpenTag := false
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		l = multipleSpacesRE.ReplaceAllString(l, " ")
		l = strings.ReplaceAll(l, " >", ">")
		if inOpenTag && strings.HasPrefix(l, "></") && strings.Count(l, "<") == 1 {
			l = "/>"
		}
		if !inOpenTag && strings.HasPrefix(l, "</") && len(ret) > 0 && strings.TrimSpace(ret[len(ret)-1]) == ">" {
			ret[len(ret)-1] = strings.Replace(ret[len(ret)-1], ">", "/>", 1)
			depth--
			continue
		}
		indent := depth
		if inOpenTag {
			// attribute of multi-line tag
			if !strings.HasPrefix(l, ">") && !strings.HasPrefix(l, "/>") {
				indent++
			}
		} else if strings.HasPrefix(l, "</") && indent > 0 {
			indent--
		}
		ret = append(ret, strings.Repeat(htmlIndent, indent)+l)
		depth, inOpenTag = htmlDepthAfterLine(l, depth, inOpenTag)
	}
	return strings.Join(ret, "\n")
}

// htmlDepthAfterLine returns tags nesting depth and whether opening tag is not finished after the line
func htmlDepthAfterLine(line string, depth int, inOpenTag bool) (int, bool) {
	var quote byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case inOpenTag && quote != 0:
			if c == quote {
				quote = 0
			}
		case inOpenTag && (c == '"' || c == '\''):
			quote = c
		case inOpenTag && c == '/' && i+1 < len(line) && line[i+1] == '>':
			inOpenTag = false
			i++
		case inOpenTag && c == '>':
			inOpenTag = false
			depth++
		case !inOpenTag && c == '{' && strings.HasPrefix(line[i:], "{{"):
			if end := strings.Index(line[i:], "}}"); end != -1 {
				i += end + 1
			}
		case !inOpenTag && c == '<' && i+1 < len(line):
			next := line[i+1]
			if next == '/' {
				if depth > 0 {
					depth--
				}
				if end := strings.IndexByte(line[i:], '>'); end != -1 {
					i += end
				}
			} else if next != '!' && next != ' ' {
				inOpenTag = true
			}
		}
	}
	return depth, inOpenTag
}

func (cg *ClientGenerator) getVue3CommonFuncMap() template.FuncMap {
	return template.FuncMap{
		"ApolloClientImport": func() string {
			return cg.options.Vue3ApolloClientImport
		},
		"ApolloClientSetup": func() string {
			return cg.options.Vue3ApolloClientSetup
		},
		// PathGuard returns condition that all intermediate objects of path (like '.a.b.c') exist
		"PathGuard": func(root string, path string) string {
			parts := strings.Split(strings.Trim(path, "."), ".")
			guard := strings.Builder{}
			for i := 0; i < len(parts)-1; i++ {
				guard.WriteString(" && ")
				guard.WriteString(root)
				guard.WriteString(".")
				guard.WriteString(strings.Join(parts[:i+1], "."))
			}
			return guard.String()
		},
	}
}

// getVue3FuncMap returns template functions that are specific for Vue 3 or override Vue 2 ones
func (cg *ClientGenerator) getVue3FuncMap(th *helper) template.FuncMap {
	e := th.e
	ctx := th.ctx
	qualifierIDName := func() string {
		qt, _ := e.Features.GetEntity(gen.FeatureDictKind, gen.FDQualifierType)
		return qt.GetIdField().Annotations.GetStringAnnotationDef(js.Annotation, js.AnnotationName, "")
	}
	funcs := cg.getVue3CommonFuncMap()
	vue3Funcs := template.FuncMap{
		"Entity": func() *gen.Entity {
			return e
		},
		"IsDictionary": func() bool {
			return e.IsDictionary()
		},
		"TitleText": func() string {
			return ctx.title
		},
		"Contains": func(s string, substr string) bool {
			return strings.Contains(s, substr)
		},
		"SecurityImport": func() string {
			if ctx.needSecurity || ctx.needResourceSecurity {
				//TODO: get from options
				return "import type { LoginManager } from '@/plugins/loginManager';"
			}
			return ""
		},
		"ListQueryAttrs": func() string {
			if e.FB(gen.FeatureDictKind, gen.FDQualified) {
				return fmt.Sprintf(
					"props.qualifier && (props.qualifiedByObject ? [props.qualifier.%s] : [props.qualifier])",
					qualifierIDName(),
				)
			}
			return ""
		},
		"IsQualifierFilled": func() string {
			if e.FB(gen.FeatureDictKind, gen.FDQualified) {
				return fmt.Sprintf("props.qualifier && (!props.qualifiedByObject || props.qualifier.%s)", qualifierIDName())
			}
			return ""
		},
		"IDType": func(arg ...interface{}) string {
			t, _ := e.Features.GetString(js.Features, js.FIDType)
			if idField := e.GetIdField(); idField != nil && !gen.IsPrimitiveType(idField.Type.Type) {
				// it may be enum; enum is exported as type alias, so type-only import is required
				if ft, ok := cg.desc.FindType(idField.Type.Type); ok && ft.Enum() != nil {
					path, err := cg.getTypesPath(ft.Enum())
					if err == nil {
						th.addTypeFromTS(path, "type "+t)
					}
				}
			}
			return t
		},
		"FindTypeName": func() string {
			if ft, ok := e.Features.GetEntity(gen.FeaturesAPIKind, gen.FAPIFindParamType); ok {
				name := ft.Annotations.GetStringAnnotationDef(js.Annotation, js.AnnotationName, "")
				path, err := cg.getTypesPath(ft)
				if err != nil {
					cg.desc.AddError(err)
					return ""
				}
				th.addTypeFromTS(path, "type "+name)
				return name
			}
			return ""
		},
		"SecurityInject": func() string {
			if ctx.needSecurity || ctx.needResourceSecurity {
				return vue3LoginManagerInject
			}
			return ""
		},
		"DialogMaxWidth": func() string {
			expr, _ := th.dialogMaxWidthV3()
			return expr
		},
		"DialogWidthAdaptive": func() bool {
			_, adaptive := th.dialogMaxWidthV3()
			return adaptive
		},
		"ViewAttrName": func(f fieldDescriptor) string {
			// field that is referenced by id only does not contain object
			if f.fld.HasModifier(gen.AttrModifierEmbeddedRef) || f.fld.FB(gen.GQLFeatures, gen.GQLFIDOnly) {
				return f.fld.Annotations.GetStringAnnotationDef(js.Annotation, js.AnnotationName, "")
			}
			return strings.ReplaceAll(cg.getJSAttrNameForDisplay(f.fld, false, false), ".", "?.")
		},
		"SafeAttrName": func(attr string) string {
			return strings.ReplaceAll(attr, ".", "?.")
		},
		"FlexFieldStyles": func(f fieldDescriptor) string {
			if width := flexFieldWidth(f); width != "" {
				return fmt.Sprintf(`style="width: %s"`, width)
			}
			// Vuetify 3+ inputs have no intrinsic width and collapse inside a flex row
			return `style="flex: 1 1 200px"`
		},
		"ViewHasDates": func() bool {
			for _, f := range ctx.fields {
				if f.fld.Type.Type == gen.TipDate && cg.getJSAttrNameForDisplay(f.fld, false, false) != "" {
					return true
				}
			}
			return false
		},
		"WithTabs": func() bool {
			return ctx.withTabs
		},
		"IsNumber": func(f fieldDescriptor) bool {
			return f.fld.Type.Array == nil && (f.fld.Type.Type == gen.TipInt || f.fld.Type.Type == gen.TipFloat)
		},
		"HasArrayAsChips": func() bool {
			for _, f := range ctx.fields {
				if f.fld.Type.Array != nil && f.fld.Type.Array.Type == gen.TipString && f.ann.getStringDef(vueATCustom, "") == "" {
					return true
				}
			}
			return false
		},
		"FormVueImports": func() string {
			var imports []string
			if ctx.withTabs || ctx.needResourceSecurity {
				imports = append(imports, "ref")
			}
			for _, f := range ctx.fields {
				if f.fld.Type.Array != nil && f.fld.Type.Array.Type == gen.TipString && f.ann.getStringDef(vueATCustom, "") == "" {
					imports = append(imports, "reactive")
					break
				}
			}
			if ctx.needSecurity || ctx.needResourceSecurity {
				imports = append(imports, "inject")
			}
			if ctx.needResourceSecurity {
				imports = append(imports, "onMounted")
			}
			if len(th.lateInitComponents) > 0 {
				imports = append(imports, "defineAsyncComponent")
			}
			return strings.Join(imports, ", ")
		},
	}
	for name, f := range vue3Funcs {
		funcs[name] = f
	}
	return funcs
}

// dialogMaxWidthV3 returns js expression for dialog max-width and whether it depends on display size (lgAndUp)
func (h *helper) dialogMaxWidthV3() (expr string, adaptive bool) {
	if h.ctx.width != "" {
		return fmt.Sprintf("'%s'", h.ctx.width), false
	}
	if a, ok := h.e.Annotations[vueFormAnnotation]; ok {
		if a.GetTag(vcaWidth) != nil {
			return "'fit-content'", false
		}
	}
	wideWidth := "60vw"
	if len(h.ctx.fields) < 4 {
		wideWidth = "40vw"
	} else if len(h.ctx.fields) < 6 {
		wideWidth = "50vw"
	}
	return fmt.Sprintf("lgAndUp.value ? '%s' : '80vw'", wideWidth), true
}

func (h *helper) generateLookupV3() error {
	if h.e.IsDictionary() {
		h.parse(vue3DictionaryLookupScriptTemplate)
	} else {
		h.parse(vue3EntityLookupScriptTemplate)
	}
	h.parse(vue3LookupHTMLTemplate)
	return h.generateVue3SFC(h.e.FS(featureVueKind, fVKLookupComponentPath), "LookupComponent", false)
}

func (h *helper) generateViewV3() error {
	h.parse(vue3ViewScriptTemplate).
		parse(vue3ViewHTMLTemplate).
		parse(vue3ViewFieldTemplate).
		parse(vue3ViewCSSTemplate)
	return h.generateVue3SFC(h.e.FS(featureVueKind, fVKViewComponentPath), "ViewComponent", true)
}

func (h *helper) generateTypeDescriptorV3() error {
	p := filepath.Join(h.outDir, h.e.FS(featureVueKind, fVKTypeDescriptorPath))
	h.parse(vue3TypeDescriptorTSTemplate)
	if h.err != nil {
		return fmt.Errorf("while parsing template: %v", h.err)
	}
	f, err := os.Create(p)
	if err != nil {
		return fmt.Errorf("while opening file for TypeDescriptor for %s: %v", h.e.Name, err)
	}
	defer f.Close()
	err = h.templ.Execute(f, h)
	if err != nil {
		return fmt.Errorf("while executing template for TypeDescriptor for %s: %v", h.e.Name, err)
	}
	return nil
}

// headers are compatible with Vuetify VDataTable headers (title, key)
const vue3TypeDescriptorTSTemplate = `
export const {{TypeName .}}Descriptor = {
  id: "{{IDField}}",
  headers: [{{range (GetFields .)}}{{if ShowInTable .}}
    {title: "{{Label .}}", key: "{{TableAttrName .}}", {{if NeedIconForTable .}}icon: "{{TableIconName .}}", {{end}}type: "{{GUITableType .}}"{{if ne (GUITableColor .) ""}}, color: "{{GUITableColor .}}"{{end}}{{if ne (GUITableComponent .) ""}}, component: "{{GUITableComponent .}}"{{end}}{{if ne (GUITableTooltip .) ""}}, tooltip: "{{GUITableTooltip .}}"{{end}}, editable: {{EditableInTable .}}{{if ne (FieldRoles .) ""}}, roles: [{{FieldRoles .}}]{{end}}},{{end}}{{end}}
  ],
};
`

const vue3ViewScriptTemplate = `
{{define "V3-HEADER"}}
import { ref, watch } from 'vue';
{{if ne (IDType .) ""}}{{ApolloClientImport}}{{end}}
import { type {{TypeName}}{{if ne (IDType .) ""}}, {{GetQuery .}}{{end}} } from '{{TypesFilePath}}';
{{if ViewHasDates}}import { DateTimeFilter } from '@/filters/dateTimeFilter';{{end}}
{{TypesFromTS}}
{{end}}

{{define "V3-SCRIPT"}}
type Value = {{TypeName}}{{if ne (IDType .) ""}} | {{IDType .}}{{end}};

const props = withDefaults(
  defineProps<{
    item?: Value | null;
    showEmpty?: boolean;
  }>(),
  {
    item: null,
    showEmpty: false,
  },
);
{{if ne (IDType .) ""}}{{ApolloClientSetup}}{{end}}

const value = ref<{{TypeName}} | null>(null);
const loading = ref(false);
{{if ne (IDType .) ""}}
async function load(id: {{IDType .}}) {
  loading.value = true;
  try {
    value.value = await {{GetQuery .}}({{ApolloClient}}, id);
  } catch (exc) {
    console.error("problem: ", exc);
  }
  loading.value = false;
}
{{end}}
watch(
  () => props.item,
  (item) => {
    if (!item) {
      value.value = null;
    } else if (typeof item === "object") {
      value.value = item;
    }{{if ne (IDType .) ""}} else {
      load(item);
    }{{end}}
  },
  { immediate: true },
);
{{end}}
`

const vue3ViewHTMLTemplate = `
{{define "V3-HTML"}}
<template>
  <v-card>
    <v-card-text>
      <v-progress-linear v-if="loading" indeterminate />
      <div v-if="value" class="d-flex flex-row flex-wrap justify-space-around align-baseline">
        {{range (GetFields .)}}{{if ShowInView .}}<div class="mx-2">
          {{template "V3-VIEW-FIELD" .}}
        </div>
        {{end}}{{end}}
      </div>
    </v-card-text>
  </v-card>
</template>
{{end}}
`

const vue3ViewFieldTemplate = `{{define "V3-VIEW-FIELD"}}<div v-if="value.{{ViewAttrName .}} != undefined || showEmpty" class="d-flex flex-column">
            <div class="field-value">
              {{if eq (TypeForView .) "date"}}{{"{{"}} DateTimeFilter(value.{{FieldName .}}) {{"}}"}}{{else if eq (TypeForView .) "bool"}}<v-icon :icon="value.{{FieldName .}} ? 'mdi-checkbox-marked' : 'mdi-checkbox-blank-outline'" />{{else if or (eq (TypeForView .) "string") (eq (TypeForView .) "int") (eq (TypeForView .) "float")}}{{if IsIcon .}}<v-icon :icon="value.{{FieldName .}}" />{{else}}{{"{{"}} value.{{FieldName .}} {{"}}"}}{{end}}{{else}}{{"{{"}} value.{{ViewAttrName .}} {{"}}"}}{{end}}
            </div>
            <div class="field-title">{{Label .}}</div>
          </div>{{end}}`

const vue3ViewCSSTemplate = `
{{define "V3-CSS"}}
<style scoped>
.field-value {
  font-size: 120%;
  font-weight: bolder;
}
.field-title {
  font-size: 70%;
  text-align: center;
}
</style>
{{end}}
`

const vue3LookupHTMLTemplate = `
{{define "V3-HTML"}}
<template>
  <div class="d-flex flex-row">
    <v-autocomplete
      v-model="model"
      :hint="hint"
      :items="items"
      :readonly="readonly"
      :disabled="disabled"
      :label="label"
      item-title="{{ItemText}}"
      item-value="{{ItemValue}}"
      :item-props="itemProps"
      :return-object="returnObject"
      :loading="loading"
      :error-messages="problem || errorMessages"
      :rules="rules"{{if not IsDictionary}}
      no-filter{{end}}
      hide-no-data
      hide-details="auto"{{if CanBeMultiple}}
      :multiple="multiple"
      :chips="multiple"
      :closable-chips="multiple"{{end}}
      @update:model-value="onSelected"{{if not IsDictionary}}
      @update:search="onSearch"{{end}}
    >
      <template v-if="!hideAdd && !disabled" #append>
        {{if LookupWithAdd}}<v-icon color="success" icon="mdi-plus-box" @click="onAdd" />
        {{end}}<slot name="append" />
      </template>
    </v-autocomplete>
    {{if LookupWithAdd}}<{{DialogComponent .}} v-if="!hideAdd" ref="dialog" />{{end}}
  </div>
</template>
{{end}}
`

const vue3DictionaryLookupScriptTemplate = `
{{define "V3-HEADER"}}
import { ref, onMounted{{if DictWithQualifier .}}, watch{{end}}{{if LookupWithAdd}}, useTemplateRef{{end}} } from 'vue';
{{ApolloClientImport}}
import { type {{TypeName}}, {{ListQuery}} } from '{{TypesFilePath}}';
{{range RequiredComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}
{{TypesFromTS}}
{{end}}

{{define "V3-SCRIPT"}}
type Item = {{TypeName}};
type Id = {{IDType .}};
type Value = Item | Id{{if CanBeMultiple}} | Item[] | Id[]{{end}} | null;

const model = defineModel<Value>({ default: null });

const props = withDefaults(
  defineProps<{
    hint?: string;
    label?: string;
    readonly?: boolean;{{if CanBeMultiple}}
    multiple?: boolean;{{end}}
    returnObject?: boolean;
    hideAdd?: boolean;
    disabled?: boolean;{{if DictWithQualifier .}}
    qualifier?: any;
    qualifiedByObject?: boolean;
    allowEmptyQualifier?: boolean;{{end}}
    rules?: ((v: any) => string | boolean)[];
    errorMessages?: string | string[];
    filter?: (value: Item) => boolean;
    autoSelect?: ((value: Item) => boolean) | string | number | boolean;
    disabledProperty?: string;
  }>(),
  {
    hint: undefined,
    label: undefined,
    readonly: false,{{if CanBeMultiple}}
    multiple: false,{{end}}
    returnObject: true,
    hideAdd: false,
    disabled: false,{{if DictWithQualifier .}}
    qualifier: undefined,
    qualifiedByObject: true,
    allowEmptyQualifier: false,{{end}}
    rules: () => [],
    errorMessages: () => [],
    filter: undefined,
    autoSelect: undefined,
    disabledProperty: "disabled",
  },
);

const emit = defineEmits<{
  change: [value: Value];
}>();

{{ApolloClientSetup}}

const items = ref<Item[]>([]);
const loading = ref(false);
const problem = ref("");
{{if LookupWithAdd}}const dialog = useTemplateRef<InstanceType<typeof {{DialogComponent .}}>>("dialog");{{end}}

function itemProps(item: Item) {
  return { disabled: !!(item as Record<string, unknown>)[props.disabledProperty] };
}

function onSelected(value: Value) {
  emit("change", value);
}

function select(value: Value) {
  model.value = value;
  emit("change", value);
}

function autoSelectItem() {
  const autoSelect = props.autoSelect;
  if (autoSelect === undefined || autoSelect === false || !items.value.length) {
    return;
  }
  let found: Item | undefined;
  if (typeof autoSelect === "function") {
    found = items.value.find(autoSelect);
  } else if (typeof autoSelect === "string") {
    found = items.value.find((item) => (item as Record<string, unknown>)[autoSelect]);
  } else if (typeof autoSelect === "number") {
    found = items.value[autoSelect];
  } else {
    found = items.value[0];
  }
  if (found) {
    select(props.returnObject ? found : found.{{ItemValue}});
  }
}

async function load() {
  {{if DictWithQualifier .}}if (!({{IsQualifierFilled}}) && !props.allowEmptyQualifier) {
    return;
  }
  {{end}}loading.value = true;
  items.value = [];
  problem.value = "";
  try {
    const res = await {{ListQuery}}({{ApolloClient}}{{if ne ListQueryAttrs ""}}, {{ListQueryAttrs}}{{end}});
    if (res) {
      items.value = props.filter ? res.filter(props.filter) : res;
      autoSelectItem();
    }
  } catch (exc) {
    problem.value = String(exc);
  }
  loading.value = false;
}
{{if LookupWithAdd}}
async function onAdd() {
  try {
    const res = await dialog.value?.show(null);
    if (res) {
      await load();
      select(props.returnObject ? res : res.{{ItemValue}});
    }
  } catch (exc) {
    problem.value = String(exc);
  }
}
{{end}}{{if DictWithQualifier .}}
watch(() => props.qualifier, load);
{{end}}
onMounted(load);
{{end}}
`

const vue3EntityLookupScriptTemplate = `
{{define "V3-HEADER"}}
import { ref, watch{{if LookupWithAdd}}, useTemplateRef{{end}} } from 'vue';
{{ApolloClientImport}}
import { type {{TypeName}}, {{LookupQuery}}, {{GetQuery .}}{{if HasFindType}}, {{FindQuery}}{{end}} } from '{{TypesFilePath}}';
{{range RequiredComponents}}import {{.Comp}} from '{{.Imp}}';
{{end}}
{{TypesFromTS}}
{{end}}

{{define "V3-SCRIPT"}}
type Item = {{TypeName}};
type Id = {{IDType .}};
type Value = Item | Id{{if CanBeMultiple}} | Item[] | Id[]{{end}} | null;

const model = defineModel<Value>({ default: null });

const props = withDefaults(
  defineProps<{
    hint?: string;
    label?: string;
    readonly?: boolean;
    returnObject?: boolean;
    hideAdd?: boolean;
    disabled?: boolean;{{if CanBeMultiple}}
    multiple?: boolean;{{end}}
    rules?: ((v: any) => string | boolean)[];
    errorMessages?: string | string[];{{if HasFindType}}
    query?: {{FindTypeName}} | null;{{end}}
    filter?: (value: Item) => boolean;
    disabledProperty?: string;
  }>(),
  {
    hint: undefined,
    label: undefined,
    readonly: false,
    returnObject: true,
    hideAdd: false,
    disabled: false,{{if CanBeMultiple}}
    multiple: false,{{end}}
    rules: () => [],
    errorMessages: () => [],{{if HasFindType}}
    query: null,{{end}}
    filter: undefined,
    disabledProperty: "disabled",
  },
);

const emit = defineEmits<{
  change: [value: Value];
}>();

{{ApolloClientSetup}}

const items = ref<Item[]>([]);
const loading = ref(false);
const problem = ref("");
const lastSearch = ref<string | null>(null);
const searchString = ref("");
let timer: ReturnType<typeof setTimeout> | null = null;
{{if LookupWithAdd}}const dialog = useTemplateRef<InstanceType<typeof {{DialogComponent .}}>>("dialog");{{end}}

function itemProps(item: Item) {
  return { disabled: !!(item as Record<string, unknown>)[props.disabledProperty] };
}

function onSelected(value: Value) {
  emit("change", value);
}

function select(value: Value) {
  model.value = value;
  emit("change", value);
}

async function fillSelectedFromId(id: Id) {
  try {
    const res = await {{GetQuery .}}({{ApolloClient}}, id);
    if (res) {
      items.value = [res];
    }
  } catch (exc) {
    problem.value = String(exc);
  }
}

async function search() {
  loading.value = true;
  items.value = [];
  problem.value = "";
  try {
    {{if HasFindType}}const useQuery = !!props.query && Object.values(props.query).some((v) => !!v);
    if (useQuery) {
      items.value = await {{FindQuery}}({{ApolloClient}}, props.query!);
    } else if (searchString.value) {
      lastSearch.value = searchString.value;
      items.value = (await {{LookupQuery}}({{ApolloClient}}, lastSearch.value)) ?? [];
    }{{else}}lastSearch.value = searchString.value;
    items.value = (await {{LookupQuery}}({{ApolloClient}}, lastSearch.value)) ?? [];{{end}}
    if (props.filter) {
      items.value = items.value.filter(props.filter);
    }
  } catch (exc) {
    problem.value = String(exc);
  }
  loading.value = false;
}

function doSearch() {
  timer = null;
  if (searchString.value && (!lastSearch.value || !searchString.value.startsWith(lastSearch.value))) {
    if (loading.value) {
      onSearch(searchString.value);
    } else {
      search();
    }
  }
}

function onSearch(text: string) {
  {{if HasFindType}}if (props.query) {
    return;
  }
  {{end}}if (searchString.value === text{{if ItemTypeIsString}} || (!!model.value && (model.value as Item).{{ItemText}} === text){{end}}) {
    return;
  }
  if (timer) {
    clearTimeout(timer);
  }
  timer = setTimeout(() => doSearch(), 500);
  searchString.value = text;
}
{{if LookupWithAdd}}
async function onAdd() {
  try {
    const res = await dialog.value?.show(null);
    if (res) {
      items.value = [res];
      select(props.returnObject ? res : res.{{ItemValue}});
    }
  } catch (exc) {
    problem.value = String(exc);
  }
}
{{end}}
watch(
  model,
  (value) => {
    if (value && !items.value.length) {
      if (props.returnObject) {
        items.value = {{if CanBeMultiple}}props.multiple ? (value as Item[]) : {{end}}[value as Item];
      } else {
        fillSelectedFromId(value as Id);
      }
    }
  },
  { immediate: true },
);
{{if HasFindType}}
watch(
  () => props.query,
  (query) => {
    if (query) {
      search();
    }
  },
  { immediate: true },
);
{{end}}
{{end}}
`
