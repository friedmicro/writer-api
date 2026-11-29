# writer-api
A small microservice for wrapping around etherpad's read API calls. This intended give READ access to etherpad for external tooling but not write access. This was written so my partner and I's AI agents can summarize documents we have for schedules\todo\etc for ourselves.

## How it works
This service communicates with the [etherpad](https://etherpad.org/) API and is merely wrapping it's GET calls for pads (documents). You provide the API key for your self hosted instance and this returns back the data without authentication so that an unprivilleged system can read it.

## Setup
Set the env for `LISTEN` (if you want a port other than 8080 set), `ETHERPAD_URL` to your instance domain\ip, and if this project has not been updated in awhile the `ETHERPAD_API_VERSION` (required because that's part of the API URL on etherpad). Then either modify the included Dockerfile or run the binary compiled with with `go build .`

## How to use
The following endpoints are exposed:
- healthz: for a health check endpoint (monitoring, k8s, etc)
- get-all-documents: for getting all documents on the pad
- get-all-content: for dumping all content on etherpad (useful if you're analyzing it with an external system)
- get-page-document: get the specific pad, useful for sending to an external system like a notification

## Why would you use this
The premise of this resolves around the idea that an external system should have as a limited access as possible. In the case of myself an AI agent is reading the pads here for notes\summaries for me. I am ok with the agent reading it, but I am not ok with it modifying the data. This avoids that issue by not giving the permission whereas the default etherpad API key gives access to everything.
