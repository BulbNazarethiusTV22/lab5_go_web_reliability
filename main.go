package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type PageData struct {
	Values map[string]string
	Result string
	Error  string
}

var tpl = template.Must(template.ParseFiles("templates/index.html"))

func parseFloat(value string) (float64, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", "."))
	return strconv.ParseFloat(value, 64)
}

func handler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Values: map[string]string{
			"tboc":   "",
			"woc":    "",
			"zpera":  "",
			"zperp":  "",
		},
	}

	if r.Method == http.MethodPost {
		data.Values["tboc"] = r.FormValue("tboc")
		data.Values["woc"] = r.FormValue("woc")
		data.Values["zpera"] = r.FormValue("zpera")
		data.Values["zperp"] = r.FormValue("zperp")

		tboc, err1 := parseFloat(data.Values["tboc"])
		woc, err2 := parseFloat(data.Values["woc"])
		zpera, err3 := parseFloat(data.Values["zpera"])
		zperp, err4 := parseFloat(data.Values["zperp"])

		if err1 != nil || err2 != nil || err3 != nil || err4 != nil || tboc <= 0 || woc <= 0 || zpera <= 0 || zperp <= 0 {
			data.Error = "Помилка введення даних. Перевірте, що всі значення є додатними числами."
			_ = tpl.Execute(w, data)
			return
		}

		kaoc := woc * tboc / 8760.0
		kpoc := 1.2 * 43.0 / 8760.0
		wdk := 2.0 * woc * (kaoc + kpoc)
		wdc := wdk + 0.02

		wneda := 0.01 * 45.0 / 1000.0 * 5.12 * 1000.0 * 6451.0
		wnedp := 4.0 * 5.12 * 6451.0
		zper := wneda*zpera + wnedp*zperp

		data.Result = fmt.Sprintf(`Коефіцієнт аварійного простою одноколової системи = %.2f * 10^(-4)
Коефіцієнт планового простою одноколової системи = %.2f * 10^(-4)
Частота відмов одночасно двох кіл двоколової системи = %.2f * 10^(-4)
Частота відмов двоколової системи з урахуванням секційного вимикача = %.4f

Математичне сподівання аварійного недовідпущення електроенергії = %.2f кВт*год
Математичне сподівання планового недовідпущення електроенергії = %.2f кВт*год

Математичне сподівання збитків від переривання електропостачання = %.2f грн`,
			kaoc*10000.0,
			kpoc*10000.0,
			wdk*10000.0,
			wdc,
			wneda,
			wnedp,
			zper,
		)
	}

	_ = tpl.Execute(w, data)
}

func main() {
	http.HandleFunc("/", handler)

	fmt.Println("Server started at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil && err != http.ErrServerClosed {
		fmt.Println("Server error:", err)
	}
}

// Невелика заглушка, щоб math точно не вважався невикористаним у разі змін.
var _ = math.Sqrt
