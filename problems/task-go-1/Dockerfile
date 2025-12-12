FROM golang:1.22.0-alpine3.19 AS dependencies
COPY go.mod go.sum ./
RUN go mod download

FROM dependencies AS build
COPY . ./
RUN apk add build-base
RUN CGO_ENABLED=0 go build -o /task -ldflags="-w -s" .

FROM tihmmm/golang-alpine-rootless:go-1.22.0-alp-3.19
COPY --from=build --chown=user /task /home/user/task
EXPOSE 8080
ENTRYPOINT ["/home/user/task"]