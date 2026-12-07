package github.persona.mp3.incursio.dto;

import com.fasterxml.jackson.annotation.JsonProperty;
import jakarta.validation.constraints.NotNull;
import lombok.Data;

@Data
public class JobStatusRequest {
	@JsonProperty(value = "machine_id")
	public Long machineId;

	@JsonProperty(value = "job_id")
	public Long jobId;

	@NotNull
	@JsonProperty(value = "artefact_path")
	public String artefactPath;

	@JsonProperty(value = "job_status")
	@NotNull
	public JobStatus jobStatus;

	@JsonProperty(value = "error")
	public String error;
}
