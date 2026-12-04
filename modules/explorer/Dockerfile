# Build locally first: mise run //modules/explorer:build
FROM gcr.io/distroless/base-debian12:nonroot
COPY dist/explorer /explorer
EXPOSE 8081 8082
ENTRYPOINT ["/explorer"]
CMD ["service"]
