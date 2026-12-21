# syntax=docker/dockerfile:1
FROM alpine:3.21
RUN apk add --no-cache bash curl postgresql16-client \
  && curl -sSf https://atlasgo.io/install.sh | sh
WORKDIR /migrations
COPY backend/services/identity/db /migrations/identity
COPY backend/services/profiles/db /migrations/profiles
COPY backend/services/matching/db /migrations/matching
COPY backend/services/calls/db /migrations/calls
COPY backend/services/chat/db /migrations/chat
COPY backend/services/moderation/db /migrations/moderation
COPY backend/services/presence/db /migrations/presence
COPY deploy/docker/migrate-incluster.sh /usr/local/bin/migrate-incluster.sh
RUN chmod +x /usr/local/bin/migrate-incluster.sh
ENTRYPOINT ["/usr/local/bin/migrate-incluster.sh"]
