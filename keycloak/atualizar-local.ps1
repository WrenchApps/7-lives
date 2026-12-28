# Para um realm local já provisionado antes do tema.
$ErrorActionPreference = 'Stop'
$base = 'http://127.0.0.1:8080'
$password = if ($env:KC_BOOTSTRAP_ADMIN_PASSWORD) { $env:KC_BOOTSTRAP_ADMIN_PASSWORD } else { 'admin-local-only' }
$token = Invoke-RestMethod -Uri "$base/realms/master/protocol/openid-connect/token" -Method Post -Body @{
    client_id='admin-cli'
    username='admin'
    password=$password
    grant_type='password'
}
$realm = "$base/admin/realms/seven"
$auth = @{Authorization="Bearer $($token.access_token)"}
$settings = Get-Content "$PSScriptRoot/../infrastructure/keycloak/seven-realm.json" -Raw | ConvertFrom-Json
$android = $settings.clients | Where-Object clientId -eq 'seven-android'
$existing = Invoke-RestMethod -Uri "$realm/clients?clientId=seven-android" -Headers $auth
if (!$existing) {
    Invoke-RestMethod -Uri "$realm/clients" -Method Post -Headers $auth -ContentType 'application/json' -Body ($android | ConvertTo-Json -Depth 5)
}
Invoke-RestMethod -Uri $realm -Method Put -Headers $auth -ContentType 'application/json' -Body (@{loginTheme=$settings.loginTheme; supportedLocales=$settings.supportedLocales} | ConvertTo-Json)
