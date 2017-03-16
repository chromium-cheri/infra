package hello

import (
	"html/template"
	"net/http"
	"time"
)

type Service struct {
	Name string
	SLA  string
}

type NonSLAService struct {
	Name string
}

type Services struct {
	SLAServices    []Service
	NonSLAServices []NonSLAService
}

type PageData struct {
	AllServices Service
	Dates       []string
}

var templates = template.Must(template.ParseGlob("templates/*"))

func init() {
	http.HandleFunc("/", dashboard)
}

func dashboard(w http.ResponseWriter, r *http.Request) {
	services := make([]Service, 2)
	services[0] = Service{Name: "Monorail", SLA: "http://www.google.com"}
	services[1] = Service{Name: "Sheriff-O-Matic", SLA: "http://www.google.com"}

	nonSLAServices := make([]NonSLAService, 2)
	nonSLAServices[0] = NonSLAService{Name: "Commit Queue"}
	nonSLAServices[1] = NonSLAService{Name: "Code Search"}

	allServices := Services{SLAServices: services, NonSLAServices: nonSLAServices}
	dates = time.Now().Format("2006-01-12")

	if err := templates.ExecuteTemplate(w, "dash_template.html", allServices); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
