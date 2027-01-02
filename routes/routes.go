package routes

import (
	"html/template"
	"strings"

	"github.com/duke-git/lancet/v2/strutil"
	"github.com/muety/wakapi/helpers"

	"github.com/duke-git/lancet/v2/datetime"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	"github.com/muety/wakapi/utils"
	"github.com/muety/wakapi/views"
)

var templates map[string]*template.Template

func Init() {
	loadTemplates()
}

func DefaultTemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"json":           utils.Json,
		"date":           helpers.FormatDateHuman,
		"datetime":       helpers.FormatDateTimeHumanPTBR,
		"datetimetz":     helpers.FormatDateTimeHumanTZPTBR,
		"simpledate":     helpers.FormatDate,
		"simpledatetime": helpers.FormatDateTime,
		"duration":       helpers.FmtWakatimeDurationPTBR,
		"floordate":      datetime.BeginOfDay,
		"ceildate":       utils.CeilDate,
		"title":          strings.Title,
		"join":           strings.Join,
		"add":            add,
		"mulf64":         mulF64,
		"capitalize":     strutil.UpperFirst,
		"lower":          strings.ToLower,
		"toRunes":        utils.ToRunes,
		"localTZOffset":  utils.LocalTZOffset,
		"entityTypes":    models.SummaryTypes,
		"strslice":       utils.SubSlice[string],
		"typeName":       typeName,
		"translateInterval": translateInterval,
		"translateAlert":    translateAlert,
		"isDev": func() bool {
			return config.Get().IsDev()
		},
		"getBasePath": func() string {
			return config.Get().Server.BasePath
		},
		"getPublicUrl": func() string {
			return config.Get().Server.PublicUrl
		},
		"getPublicHost": func() string {
			return helpers.PublicHostname("wakapi")
		},
		"getVersion": func() string {
			return config.Get().Version
		},
		"getDbType": func() string {
			return strings.ToLower(config.Get().Db.Type)
		},
		"getCacheBuster": func() string {
			cfg := config.Get()
			if v := config.Get().Version; v != "dev" {
				return v
			}
			return cfg.AppStartTimestamp()
		},
		"htmlSafe": func(html string) template.HTML {
			return template.HTML(html)
		},
		"urlSafe": func(s string) template.URL {
			return template.URL(s)
		},
		"cssSafe": func(s string) template.CSS {
			return template.CSS(s)
		},
		"avatarUrlTemplate": func() string {
			return config.Get().App.AvatarURLTemplate
		},
		"defaultWakatimeUrl": func() string {
			return config.WakatimeApiUrl
		},
	}
}

func typeName(t uint8) string {
	if t == models.SummaryProject {
		return "projeto"
	}
	if t == models.SummaryLanguage {
		return "linguagem"
	}
	if t == models.SummaryEditor {
		return "editor"
	}
	if t == models.SummaryOS {
		return "sistema operacional"
	}
	if t == models.SummaryMachine {
		return "máquina"
	}
	if t == models.SummaryLabel {
		return "etiqueta"
	}
	if t == models.SummaryBranch {
		return "branch"
	}
	if t == models.SummaryEntity {
		return "entidade"
	}
	if t == models.SummaryCategory {
		return "categoria"
	}
	return "desconhecido"
}

func loadTemplates() {
	// Use local file system when in 'dev' environment, go embed file system otherwise
	templateFs := config.ChooseFS("views", views.TemplateFiles)
	if tpls, err := utils.LoadTemplates(templateFs, DefaultTemplateFuncs()); err == nil {
		templates = tpls
	} else {
		panic(err)
	}
}

func defaultErrorRedirectTarget() string {
	return config.Get().Server.BasePath + "/"
}

func add(i, j int) int {
	return i + j
}

func mulF64(i, j float64) float64 {
	return i * j
}

func translateInterval(label string) string {
	replacer := strings.NewReplacer(
		"Last 7 Days from Yesterday", "Últimos 7 Dias a partir de Ontem",
		"Last 7 Days", "Últimos 7 Dias",
		"Last 14 Days", "Últimos 14 Dias",
		"Last 30 Days", "Últimos 30 Dias",
		"Last 24 Hours", "Últimas 24 Horas",
		"Last 6 Months", "Últimos 6 Meses",
		"Last 12 Months", "Últimos 12 Meses",
		"This Week", "Esta Semana",
		"Last Week", "Semana Passada",
		"This Month", "Este Mês",
		"Last Month", "Mês Passado",
		"This Year", "Este Ano",
		"Yesterday", "Ontem",
		"Today", "Hoje",
		"All Time", "Todo o Período",
	)
	return replacer.Replace(label)
}

func translateAlert(msg string) string {
	lower := strings.ToLower(strings.TrimSpace(msg))
	switch lower {
	case "unauthorized", "401 unauthorized":
		return "não autorizado (faça login para continuar)"
	case "400 bad request":
		return "requisição inválida"
	case "404 not found":
		return "não encontrado"
	case "500 internal server error":
		return "erro interno do servidor"
	default:
		return msg
	}
}
