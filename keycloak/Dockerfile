FROM maven:3.9-eclipse-temurin-21-alpine AS java
FROM node:22-alpine AS deps
COPY --from=java /opt/java/openjdk /opt/java/openjdk
COPY --from=java /usr/share/maven /usr/share/maven
ENV JAVA_HOME=/opt/java/openjdk PATH="/opt/java/openjdk/bin:/usr/share/maven/bin:${PATH}"
WORKDIR /app
COPY package*.json ./
RUN npm ci --no-audit
FROM deps AS theme
COPY . .
RUN --mount=type=cache,target=/root/.m2 npm run build
FROM quay.io/keycloak/keycloak:26.8.4
COPY --from=theme /app/dist_keycloak/*.jar /opt/keycloak/providers/
