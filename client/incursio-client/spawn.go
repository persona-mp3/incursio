package incursioclient

import (
	pq "github.com/lib/pq"
	"log"
	"time"
)

type Job struct {
	JobId       uint           `db:"job_id"`
	JobName     string         `db:"job_name"`
	GithubUrl   string         `db:"github_url"`
	Commands    pq.StringArray `db:"commands"`
	ToolChain   pq.StringArray `db:"toolchain"`
	ShouldRetry bool           `db:"should_retry"`

	RegisteredAt time.Time `db:"registered_at"`
}

// TODO: agent containers should have the defaults installed
// - git

func ExecuteJob(job Job) JobStatusResponse {
	resp := JobStatusResponse{}
	container, err := NewContainer(job)
	if err != nil {
		resp.Error = err.Error()
		resp.JobStatus = StatusFailed
		return resp
	}

	err = container.Spawn()
	if err != nil {
		resp.Error = err.Error()
		resp.JobStatus = StatusFailed
		return resp
	}

	log.Printf("new container spawned: %s\n", container.Name)

	stats, err := container.ExecuteJob()
	resp.ArtefactPath = container.ArtefactPath
	resp.JobStatus = stats
	return resp
}
