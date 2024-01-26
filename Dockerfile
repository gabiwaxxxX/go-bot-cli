FROM golang:1.19 AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# RUN go build -o /bot-cli
RUN CGO_ENABLED=0 go build -o /bot-cli -ldflags '-extldflags "-static"'


# Deploy the application binary into a lean image
FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /app

COPY --from=build-stage /bot-cli /bot-cli
COPY ./commonData ./commonData


CMD ["/bot-cli","listing"]