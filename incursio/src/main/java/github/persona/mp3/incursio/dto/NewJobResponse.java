package github.persona.mp3.incursio.dto;

import com.fasterxml.jackson.annotation.JsonProperty;
import lombok.Builder;

@Builder
public class NewJobResponse {
	@JsonProperty(value = "job_id")
	public Long jobId;
	@JsonProperty(value = "job_status")
	public JobStatus status;
}

// docker exec -it incursio-container psql -U incursio
