# Build locally first: mise run //modules/group:build
FROM gcr.io/distroless/base-debian12:nonroot
COPY dist/group /group
EXPOSE 8081 8082
ENTRYPOINT ["/group"]
CMD ["service"]
