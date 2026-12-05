package github.persona.mp3.incursio.controllers;

import static github.persona.mp3.jooq.tables.Jobs.JOBS;
import static github.persona.mp3.jooq.tables.Schedule.SCHEDULE;

import github.persona.mp3.incursio.dto.JobStatus;
import github.persona.mp3.incursio.dto.NewJobRequest;
import github.persona.mp3.incursio.dto.NewJobResponse;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import lombok.extern.log4j.Log4j2;
import org.jooq.DSLContext;
import org.springframework.http.HttpStatusCode;
import org.springframework.http.ResponseEntity;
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

		NewJobResponse response = NewJobResponse
				.builder().jobId(jobId).status(JobStatus.PENDING)
				.build();

		return response;
	}

	@GetMapping("/status")
	public ResponseEntity<JobStatus> statusOnJob(@RequestParam Long id) {
		// TODO: Need to revise the table because someone could immediately register
		// a job and want to check it status, but we might not have it scheulded at the
		// moment, thereby returning null
		JobStatus stats = dslContext.select(SCHEDULE.STATUS)
				.from(SCHEDULE)
				.where(SCHEDULE.JOB_ID.eq(id)).fetchOneInto(JobStatus.class);
		log.info("result: {}", stats);
		if (stats == null) {
			return ResponseEntity.status(HttpStatusCode.valueOf(404)).build();
		}
		return ResponseEntity.ok().body(stats);

	}
}
