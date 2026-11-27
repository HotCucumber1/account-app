# Build locally first: mise run //modules/appreg:build
FROM gcr.io/distroless/base-debian12:nonroot
COPY dist/appreg /appreg
EXPOSE 8081 8082
ENTRYPOINT ["/appreg"]
CMD ["service"]
