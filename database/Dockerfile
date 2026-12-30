# syntax=docker/dockerfile:1
# The test database, for trying the site on this computer. See compose.yaml and docs/adr/0040.

FROM eclipse-temurin:25-jre
# The same version as in server/firestore.sh, which tests/unit/compose.test.ts checks.
ADD --chmod=444 --checksum=sha256:05fc86a1b77fd2c2cb145b54a23755a48fdd990699aff2916b8d560bff55867a \
    https://storage.googleapis.com/firebase-preview-drop/emulator/cloud-firestore-emulator-v1.23.0.jar /firestore.jar
USER 65534:65534
EXPOSE 8080
CMD ["java", "-jar", "/firestore.jar", "--host=0.0.0.0", "--port=8080"]
