# Build locally first: mise run //modules/cinemareg:build
FROM gcr.io/distroless/base-debian12:nonroot
COPY dist/cinemareg /cinemareg
EXPOSE 8081 8082
ENTRYPOINT ["/cinemareg"]
CMD ["service"]
