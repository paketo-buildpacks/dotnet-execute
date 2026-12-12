This app was generated with the .NET Core SDK version 8.0.100-rc.2.23502.2 by running:
```
dotnet new mvc -o source_8
```

The integration test suite also publishes this app when it starts (see
`integration/init_test.go`) to produce pre-compiled apps:

* Framework-dependent deployment:
  ```
  dotnet publish source_8 --self-contained false --property:UseAppHost=false --output <tmpdir>
  ```
* Framework-dependent executable:
  ```
  dotnet publish source_8 --self-contained false --runtime linux-x64 --output <tmpdir>
  ```
