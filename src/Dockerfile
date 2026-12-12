ARG GOVERSION
ARG IMAGE_VERSION

FROM docker.io/golang:${GOVERSION}-alpine AS build
ARG GOVERSION
ARG IMAGE_VERSION

WORKDIR /
COPY ./ /
RUN go mod edit -C main -go $GOVERSION
RUN go mod tidy -C main
RUN sed -i s/Development-version/${IMAGE_VERSION}/ /main/main.go
RUN sed -i s/Golang-version/${GOVERSION}/ /main/main.go

RUN go build -C main main.go

FROM docker.io/golang:${GOVERSION}-alpine
COPY --from=build /main/main /main
CMD [ "/main" ]

