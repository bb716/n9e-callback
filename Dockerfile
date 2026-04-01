FROM registry.eeo-inc.com/business_base/eeo-alpine:v6
RUN apk add --no-cache openssh-client

WORKDIR /app
RUN mkdir -p /app
ADD ./bin/n9e-callback /app/n9e-callback
ADD ./conf /app/conf
CMD ["/app/n9e-callback", "--config", "/app/conf/config.yaml"]