package main

import (
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"
	"text/template"

	"github.com/go-playground/form/v4"
	_ "github.com/go-sql-driver/mysql"
	"snippetbox.jesseamos.net/internal/models"
)

type applicatiion struct {
	infoLog       *log.Logger
	errorLog      *log.Logger
	Snippet       *models.SnippetModel
	templateCache map[string]*template.Template
	formDecoder   *form.Decoder
}

func main() {
	addr := flag.String("addr", ":4000", "HTTP network address")
	dns := flag.String("dns", "web:jesse@/snippetbox?parseTime=true", "MySql data source")
	flag.Parse()
	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	db, err := openDB(*dns)
	if err != nil {
		errorLog.Fatal(err)
	}
	defer db.Close()
	templateCache, err := newTemplateCache()
	formDecoder := form.NewDecoder()
	if err != nil {
		errorLog.Fatal(err)
	}
	app := &applicatiion{
		infoLog:       infoLog,
		errorLog:      errorLog,
		Snippet:       &models.SnippetModel{DB: db},
		templateCache: templateCache,
		formDecoder:   formDecoder,
	}

	infoLog.Printf("Starting server on %s", *addr)
	srv := &http.Server{Addr: *addr, Handler: app.routes(), ErrorLog: errorLog}
	err = srv.ListenAndServe()
	errorLog.Fatal(err)
}

func openDB(dns string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dns)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
