package handlers

import (
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"www-web-golang/models"
)

func Index(w http.ResponseWriter, r *http.Request) {
	data, _ := models.GetAll()
	tmpl := template.Must(template.ParseFiles("views/index.html"))
	tmpl.Execute(w, data)
}

func Create(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("views/form.html"))
	tmpl.Execute(w, nil)
}

func Store(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20)

	// upload file
	file, handler, _ := r.FormFile("image")
	defer file.Close()
	filename := handler.Filename
	f, _ := os.Create(filepath.Join("public/uploads", filename))
	defer f.Close()
	io.Copy(f, file)

	gallery := models.Gallery{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		Date:        r.FormValue("date"),
		Image:       "uploads/" + filename,
	}
	models.Create(gallery)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Edit(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	data, _ := models.GetByID(id)
	tmpl := template.Must(template.ParseFiles("views/form.html"))
	tmpl.Execute(w, data)
}

func Update(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	r.ParseMultipartForm(10 << 20)

	file, handler, _ := r.FormFile("image")
	var filename string

	if handler != nil {
		defer file.Close()
		filename = handler.Filename
		f, _ := os.Create(filepath.Join("public/uploads", filename))
		defer f.Close()
		io.Copy(f, file)
	}

	data := models.Gallery{
		ID:          atoi(id),
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		Date:        r.FormValue("date"),
		Image:       "uploads/" + filename,
	}

	if filename == "" {
		old, _ := models.GetByID(id)
		data.Image = old.Image
	}

	models.Update(data)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	models.Delete(id)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
