# マルチステージビルド: 1 段目で Go のバイナリを作り、2 段目には実行に必要なものだけを入れる。
# 最終イメージにコンパイラやソースが入らないので、小さく安全になる。

# ---- 1 段目: ビルド ----
FROM golang:1.25 AS build
WORKDIR /src

# 依存のダウンロードを先に行う。go.mod と go.sum が変わらない限り、この層はキャッシュが使われる
COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
# CGO_ENABLED=0: C ライブラリに依存しない静的バイナリにする（2 段目の distroless/static で動かすため）
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

# ---- 2 段目: 実行 ----
# distroless/static: シェルもパッケージマネージャーも無い最小のイメージ。nonroot は root 以外のユーザーで動かす
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server

# コンテナの外から届くように全インターフェースで待ち受ける
ENV ADDR=:8080 GIN_MODE=release
EXPOSE 8080
ENTRYPOINT ["/server"]
