FROM gcr.io/distroless/static
COPY moonpool /usr/local/bin/moonpool
ENTRYPOINT [ "/usr/local/bin/moonpool" ]
