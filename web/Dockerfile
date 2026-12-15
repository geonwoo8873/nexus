FROM mcr.microsoft.com/dotnet/sdk:11.0-alpine3.25 AS build

WORKDIR /app

COPY . .

RUN dotnet restore
RUN dotnet build --no-restore -c Release
RUN dotnet publish --no-restore -c Release -o /app/publish

#-------------------------------[Multi-stage Build]-----------------------------------------
FROM mcr.microsoft.com/dotnet/runtime-deps:11.0-alpine3.25 AS runtime

WORKDIR /app

USER 65532:65532

COPY --chown=65532:65532 --from=build /app/publish .

CMD ["dotnet", "web.dll"]
#-------------------------------[End of Multi-stage Build]----------------------------------
