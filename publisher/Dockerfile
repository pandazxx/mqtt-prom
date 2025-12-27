FROM alpine:3.19
RUN apk add --no-cache mosquitto-clients
COPY scripts/publish.sh /publish.sh
ENTRYPOINT ["/bin/sh", "/publish.sh"]
