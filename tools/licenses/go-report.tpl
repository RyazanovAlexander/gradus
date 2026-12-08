{{- /* go-licenses report, for NOTICE: a line for each Go library the binary is built from, its name, version, license and license file, split by tabs, which tools/licenses/main.ts reads. */ -}}
{{range .}}{{.Name}}	{{.Version}}	{{.LicenseName}}	{{.LicensePath}}
{{end}}