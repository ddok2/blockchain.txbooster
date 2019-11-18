FROM alpine:3.10
MAINTAINER Sungyub NA <syna@nuritelecom.com>
WORKDIR /usr/local/booster
COPY main /usr/local/booster
COPY configs /usr/local/booster/configs
EXPOSE 8080
COPY crypto-config  /Users/sung/Development/nuritelecom.com/hf-production/exchange-bc-production/crypto-config
CMD ./main
