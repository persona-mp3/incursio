const INCURSIO = "http://localhost:8080/v1/incursio"

async function create_new_job() {
	const endpoint = `${INCURSIO}/new-job`
	const body = {
		job_name: "testing incursio",
		github_url: "https://github.com/persona-mp3/bunshin.git",
		toolchain: ["rustc", "cargo"],
		commands: ["cargo clean install", "cargo build", "cargo run --bin lacrosse"],
		should_retry: 0,
	}

	const request = await fetch(endpoint, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(body)
	})

	const response = await request.json()
	console.log(response)
	return response
}

async function job_status(job_info) {
	const { job_id, job_status } = job_info
	const endpoint = `${INCURSIO}/status?id=${job_id}`
	const request = await fetch(endpoint, {
		method: "GET",
		headers: { "Content-Type": "application/json" },
	})
	const response = await request.json()
	console.log("initial-status: ", job_status)
	console.log("response", response)
	return response

}

// const job_info = await create_new_job();
const current_status = await job_status(job_info)
