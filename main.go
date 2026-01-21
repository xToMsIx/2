package main

import (
	"fmt"
	"labfs/apts"
	"labfs/data"
	"labfs/fuzzy"
	"log"
	"net/http"
	"strconv"
)

// ZADANIE 3:
var (
	bestSystem   *fuzzy.FuzzySystem
	apartmentsDB []apts.Apartment
	samplesDB    []*data.Sample[apts.Apartment]
)

func main() {
	// ZADANIE 1: Obliczanie MAE na 4000 próbkach
	apartmentsDB = apts.LoadData("data/apts.txt")
	samplesDB, _, _, _ := data.ToSamples(apartmentsDB)

	// ZADANIE 2: Optymalizacja genetyczna
	/*
		creator := fuzzy.TSKConstructor(mins, maxs, inputs, 5, 12)
		fmt.Println("\n=== OPTYMALIZACJA GENETYCZNA ===")
		opt := ga.NewOptimizer(creator, samplesDB)
		system := opt.Optimize(150)
		err := system.Save("best_system.txt")
		if err != nil {
			fmt.Printf("Błąd zapisu: %v\n", err)
		} else {
			fmt.Println("System zapisany do: best_system.txt")
		}
	*/

	// ZADANIE 2: Wczytanie zapisanego systemu
	var err error
	bestSystem, err = fuzzy.Load("best_system.txt")
	if err != nil {
		log.Fatal("Błąd wczytywania: ", err)
	}

	// ZADANIE 1
	N := 4000
	if N > len(samplesDB) {
		N = len(samplesDB)
	}
	sumaDifferenc := 0.0
	for i := 0; i < N; i++ {
		sysout := bestSystem.Predict(samplesDB[i].Inputs)
		datout := samplesDB[i].Output
		roznica := datout - sysout
		if roznica < 0 {
			roznica = -roznica
		}
		sumaDifferenc += roznica
	}
	MAE := sumaDifferenc / float64(N)
	fmt.Printf("MAE: %.2f zł (N=%d)\n", MAE, N)

	// ZADANIE 3:
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/apartment/", handleApartment)
	fmt.Println("Serwer: http://localhost:9000")
	log.Fatal(http.ListenAndServe(":9000", nil))
}

// ZADANIE 3:
func handleHome(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>System Predykcji Cen</title>
    <style>
        body { font-family: Arial; margin: 20px; background: #f0f0f0; }
        .box { background: white; padding: 20px; margin: 10px 0; border: 1px solid #ddd; }
        input { padding: 8px; font-size: 14px; }
        button { padding: 8px 15px; background: #4CAF50; color: white; border: none; cursor: pointer; }
    </style>
</head>
<body>
    <h1>System Predykcji Cen Apartamentów</h1>
    <div class="box">
        <p>MAE: 1465.13 zł | Apartamentów: ` + strconv.Itoa(len(apartmentsDB)) + `</p>
    </div>
    <div class="box">
        <form onsubmit="event.preventDefault(); window.location.href='/apartment/' + document.getElementById('id').value;">
            <label>ID apartamentu (1-` + strconv.Itoa(len(apartmentsDB)) + `):</label><br>
            <input type="number" id="id" min="1" max="` + strconv.Itoa(len(apartmentsDB)) + `" value="1" required>
            <button type="submit">Zobacz</button>
        </form>
    </div>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// ZADANIE 3: Handler dla apartamentu z predykcją ceny
func handleApartment(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/apartment/"):]
	if idStr == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 || id > len(apartmentsDB) {
		http.Error(w, "Nieprawidłowe ID", http.StatusBadRequest)
		return
	}

	apt := apartmentsDB[id-1]
	sample := samplesDB[id-1]
	predictedPrice := bestSystem.Predict(sample.Inputs)
	realPrice := sample.Output
	difference := realPrice - predictedPrice
	if difference < 0 {
		difference = -difference
	}

	html := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Apartament ` + strconv.Itoa(id) + `</title>
    <style>
        body { font-family: Arial; margin: 20px; background: #f0f0f0; }
        .box { background: white; padding: 20px; margin: 10px 0; border: 1px solid #ddd; }
        table { width: 100%; border-collapse: collapse; }
        td { padding: 8px; border-bottom: 1px solid #eee; }
        .price { font-size: 24px; font-weight: bold; color: #2196F3; }
        .nav { text-align: center; margin-top: 20px; }
        a { color: #4CAF50; text-decoration: none; margin: 0 10px; }
    </style>
</head>
<body>
    <h1>Apartament #` + strconv.Itoa(id) + `</h1>
    <a href="/">← Strona główna</a>
    
    <div class="box">
        <h3>Dane apartamentu</h3>
        <table>
            <tr><td>Rok budowy</td><td>` + strconv.Itoa(apt.Year) + `</td></tr>
            <tr><td>Wiek</td><td>` + strconv.Itoa(apt.Age) + ` lat</td></tr>
            <tr><td>Powierzchnia</td><td>` + strconv.Itoa(apt.Area) + ` m²</td></tr>
            <tr><td>Piętro</td><td>` + strconv.Itoa(apt.Floor) + `</td></tr>
            <tr><td>Parking</td><td>` + strconv.Itoa(apt.Parking) + `</td></tr>
            <tr><td>Odległość do autobusu</td><td>` + strconv.Itoa(apt.Bus) + ` m</td></tr>
            <tr><td>Odległość do metra</td><td>` + strconv.Itoa(apt.Metro) + ` m</td></tr>
            <tr><td>Lokalizacja</td><td>` + strconv.Itoa(apt.Location) + `</td></tr>
            <tr><td>Parki w okolicy</td><td>` + strconv.Itoa(apt.Parks) + `</td></tr>
            <tr><td>Szkoły w okolicy</td><td>` + strconv.Itoa(apt.Schools) + `</td></tr>
        </table>
    </div>

    <div class="box">
        <h3>Predykcja ceny</h3>
        <table>
            <tr><td>Cena rzeczywista</td><td class="price">` + fmt.Sprintf("%.0f", realPrice) + ` zł</td></tr>
            <tr><td>Cena przewidziana</td><td class="price">` + fmt.Sprintf("%.0f", predictedPrice) + ` zł</td></tr>
            <tr><td>Różnica</td><td>` + fmt.Sprintf("%.0f", difference) + ` zł</td></tr>
        </table>
    </div>

    <div class="nav">
        <a href="/apartment/` + strconv.Itoa(id-1) + `"` + func() string {
		if id <= 1 {
			return ` style="pointer-events:none;color:#ccc;"`
		}
		return ""
	}() + `>← Poprzedni</a>
        <a href="/apartment/` + strconv.Itoa(id+1) + `"` + func() string {
		if id >= len(apartmentsDB) {
			return ` style="pointer-events:none;color:#ccc;"`
		}
		return ""
	}() + `>Następny →</a>
    </div>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}
