This app was generated with the .NET SDK version 11.0.100-preview.7.26381.103 by running:
```
dotnet new mvc -o source_11
```

The integration test suite also publishes this app when it starts (see
`integration/init_test.go`) to produce a pre-compiled app:

* Framework-dependent executable:
  ```
  dotnet publish source_11 --self-contained false --runtime linux-x64 --output <tmpdir>
  ```
