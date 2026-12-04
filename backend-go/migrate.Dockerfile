FROM liquibase/liquibase:5.0.3-alpine@sha256:3f3216cf3a8c25ce5dd175448c51d4dd06ece36455e7994192ba5dbdb46dacf6
LABEL org.opencontainers.image.source=https://github.com/eugenlinde/activity-tracker
ADD --chmod=644 --checksum=sha256:1981b31d3993c58702783c1cddf10a34e48c1f413d70ff1cb6def0a143484647 \
    https://repo1.maven.org/maven2/org/postgresql/postgresql/42.7.11/postgresql-42.7.11.jar /liquibase/lib/
COPY src/main/resources/db/changelog /liquibase/changelog/db/changelog
ENV LIQUIBASE_SEARCH_PATH=/liquibase/changelog \
    LIQUIBASE_COMMAND_CHANGELOG_FILE=db/changelog/db.changelog-master.xml \
    LIQUIBASE_ANALYTICS_ENABLED=false \
    LIQUIBASE_SHOW_BANNER=false
CMD ["update"]
