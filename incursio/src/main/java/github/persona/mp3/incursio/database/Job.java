package github.persona.mp3.incursio.database;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;
import org.hibernate.annotations.Audited.Table;

@Data
@NoArgsConstructor
@Builder
@AllArgsConstructor
@Entity
@Table(name = "jobs")
public class Job {
	@Id
	@GeneratedValue(strategy = GenerationType.AUTO)
	@Column(name = "job_id")
	private Long jobId;

	@Column(name = "job_name")
	private String jobName;

	@Column(name = "github_url")
	private String githubUrl;

	private String[] commands;

	private String[] toolchain;

	@Column(name = "should_retry")
	private int shouldRetry;

	@Column(name = "registered_at")
	private java.time.Instant registeredAt;

}
