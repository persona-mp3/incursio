package main

import (
	"bytes"
	incursioclient "client/incursio-client"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

const (
	// TODO: get these via envs
	HOST       = "localhost"
	PORT       = "5432"
	USER       = "incursio"
	PASSWORD   = "incursio"
	DB_NAME    = "incursio"
	MACHINE_ID = "1001"
)

var (
	psqlConnectionString = fmt.Sprintf("user=%s dbname=%s password=%s sslmode=disable", USER, PASSWORD, DB_NAME)
	getJobByIdQuery      = "SELECT * FROM incursio.jobs WHERE jobs.job_id = $1"
	serverEndpoints      = map[string]string{
		"submitJobStatus": "http://localhost:8080/v1/incursio/job-update",
	}
)

func receieveNewJobById(w http.ResponseWriter, req *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	encoder := json.NewEncoder(w)

	value := req.PathValue("job_id")
	jobId, err := strconv.Atoi(value)
	if err != nil {
		w.WriteHeader(404)
		if err := encoder.Encode(
			incursioclient.Response{Reason: err.Error(), Endpoint: "/v1/incursioclient/execute/{job_id}"},
		); err != nil {
			log.Println("failed to send bad response: ", err)
		}
		return
	}

	log.Println("searching job with id:", jobId)
	conn, err := sqlx.Connect("postgres", psqlConnectionString)
	if err != nil {
		w.WriteHeader(500)
		encoder.Encode(
			incursioclient.Response{Reason: "Could not connect to database", Endpoint: "/v1/incursioclient/execute/{job_id}"},
		)
		log.Println("could not connect to psql: ", err)
		return
	}

	job := incursioclient.Job{}
	if err := conn.Get(&job, getJobByIdQuery, jobId); err != nil {
		w.WriteHeader(500)
		encoder.Encode(
			incursioclient.Response{Reason: "database error", Endpoint: "/v1/incursioclient/execute/{job_id}"},
		)
		log.Println("could not execute query to psql. ", err, getJobByIdQuery)
		return

	}

	if job.JobId == 0 {
		log.Printf("could not find a job with id %d from database\n", jobId)
		w.WriteHeader(404)
		encoder.Encode(
			incursioclient.Response{Reason: fmt.Sprintf("%d not found", jobId), Endpoint: "/v1/incursioclient/execute/{job_id}"},
		)
		return
	}

	go func() {
		resp := incursioclient.ExecuteJob(job)
		resp.MachineId = MACHINE_ID
		resp.JobId = uint(jobId)
		buff, err := json.Marshal(resp)
		if err != nil {
			log.Println("failed to marshall resp ", err, resp)
			return
		}

		endpoint := serverEndpoints["submitJobStatus"]
		req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(buff))
		if err != nil {
			log.Println("could not create request for job status update", err, endpoint)
			return
		}

		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Printf("could not make request to %s. %s\n", endpoint, err)
			return
		}
		log.Printf("sent request to %s. %+v. %+v\n", endpoint, res.StatusCode, res.Body)
		_ = res
	}()

	encoder.Encode(
		incursioclient.Response{Reason: "OK", Endpoint: "/v1/incursioclient/execute/{job_id}"},
	)

}

func receieveHeartbeat(w http.ResponseWriter, req *http.Request) {
}

func main() {

	http.HandleFunc("POST /v1/incursioclient/execute/{job_id}", receieveNewJobById)

	log.Println("starting incursioclient on 8090")

	http.ListenAndServe(":8090", nil)
}
