#
# Docker build instructions for gd-selfcare
#
# Created by gd-tools - do not edit.
#
FROM alpine:3.23

RUN addgroup -g {{ .SelfcareUser.GID }} selfcare \
    && adduser -D -H -u {{ .SelfcareUser.UID }} -G selfcare selfcare

COPY --chmod=0755 gd-selfcare /usr/local/bin/gd-selfcare

USER selfcare

ENTRYPOINT ["/usr/local/bin/gd-selfcare"]
