FROM golang:alpine

COPY ./configs ./configs
#COPY ./swaggerui ./swaggerui
COPY bin/main /main

CMD ["/main"]