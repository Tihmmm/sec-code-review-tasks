FROM maven:3.9.11-eclipse-temurin-17-alpine AS build
WORKDIR /app
COPY ../.. ./
RUN mvn clean package

FROM maven:3.9.11-eclipse-temurin-17-alpine

RUN addgroup -S app && adduser -SD app -G app
RUN mkdir "/webfiles/"
RUN echo "flag{$(head /dev/urandom | tr -dc A-Za-z0-9 | head -c 10)}" > /flag.txt
RUN chown app /webfiles/ && chmod 770 /webfiles/ \
    && chown app:app /flag.txt  && chmod  400 /flag.txt

EXPOSE 8080

USER app

COPY --chown=app:app --chmod=550 --from=build /app/target/task-4-0.0.1-SNAPSHOT.jar /home/app/app.jar
WORKDIR /home/app/
ENTRYPOINT ["java","-jar","app.jar"]
