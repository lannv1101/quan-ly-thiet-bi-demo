# Build app Go thành 1 file, chạy trên image nhỏ (dùng cho Render)
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /qltb .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Ho_Chi_Minh
COPY --from=build /qltb /qltb
EXPOSE 8080
CMD ["/qltb", "-no-setup"]
