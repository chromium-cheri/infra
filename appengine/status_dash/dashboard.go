package hello

import (
	"html/template"
	"net/http"
	"time"
)

const (
	RED    = 1
	YELLOW = 2
)

type ChopsService struct {
	Name      string
	SLA       string
	Incidents []Incident
}

type NonSLAService struct {
	Name      string
	Incidents []Incident
}

type Incident struct {
	ID        int
	Open      bool
	StartTime string
	EndTime   string
	Severity  int
}

type PageData struct {
	ChopsServices  []ChopsService
	NonSLAServices []NonSLAService
	Dates          []string
}

var templates = template.Must(template.ParseGlob("templates/*"))

func init() {
	http.HandleFunc("/", dashboard)
}

func dashboard(w http.ResponseWriter, r *http.Request) {

	dates := make([]string, 7)
	for i := 0; i < 7; i++ {
		dates[i] = time.Now().AddDate(0, 0, -i).Format("01/02/2006")
	}
	services, nonSLAServices := makeFakeData()
	pageData := PageData{ChopsServices: services, NonSLAServices: nonSLAServices, Dates: dates}

	if err := templates.ExecuteTemplate(w, "dash_template.html", pageData); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func makeFakeData() (services []ChopsService, nonSLAServices []NonSLAService) {

	incidents := make([]Incident, 3)
	incidents[0] = Incident{ID: 1, Open: false, StartTime: "03/17/2017", EndTime: "03/18/2017", Severity: RED}
	incidents[1] = Incident{ID: 2, Open: false, StartTime: "03/19/2017", EndTime: "03/19/2017", Severity: YELLOW}
	incidents[2] = Incident{ID: 3, Open: true, StartTime: "03/20/2017", EndTime: "", Severity: RED}

	services = make([]ChopsService, 2)
	services[0] = ChopsService{Name: "Monorail", SLA: "http://www.google.com", Incidents: incidents}
	services[1] = ChopsService{Name: "Sheriff-O-Matic", SLA: "http://www.google.com", Incidents: incidents}

	nonSLAServices = make([]NonSLAService, 2)
	nonSLAServices[0] = NonSLAService{Name: "Commit Queue", Incidents: incidents}
	nonSLAServices[1] = NonSLAService{Name: "Code Search", Incidents: incidents}

	return
}
