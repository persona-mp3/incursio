package github.persona.mp3.incursio.dto;

import com.fasterxml.jackson.annotation.JsonProperty;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.NotNull;
import lombok.Data;
import org.hibernate.validator.constraints.URL;

@Data
public class NewJobRequest {
	@JsonProperty(value = "job_id")
	Long jobId;

	@JsonProperty(value = "job_name")
	@NotNull
	public String jobName;

	@URL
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
