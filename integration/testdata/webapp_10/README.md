This app was generated using `dotnet` CLI v10.0.405:
```
dotnet new webapp -o webapp_10
```

The integration test suite publishes it as a self-contained executable when it
starts (see `integration/init_test.go`) using:
```
dotnet publish webapp_10 --self-contained true --runtime linux-x64 --output <tmpdir>
```
