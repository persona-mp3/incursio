package incursioclient

type Status int

const (
	StatusFailed Status = iota
	StatusSuccess
	StatusStopped
)

type JobStatusResponse struct {
	MachineId    string `json:"machine_id"`
	JobId        uint   `json:"job_id"`
	JobStatus    Status `json:"job_status"`
	ArtefactPath string `json:"artefact_path"`
	Error        string `json:"error"`
}

type Response struct {
	Reason   string `json:"reason"`
	Endpoint string `json:"endpoint"`
}
