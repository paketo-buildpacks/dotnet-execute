This app was generated with the .NET SDK version 10.0.405 by running:
```
dotnet new mvc -o source_10
```

The integration test suite also publishes this app when it starts (see
`integration/init_test.go`) to produce pre-compiled apps:

* Framework-dependent deployment:
  ```
  dotnet publish source_10 --self-contained false --property:UseAppHost=false --output <tmpdir>
  ```
* Framework-dependent executable:
  ```
  dotnet publish source_10 --self-contained false --runtime linux-x64 --output <tmpdir>
  ```
