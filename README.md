This is a simple echoserver project, that is meant to be returning few basic information about HTTP requests it receives, such as the requested method and path, plus the name of the pod based on HOSTNAME environment variable.

Made with Golang with mux library (github.com/gorilla/mux) for routing.

To build the project, run:

```bash
go build -o echoserver
```

To build the container image, run:

```bash
docker build -t echoserver:latest .
```

To run the container locally, run:

```bash
docker run -p 8080:8080 --name echoserver --rm echoserver:latest
```

