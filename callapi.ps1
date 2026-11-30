$Endpoint = "http://localhost:8080/api/v1/short"
$NumRequests = 100

Write-Host "Running load test on $Endpoint with $NumRequests requests..."

for ($i = 1; $i -le $NumRequests; $i++) {
    $randomUrl = "https://example$($i).com"
    $body = @{ original = $randomUrl } | ConvertTo-Json

    try {
        $response = Invoke-RestMethod -Uri $Endpoint -Method Post -ContentType "application/json" -Body $body
        Write-Host "Request $i`: Success -> Short: $($response.short)"
    }
    catch {
        Write-Host "Request $i`: Failed -> $($_.Exception.Message)" -ForegroundColor Red
    }
}
