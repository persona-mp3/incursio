#### 1. Problem Statement

We need to design a Distributed Job Scheduler where users can create jobs that
run immediately, at a specific time, or on a recurring schedule. The system
should assign these jobs to available workers and track their execution
reliably.

The scheduler should support retries, priorities, recurring jobs, and worker
failures. It should prevent duplicate execution, recover from crashes, and
scale to millions of scheduled jobs.

#### 2. System Requirements

Before designing the Distributed Job Scheduler, we need to identify its
functional and non-functional requirements. These requirements define what the
scheduler should do and how reliably it should operate.

Functional Requirements Users 
---

- should be able to create one-time, delayed, and recurring jobs. 
- The system should allow users to specify execution time, priority, and retry policy. 
- Jobs should be assigned to available worker machines for execution. 
- Users should be able to view job status such as SCHEDULED, RUNNING, SUCCESS, or FAILED. 
- Failed jobs should be retried based on the configured retry policy. 
- Users should be able to cancel or pause scheduled jobs. 
- The system should track job execution history and results. 
- Recurring jobs should run automatically according to their configured schedule.


^^^ stolen from geeks4geeks coulD

endpoints
---
#### new job
 POST localhost:9090/v1/incursio/new
  request: 
    name: testing out incursio
    github_url: https://github.com/persona-mp3/bunshin.git
    commands: ["cargo install", "cargo test", "bash tester.sh"]
    
  response:
    - current_status:: ENUM :: PENDING, RUNNING, FAILED, SUCCESS
    - id:: LONG

### status on job
 GET localhost:9090/v1/incursio/{job_id}
  request:
    id: some_id
  response: 
    job_name: testing out incursio
    status: RUNNING | SUCCESS
    github_url: https://github.com/persona-mp3/bunshin.git
    200/404

    ** these fields are when the job is sucessfull **
    see_artefacts: /some/exposed/url/to/artefacts/for/job{id}


### cancel job
 GET localhost:9090/v1/incursio/cancel{job_id}
  request:
    id: some_id
  response: 
    job_name: testing out incursio
    status: CANCELED
    github_url: https://github.com/persona-mp3/bunshin.git
    200/404

jobs
| id  |  job_name  |  github_url  |  commands | toolchain | schedueled_timeout |  priority  |  should_retry | recurring |


workers 
| id   | machine_name  | online     |  busy | time_since_last_heartbeat


schedueled
| id | job_id(fk) | machine_id(fk) | status | at


current_results
| id | machine_id(fk-to-current-workers) | job_id(fk-refs-jobs)  | full_path_to_logs | execution_result


- incursio registers a new job
- looks through the current workers that are online, free or soon to be done
- and assigns them a new job
- when the worker returns the reusults, updates the jobs, workers, current_results table


layers::
it's evident that there might be client code for to be able to run executors, is it possible 
to do so on docker/podman machines? especially since they're containerised? that the client 
code keeps running, and accepts a job i present it, and it just downloads dependencies and stuff??
or would there be a better way instead? 
The pop is that incursio can call to different machines and tell them to run  this job-id. 
these executors could really be dumb and incursio could manage by sending 
some commands to it like::

- run a container
- install these dependencies 
- place results here 
- get back to me after
- this-that and the third

but on the other hand, we could have a client that infers this?
- looks up job id <atomically> and locks it <just incase>
- loads the commands and somehow finds the dependencies or environments to make it sane
- does the stuff
- sends an update on current-results to incursio when done, 
- incursio marks the job as DONE in schedueled

and also, we don't want to dedicate to having a whole queue setup or having anymore to deal 
with extraneous dependencies at the begining of this project::
so we can just let each client build up their own internal buffered queue


why? we don't necesarilly want to rely on some random 'setup.sh' and enforce it, but we could require 
some sort of declarative config for the job then? like - ah now i see gitlabyml, they use docker 
images  instead, why github uses that checkout toolchain thingy. well guess we'll need to account 
for a config? lol

```
  name: testing out incursio
  toolchain: ["rustc", "cargo", "node"]
  repository: https://github.com/persona-mp3/bunshin.git
  commands: ["cargo clean install", "cargo build", "cargo run --bin lacrosse"]
```

other things like::
- does incursio fanout the jobs or do the executors farm for the jobs themselves?
  for easier debugging we go with the fanout
- hearbeart mechanisms
  to make sure we don't have a worker who's out cold on a job
