This app was generated using `dotnet` CLI v8.0.428:
```
dotnet new webapp -o webapp_8
```

The integration test suite publishes it as a self-contained executable when it
starts (see `integration/init_test.go`) using:
```
dotnet publish webapp_8 --self-contained true --runtime linux-x64 --output <tmpdir>
```
