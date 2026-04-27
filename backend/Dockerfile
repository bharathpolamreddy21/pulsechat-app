FROM golang:1.23-alpine AS goimage
WORKDIR /app
COPY . .
RUN go build -o main

FROM  alpine:3.19
WORKDIR /goapplication
COPY --from=goimage /app/main .
CMD ["./main"]