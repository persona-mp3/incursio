package incursioclient

import (
	"fmt"
	"log"
)

type container struct {
	Name         string
	ArtefactPath string
	Job          Job
}

func NewContainer(j Job) (*container, error) {
	artefactPath, err := createArtefactDest(j.JobName)
	if err != nil {
		return nil, err
	}
	return &container{
		Name:         fmt.Sprintf("icurclient-%s_%d", j.JobName, j.JobId),
		ArtefactPath: artefactPath,
		Job:          j,
	}, nil
}

func (c *container) Spawn() error {
	// actually try to spin up the docker container
	log.Printf("spawning container with name: %s for job: %s_\n", c.Name, c.Job.JobName)
	if err := c.prepareEnvironment(); err != nil {
		return fmt.Errorf("while spawning: %w", err)
	}
	return nil
}

func (c *container) prepareEnvironment() error {
	// not sure they would be any use of this, but something tells me to have it as
	// a placeholder
	return nil
}

func (c *container) ExecuteJob() error {
	defer c.teardown()
	log.Printf("successfully executed job: [%s]::%s\n", c.Name, c.Job.JobName)
	return nil
}

func (c *container) teardown() error {
	log.Printf("done tearing down : [%s]::%s\n", c.Name, c.Job.JobName)
	return nil
}

// createArtefactDest takes the contents that will be used
// to create a path by creating a hash of the contents,
// and a combination of their name for example
//
// createArtefactDest("someJobName", "someJobId") will create a file path
//
// on the agent by searching for the `JOB_DIR_ARTEFACTS` variable
//
//	mkdir JOB_DIR_ARTEFACTS/sha256HashOfsomeJobNameAndsomeJobId/someJobName_someJobId
//
// Techincally these will be uploaded to S3 later on but at the moment, we'll follow this convention

func createArtefactDest(contents ...string) (string, error) {
	_ = contents
	return "", nil
}
