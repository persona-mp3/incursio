package incursioclient

import (
	"fmt"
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

func ExecuteJob(job Job) (logPath string, err error) {
	log.Printf(
		`executing job: %s
		 stored_on: %s,
		 commands: %+v, 
		 toolchain: %+v

		`,
		job.JobName, job.GithubUrl, []string(job.Commands), []string(job.ToolChain))
	log.Printf("%+v\n\n", job)

	container, err := NewContainer(job)

	if err != nil {
		return "", err
	}

	if err := container.Spawn(); err != nil {
		return "", err
	}

	if err := container.ExecuteJob(); err != nil {
		return "", err
	}

	fmt.Printf("\n\n")
	return container.ArtefactPath, nil
}
