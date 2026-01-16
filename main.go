package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

const apiBase = "http://localhost:3000/api"

// -------------------- Data Types -----------------------

type Specification struct {
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}

type CarModel struct {
	ID             int           `json:"id"`
	Name           string        `json:"name"`
	ManufacturerID int           `json:"manufacturerId"`
	CategoryID     int           `json:"categoryId"`
	Year           int           `json:"year"`
	Specifications Specification `json:"specifications"`
	Image          string        `json:"image"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CarModelView struct {
	CarModel
	Manufacturer Manufacturer
	Category     Category
}

type PageData struct {
	Models        []CarModelView
	Manufacturers []Manufacturer
	Categories    []Category
	Error         string
}

// -------------------- Event System -----------------------

type Event struct {
	Name string
	Data string
}

var eventChan = make(chan Event, 100)

func startEventSystem() {
	go func() {
		for event := range eventChan {
			log.Println("[Event]", event.Name, "=>", event.Data)
		}
	}()
}

// -------------------- Utility Functions -----------------------

func fetchJSON(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(target)
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}

func render500(w http.ResponseWriter) {
	tmpl := template.Must(template.ParseFiles("templates/500.html"))
	w.WriteHeader(http.StatusInternalServerError)
	tmpl.Execute(w, nil)
}

// -------------------- Handlers -----------------------

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "Method not allowed")
		return
	}

	var models []CarModel
	var manufacturers []Manufacturer
	var categories []Category

	err1 := fetchJSON(apiBase+"/models", &models)
	err2 := fetchJSON(apiBase+"/manufacturers", &manufacturers)
	err3 := fetchJSON(apiBase+"/categories", &categories)

	if err1 != nil || err2 != nil || err3 != nil {
		log.Println("Error loading homepage data")
		render500(w)
		return
	}

	manuMap := make(map[int]Manufacturer)
	for _, m := range manufacturers {
		manuMap[m.ID] = m
	}

	catMap := make(map[int]Category)
	for _, c := range categories {
		catMap[c.ID] = c
	}

	filterManu := r.URL.Query().Get("manufacturer")
	filterCat := r.URL.Query().Get("category")

	var modelViews []CarModelView
	for _, m := range models {
		if filterManu != "" && filterManu != itoa(m.ManufacturerID) {
			continue
		}
		if filterCat != "" && filterCat != itoa(m.CategoryID) {
			continue
		}
		modelViews = append(modelViews, CarModelView{
			CarModel:     m,
			Manufacturer: manuMap[m.ManufacturerID],
			Category:     catMap[m.CategoryID],
		})
	}

	data := PageData{
		Models:        modelViews,
		Manufacturers: manufacturers,
		Categories:    categories,
	}

	tmpl := template.Must(template.ParseFiles("templates/index.html"))
	tmpl.Execute(w, data)
}

func detailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "Method not allowed")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing id", http.StatusBadRequest)
		return
	}

	var model CarModel
	if err := fetchJSON(apiBase+"/models/"+id, &model); err != nil {
		render500(w)
		return
	}

	var manufacturers []Manufacturer
	var categories []Category

	err1 := fetchJSON(apiBase+"/manufacturers", &manufacturers)
	err2 := fetchJSON(apiBase+"/categories", &categories)

	if err1 != nil || err2 != nil {
		log.Println("Error loading detail page data:")
		render500(w)
		return
	}

	var manu Manufacturer
	for _, m := range manufacturers {
		if m.ID == model.ManufacturerID {
			manu = m
			break
		}
	}

	var cat Category
	for _, c := range categories {
		if c.ID == model.CategoryID {
			cat = c
			break
		}
	}

	eventChan <- Event{
		Name: "ModelViewed",
		Data: fmt.Sprintf("Model ID: %s (%s, %d)", id, model.Name, model.Year),
	}

	view := CarModelView{
		CarModel:     model,
		Manufacturer: manu,
		Category:     cat,
	}

	tmpl := template.Must(template.ParseFiles("templates/detail.html"))
	tmpl.Execute(w, view)
}

func compareHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ids := r.URL.Query()["ids"]

	if len(ids) < 2 {
		http.Error(w, "Please select at least two models", http.StatusBadRequest)
		return
	}

	var manufacturers []Manufacturer
	var categories []Category

	if err := fetchJSON(apiBase+"/manufacturers", &manufacturers); err != nil {
		render500(w)
		return
	}
	if err := fetchJSON(apiBase+"/categories", &categories); err != nil {
		render500(w)
		return
	}

	manuMap := make(map[int]Manufacturer)
	for _, m := range manufacturers {
		manuMap[m.ID] = m
	}

	catMap := make(map[int]Category)
	for _, c := range categories {
		catMap[c.ID] = c
	}

	var views []CarModelView

	for _, id := range ids {
		var model CarModel
		if err := fetchJSON(apiBase+"/models/"+id, &model); err != nil {
			render500(w)
			return
		}

		views = append(views, CarModelView{
			CarModel:     model,
			Manufacturer: manuMap[model.ManufacturerID],
			Category:     catMap[model.CategoryID],
		})
	}

	tmpl := template.Must(template.ParseFiles("templates/compare.html"))
	tmpl.Execute(w, views)
}

// -------------------- Main -----------------------

func main() {
	log.SetFlags(0)
	startEventSystem()

	// ✅ THIS IS THE IMPORTANT LINE (STATIC FILES)
	http.Handle("/static/",
		http.StripPrefix("/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	http.HandleFunc("/", handler)
	http.HandleFunc("/detail", detailHandler)
	http.HandleFunc("/compare", compareHandler)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
