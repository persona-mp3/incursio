package github.persona.mp3.incursio.controllers;

import github.persona.mp3.incursio.dto.JobStatus;
import github.persona.mp3.incursio.dto.NewJobRequest;
import github.persona.mp3.incursio.dto.NewJobResponse;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import lombok.extern.log4j.Log4j2;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

@Log4j2
@RestController
@RequiredArgsConstructor
public class NewJob {
	@PostMapping("/v1/incursio/new-job")
	public NewJobResponse createNewJob(@Valid @RequestBody NewJobRequest req) {
		NewJobResponse response = new NewJobResponse();
		response.jobId = 1L;
		response.status = JobStatus.PENDING;
		log.debug("request_recvd:: {}", req);
		return response;
	}
}
