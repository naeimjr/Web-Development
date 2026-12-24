# Arrays and slices

This example shows the difference between a fixed-length array and a slice that can grow with `append`.

Run it from the repository root in PowerShell:

```powershell
go run .\naeim\naeim.go
```

The array has a fixed length of five. The `ids` slice starts empty, then grows as values are appended. The output also shows each value using `range`.
