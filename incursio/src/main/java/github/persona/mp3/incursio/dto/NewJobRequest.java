package github.persona.mp3.incursio.dto;

import com.fasterxml.jackson.annotation.JsonProperty;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.NotNull;
import lombok.Data;

@Data
public class NewJobRequest {
	@JsonProperty(value = "job_name")
	@NotNull
	public String jobName;

	@JsonProperty(value = "github_url")
	@NotNull
	@NotEmpty
	public String githubUrl;

	@NotNull
	public String[] commands;

	@NotNull
	public String[] toolchain;

	// should be 0 or 1
	@JsonProperty(value = "should_retry")
	public int shouldRetry;
}

// [12:56] devv::incursioo (main) | docker exec -it incursio-container psql -U
// incursio
