package github.persona.mp3.incursio.controllers;

import static github.persona.mp3.jooq.tables.Jobs.JOBS;

import github.persona.mp3.incursio.dto.JobStatus;
import github.persona.mp3.incursio.dto.NewJobRequest;
import github.persona.mp3.incursio.dto.NewJobResponse;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import lombok.extern.log4j.Log4j2;
import org.jooq.DSLContext;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@Log4j2
@RestController
@RequiredArgsConstructor
@RequestMapping("/v1/incursio")
public class Jobs {
	private final DSLContext dslContext;

	@PostMapping("/new-job")
	public NewJobResponse createNewJob(@Valid @RequestBody NewJobRequest req) {
		log.debug("request_recvd:: {}", req);

		Long jobId = dslContext.insertInto(JOBS)
				.set(JOBS.JOB_NAME, req.jobName)
				.set(JOBS.GITHUB_URL, req.githubUrl)
				.set(JOBS.COMMANDS, req.commands)
				.set(JOBS.TOOLCHAIN, req.toolchain)
				.set(JOBS.SHOULD_RETRY, req.shouldRetry).returningResult(JOBS.JOB_ID)
				.fetchOneInto(Long.class);

		log.info("job  id for new request: {}", jobId);
		NewJobResponse response = NewJobResponse
				.builder().jobId(jobId).status(JobStatus.PENDING)
				.build();

		return response;
	}

	@GetMapping("/status")
	public JobStatus statusOnJob(@RequestParam Long id) {
		return JobStatus.PENDING;
		// dslContext.select(SCHEDULE.STATUS).from(SCHEDULE).w;

	}
}
