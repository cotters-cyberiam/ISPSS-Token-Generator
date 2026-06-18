Import-Module .\New-IspssToken.ps1 -Force 
$Token = $null
$Token = New-IspssToken -TenantUrl https://aao4818.id.cyberark.cloud -Username 'paul_cotgrove@cyberark.cloud.3240'
Write-Host ""
Write-Host $Token