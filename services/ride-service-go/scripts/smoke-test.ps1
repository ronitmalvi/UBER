# End-to-end smoke test: user-auth + ride-service-go.
# Start both services first, then from services/ride-service-go run:
#   powershell -ExecutionPolicy Bypass -File .\scripts\smoke-test.ps1
param(
    [string]$RideUrl = "http://localhost:8080",
    [string]$AuthUrl = "http://localhost:4000"
)

$ErrorActionPreference = "Stop"
$script:passed = 0
$script:failed = 0

function Call($Method, $Url, $Body = $null, $Token = $null) {
    $params = @{ Method = $Method; Uri = $Url; ContentType = "application/json" }
    if ($Body)  { $params.Body = ($Body | ConvertTo-Json -Compress) }
    if ($Token) { $params.Headers = @{ Authorization = "Bearer $Token" } }
    return Invoke-RestMethod @params
}
function Ride($Method, $Path, $Token, $Body = $null) { Call $Method "$RideUrl$Path" $Body $Token }

# Calls an endpoint expected to fail and returns the HTTP status code.
function RideStatus($Method, $Path, $Token, $Body = $null) {
    try { Ride $Method $Path $Token $Body | Out-Null; return 200 }
    catch { return [int]$_.Exception.Response.StatusCode }
}

function Check($Name, $Condition, $Detail = "") {
    if ($Condition) { Write-Host "  PASS  $Name" -ForegroundColor Green; $script:passed++ }
    else { Write-Host "  FAIL  $Name $Detail" -ForegroundColor Red; $script:failed++ }
}

$run = Get-Random -Maximum 100000000
function Register($Role, $Name) {
    $n = Get-Random -Maximum 1000000000
    return Call POST "$AuthUrl/api/v1/auth/register" @{
        name = $Name; email = "smoke.$run.$n@example.com"; phone = "9$('{0:D9}' -f $n)"
        password = "smoke-password-123"; role = $Role
    }
}

# A random spot each run, so drivers left online by earlier runs are never nearby.
$pickup = @{ lat = [math]::Round((Get-Random -Minimum 12.0 -Maximum 30.0), 4); lon = [math]::Round((Get-Random -Minimum 72.0 -Maximum 85.0), 4) }
$drop   = @{ lat = $pickup.lat + 0.08; lon = $pickup.lon + 0.08 }
function Book($Token, $From = $pickup) {
    Ride POST "/rides" $Token @{
        pickup_latitude = $From.lat; pickup_longitude = $From.lon
        destination_latitude = $From.lat + 0.08; destination_longitude = $From.lon + 0.08
    }
}

Write-Host "`n1. Both services are up"
Check "auth service UP" ((Call GET "$AuthUrl/health").status -eq "UP")
Check "ride service UP" ((Call GET "$RideUrl/health").status -eq "UP")

Write-Host "`n2. Sign up two riders and two drivers"
$riderA  = Register "rider"  "Rider A"
$riderB  = Register "rider"  "Rider B"
$driver1 = Register "driver" "Driver One"
$driver2 = Register "driver" "Driver Two"
Check "accounts created with tokens" ($riderA.access_token -and $driver1.access_token -and $riderA.user.role -eq "RIDER" -and $driver1.user.role -eq "DRIVER")
$ra = $riderA.access_token; $rb = $riderB.access_token; $d1 = $driver1.access_token; $d2 = $driver2.access_token

Write-Host "`n3. Access control"
Check "no token -> 401" ((RideStatus GET "/rides" $null) -eq 401)
Check "garbage token -> 401" ((RideStatus GET "/rides" "not-a-token") -eq 401)
Check "rider cannot use driver endpoints -> 403" ((RideStatus POST "/drivers/me/online" $ra) -eq 403)
Check "driver without profile -> 403" ((RideStatus GET "/drivers/me" $d1) -eq 403)
Check "driver cannot book a ride -> 403" ((RideStatus POST "/rides" $d1 @{ pickup_latitude = 1; pickup_longitude = 1; destination_latitude = 2; destination_longitude = 2 }) -eq 403)

