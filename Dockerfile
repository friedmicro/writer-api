FROM docker.friedmicro-lab.org/base-slim
ADD http://venom-artifacts.s3.friedmicro-lab.org/writerapi/service/artifact.tar.gz /artifact.tar.gz
RUN tar xzf /artifact.tar.gz -C / && rm /artifact.tar.gz && mv /writer-api /usr/local/bin/writer-api

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/writer-api"]
