# Secrets in the original Dockerfiles

The pipeline removes likely secrets from the Dockerfile before any model sees it (pkg/secrets): the values of ENV and ARG names that hold one (`*_TOKEN`, `*_PASSWORD`, `*_KEY`, ...) and anything shaped like a known key, token or a password in a URL. It lists where each was and what it looked like, never the value.

3 of 134 projects have a value it removes.

| Project | Removed |
|---|---|
| `d3-marcopiovanello-yt-dlp-web-ui` | ENV JWT_SECRET (line 40) |
| `f4d-codejamninja-easyappointments-docker` | ENV DB_PASSWORD (line 16) |
| `f4d-rob3139-parse-server-example` | ENV MASTER_KEY (line 10) |
