package main

import (
	"encoding/json"
	"energy-calculator/calculator"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func main() {
	tmpl, err := template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", indexHandler(tmpl))
	http.HandleFunc("/calculate", calculateHandler(tmpl))
	http.HandleFunc("/compare", compareHandler(tmpl))
	http.HandleFunc("/api/calculate", apiCalculateHandler)
	http.HandleFunc("/api/compare", apiCompareHandler)

	log.Println("Сервер запущено на http://localhost:8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func indexHandler(tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_ = tmpl.ExecuteTemplate(w, "index.html", nil)
	}
}

func calculateHandler(tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		in := calculator.ConsumptionInput{
			PowerW:       parseFloat(r.FormValue("power")),
			HoursPerDay:  parseFloat(r.FormValue("hours")),
			DaysPerMonth: parseFloat(r.FormValue("days")),
			Tariff:       parseFloat(r.FormValue("tariff")),
		}

		if in.DaysPerMonth == 0 {
			in.DaysPerMonth = 30
		}
		if in.Tariff == 0 {
			in.Tariff = 2.64 // орієнтовний тариф 2024
		}

		result := calculator.Calculate(in)

		data := map[string]interface{}{
			"Input":  in,
			"Result": result,
		}
		_ = tmpl.ExecuteTemplate(w, "result.html", data)
	}
}

func compareHandler(tmpl *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		in := calculator.CompareInput{
			PowerOld:      parseFloat(r.FormValue("power_old")),
			PowerNew:      parseFloat(r.FormValue("power_new")),
			HoursPerDay:   parseFloat(r.FormValue("hours")),
			DaysPerMonth:  parseFloat(r.FormValue("days")),
			Tariff:        parseFloat(r.FormValue("tariff")),
		}
		priceDiff := parseFloat(r.FormValue("price_diff"))

		if in.DaysPerMonth == 0 {
			in.DaysPerMonth = 30
		}
		if in.Tariff == 0 {
			in.Tariff = 2.64
		}

		result := calculator.Compare(in, priceDiff)

		data := map[string]interface{}{
			"Input":  in,
			"Result": result,
			"PriceDiff": priceDiff,
		}
		_ = tmpl.ExecuteTemplate(w, "compare_result.html", data)
	}
}

func apiCalculateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method == http.MethodPost {
		r.ParseForm()
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Метод не підтримується"})
		return
	}

	in := calculator.ConsumptionInput{
		PowerW:       parseFloat(getParam(r, "power")),
		HoursPerDay:  parseFloat(getParam(r, "hours")),
		DaysPerMonth: parseFloat(getParam(r, "days")),
		Tariff:       parseFloat(getParam(r, "tariff")),
	}
	if in.DaysPerMonth == 0 {
		in.DaysPerMonth = 30
	}
	if in.Tariff == 0 {
		in.Tariff = 2.64
	}

	result := calculator.Calculate(in)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"input":  in,
		"result": result,
	})
}

func apiCompareHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method == http.MethodPost {
		r.ParseForm()
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Метод не підтримується"})
		return
	}

	in := calculator.CompareInput{
		PowerOld:     parseFloat(getParam(r, "power_old")),
		PowerNew:     parseFloat(getParam(r, "power_new")),
		HoursPerDay:  parseFloat(getParam(r, "hours")),
		DaysPerMonth: parseFloat(getParam(r, "days")),
		Tariff:       parseFloat(getParam(r, "tariff")),
	}
	priceDiff := parseFloat(getParam(r, "price_diff"))

	if in.DaysPerMonth == 0 {
		in.DaysPerMonth = 30
	}
	if in.Tariff == 0 {
		in.Tariff = 2.64
	}

	result := calculator.Compare(in, priceDiff)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"input": in, "result": result, "price_diff": priceDiff,
	})
}

func getParam(r *http.Request, name string) string {
	if v := r.URL.Query().Get(name); v != "" {
		return v
	}
	return r.FormValue(name)
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}
