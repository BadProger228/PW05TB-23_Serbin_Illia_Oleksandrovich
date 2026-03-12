package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type Result struct {
	Text string
}

var wi = []float64{0.01, 0.07, 0.015, 0.02, 0.03 * 6}
var tvi = []float64{30, 10, 100, 15, 2}

const (
	Pm = 5120.0
	Tm = 6451.0
)

func main() {

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/calculate", calculateHandler)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func render(w http.ResponseWriter, data any) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, data)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	render(w, nil)
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {

	wv, _ := strconv.ParseFloat(r.FormValue("w"), 64)
	tw, _ := strconv.ParseFloat(r.FormValue("tw"), 64)
	kp, _ := strconv.ParseFloat(r.FormValue("kp"), 64)
	Zpera, _ := strconv.ParseFloat(r.FormValue("Zpera"), 64)
	Zperp, _ := strconv.ParseFloat(r.FormValue("Zperp"), 64)

	wos := calculateWos()
	twos := calculateTwos()
	kaos := calculateKaos()
	kpos := calculateKpos()
	wdk := calculateWdk()
	wds := calculateWds()
	mwneda := calculateMWneda(tw, wv)
	mwnedp := calculateMWnedp(kp)
	mzper := calculateMZper(Zpera, Zperp, tw, wv, kp)

	result := fmt.Sprintf(
		`Частота відмов одноколової системи: %.3f рік⁻¹
Середня тривалість відновлення: %.1f год
Коефіцієнт аварійного простою: %.5f
Коефіцієнт планового простою: %.5f
Частота відмов двох кіл: %.5f рік⁻¹
Частота відмов двоколової системи: %.4f рік⁻¹
М(Wнед.а): %.2f кВт·год
М(Wнед.п): %.2f кВт·год
М(Зпер): %.2f грн`,
		wos, twos, kaos, kpos, wdk, wds, mwneda, mwnedp, mzper)

	render(w, Result{Text: result})
}

func calculateWos() float64 {
	sum := 0.0
	for _, v := range wi {
		sum += v
	}
	return sum
}

func calculateTwos() float64 {
	sum := 0.0
	for i := range wi {
		sum += wi[i] * tvi[i]
	}
	return sum / calculateWos()
}

func calculateKaos() float64 {
	return (calculateWos() * calculateTwos()) / 8760
}

func calculateKpos() float64 {
	return 1.2 * (43.0 / 8760.0)
}

func calculateWdk() float64 {
	return 2 * calculateWos() * (calculateKaos() + calculateKpos())
}

func calculateWds() float64 {
	return calculateWdk() + 0.02
}

func calculateMWneda(tw, w float64) float64 {
	return w * tw * Pm * Tm
}

func calculateMWnedp(kp float64) float64 {
	return kp * Pm * Tm
}

func calculateMZper(Zpera, Zperp, tw, w, kp float64) float64 {
	return Zpera*calculateMWneda(tw, w) + Zperp*calculateMWnedp(kp)
}
