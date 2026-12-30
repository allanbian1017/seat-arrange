# The test database, for trying the site on this computer. See compose.yaml and docs/adr/0040.

FROM golang:1.27 AS emulator
COPY server/firestore.sh /
RUN cp "$(/firestore.sh --file)" /firestore.jar

FROM eclipse-temurin:25-jre
COPY --from=emulator /firestore.jar /
CMD ["java", "-jar", "/firestore.jar", "--host=0.0.0.0", "--port=8080"]