Write-Host "`n4. Drivers create profiles and go online"
$profile = @{ name = "Driver One"; phone = $driver1.user.phone; license_number = "DL-$run"; vehicle_number = "DL01-$run"; vehicle_type = "car" }
$p1 = (Ride POST "/drivers" $d1 $profile).data
Check "driver profile created" ($p1.id -gt 0 -and $p1.user_id -eq $driver1.user.id)
Check "second profile for same user -> 409" ((RideStatus POST "/drivers" $d1 $profile) -eq 409)
$p2 = (Ride POST "/drivers" $d2 @{ name = "Driver Two"; phone = $driver2.user.phone; license_number = "DL2-$run"; vehicle_number = "DL02-$run"; vehicle_type = "bike" }).data
Check "location while offline -> 409" ((RideStatus PUT "/drivers/me/location" $d1 @{ latitude = $pickup.lat; longitude = $pickup.lon }) -eq 409)
Ride POST "/drivers/me/online" $d1 | Out-Null
Ride PUT "/drivers/me/location" $d1 @{ latitude = $pickup.lat; longitude = $pickup.lon } | Out-Null
$nearby = (Ride POST "/drivers/nearby" $ra @{ latitude = $pickup.lat; longitude = $pickup.lon; radius_km = 2 }).drivers
Check "driver visible in nearby search" (@($nearby | Where-Object { $_.driver_id -eq $p1.id }).Count -eq 1)

Write-Host "`n5. Rider A books"
$ride = Book $ra
Check "ride assigned to Driver One" ($ride.status -eq "DRIVER_ASSIGNED" -and $ride.driver_id -eq $p1.id) "(status=$($ride.status), driver=$($ride.driver_id))"
Check "fare is distance based" ($ride.fare -gt 80) "(fare=$($ride.fare), $($ride.distance_km) km)"
Check "second booking while active -> 409" ((RideStatus POST "/rides" $ra @{ pickup_latitude = $pickup.lat; pickup_longitude = $pickup.lon; destination_latitude = $drop.lat; destination_longitude = $drop.lon }) -eq 409)
Check "driver is busy" (-not (Ride GET "/drivers/me" $d1).data.is_available)
Check "public driver profile hides phone" ($null -eq (Ride GET "/drivers/$($p1.id)" $ra).data.phone)

Write-Host "`n6. Nobody else can touch the ride"
Check "Rider B cannot see it -> 404" ((RideStatus GET "/rides/$($ride.id)" $rb) -eq 404)
Check "Rider B cannot cancel it -> 403" ((RideStatus POST "/rides/$($ride.id)/cancel" $rb) -eq 403)
Check "Driver Two cannot start it -> 403" ((RideStatus POST "/rides/$($ride.id)/arrive" $d2) -eq 403)
Check "complete before start -> 409" ((RideStatus POST "/rides/$($ride.id)/complete" $d1) -eq 409)

Write-Host "`n7. Trip: arrive -> start -> complete"
Ride POST "/rides/$($ride.id)/arrive" $d1 | Out-Null
Ride POST "/rides/$($ride.id)/start"  $d1 | Out-Null
$done = (Ride POST "/rides/$($ride.id)/complete" $d1).data
Check "ride COMPLETED with final fare" ($done.status -eq "COMPLETED" -and $done.final_fare -gt 0)
Check "driver free again" ((Ride GET "/drivers/me" $d1).data.is_available)

Write-Host "`n8. Driver cancels the next ride"
$ride2 = Book $ra
Check "second ride assigned" ($ride2.status -eq "DRIVER_ASSIGNED")
$c = (Ride POST "/rides/$($ride2.id)/cancel" $d1 @{ reason = "vehicle problem" }).data
Check "ride CANCELLED by driver" ($c.status -eq "CANCELLED" -and $c.cancel_reason -eq "vehicle problem")
Check "driver released" ((Ride GET "/drivers/me" $d1).data.is_available)

Write-Host "`n9. No driver nearby"
$far = Book $ra @{ lat = $pickup.lat - 5; lon = $pickup.lon - 5 }
Check "booking waits as REQUESTED" ($far.status -eq "REQUESTED") "(status=$($far.status))"
Ride POST "/rides/$($far.id)/cancel" $ra | Out-Null

Write-Host "`n10. History and token refresh"
Check "Rider A sees 3 rides" (@((Ride GET "/rides" $ra).data).Count -eq 3)
Check "Driver One sees 2 rides" (@((Ride GET "/rides" $d1).data).Count -eq 2)
Check "Rider B sees 0 rides" (@((Ride GET "/rides" $rb).data).Count -eq 0)
$refreshed = Call POST "$AuthUrl/api/v1/auth/refresh" @{ refresh_token = $riderA.refresh_token }
Check "refreshed token works on ride service" (@((Ride GET "/rides" $refreshed.access_token).data).Count -eq 3)

Write-Host "`n11. Cleanup"
Ride POST "/drivers/me/offline" $d1 | Out-Null
Check "Driver One offline" (-not (Ride GET "/drivers/me" $d1).data.is_online)

Write-Host "`nResult: $script:passed passed, $script:failed failed`n" -ForegroundColor $(if ($script:failed) { "Red" } else { "Green" })
if ($script:failed) { exit 1 }
