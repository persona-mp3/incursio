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
}

await create_new_job()
