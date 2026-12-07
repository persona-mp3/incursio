package main

import (
	incursioclient "client/incursio-client"
	// "database/sql"
	"fmt"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"log"
	"net/http"
)

func hello(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "hello\n")
}

func headers(w http.ResponseWriter, req *http.Request) {

	for name, headers := range req.Header {
		for _, h := range headers {
			fmt.Fprintf(w, "%v: %v\n", name, h)
		}
	}
}

const (
	HOST     = "localhost"
	PORT     = "5432"
	USER     = "incursio"
	PASSWORD = "incursio"
	DB_NAME  = "incursio"
)

func receieveJobs(w http.ResponseWriter, req *http.Request) {
	log.Println("recvd  new job from incursio, drawing from database")
	log.Println("creating connection to database")
	info := fmt.Sprintf("user=%s dbname=%s password=%s sslmode=disable", USER, PASSWORD, DB_NAME)
	conn, err := sqlx.Connect("postgres", info)
	if err != nil {
		log.Println("could not open database: ", err)
		return
	}

	rows, err := conn.Queryx("select * from incursio.jobs;")
	if err != nil {
		log.Println("query to db failed", err)
	}

	for rows.Next() {

		job := incursioclient.Job{}
		if err := rows.StructScan(&job); err != nil {
			log.Println("failed to scan db details: ", err)
		}
		incursioclient.ExecuteJob(job)
	}

}

func receieveHeartbeat(w http.ResponseWriter, req *http.Request) {
}

func main() {

	http.HandleFunc("/hello", hello)
	http.HandleFunc("/headers", headers)
	http.HandleFunc("/execute", receieveJobs)

	log.Println("starting incursioclient on 8090")

	http.ListenAndServe(":8090", nil)
}
