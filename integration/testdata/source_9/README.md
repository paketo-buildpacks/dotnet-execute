This app was generated with the .NET Core SDK version 9.0.100 by running:
```
dotnet new mvc -o source_9
```

The integration test suite also publishes this app when it starts (see
`integration/init_test.go`) to produce a pre-compiled app:

* Framework-dependent executable:
  ```
  dotnet publish source_9 --self-contained false --runtime linux-x64 --output <tmpdir>
  ```
