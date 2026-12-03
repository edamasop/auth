FROM golang:1.26-alpine AS build
WORKDIR /src
COPY auth-service/ ./auth-service/
COPY observability/ ./observability/
RUN rm -f go.work go.work.sum \
    && go work init ./auth-service ./observability \
    && go build -trimpath -ldflags="-s -w" -o /out/auth-service ./auth-service

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 -H app
USER app
WORKDIR /app
COPY --from=build /out/auth-service /app/auth-service
EXPOSE 8084
ENTRYPOINT ["/app/auth-service"]
