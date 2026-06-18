# Copyright (c) 2023 CyberIAM Holdings Limited

function New-IspssToken {
    <#
    .SYNOPSIS
        Creates a new JWT token to authenticate to CyberArk Identity Services Platform (ISP) Shared Services.
    .DESCRIPTION
        This function returns a JWT token that can be passed in the header of subsequent API calls to platforms integrated with CyberArk Identity Services Platform (ISP) Shared Services. The user will be prompted to solve all challenges using the available mechanisms for the challenges. The amount of challenges and the available mechanisms for each challenge is determined by the tenant configuration.

        The resulting token should be passed in the Authorization header as a Bearer token.

        Optionally, the function can return a PASSession object for use with the psPAS module.

        Heavily inspired by https://github.com/cyberark/epv-api-scripts/tree/main/Identity%20Authentication
    .NOTES
        Not all mechanisms are supported. Answers (OTPs) for OOB mechanisms are not supported. For OATH OTP, it is assumed the OTP is not enrolled in the CyberArk Mobile app and thus prompts for the OTP.
    .EXAMPLE
        $Token =  New-IspssToken -TenantUrl https://acmecorp.id.cyberark.cloud -Username 'max.mustermann@cyberark.cloud.1234'
        PS > $Headers = @{Authorization = "Bearer $Token"}
        PS > Invoke-RestMethod -Method GET -Uri https://acmecorp.privilegecloud.cyberark.cloud/PasswordVault/API/Accounts -Headers $Headers

        Creates a new JWT token for the user max.mustermann@cyberark.cloud.1234 belonging to the acmecorp.id.cyberark.cloud tenant and uses the token to retrieve Accounts from the ISPSS Privilege Cloud instance.

    .EXAMPLE
        $PASSession =  New-IspssToken -TenantUrl https://acmecorp.id.cyberark.cloud -Username 'max.mustermann@cyberark.cloud.1234' -AsPASSession -PCloudBaseUrl https://acmecorp.privilegecloud.cyberark.cloud
        PS > Use-PASSession -Session $PASSession
        PS > Get-PASAccount

        Returns an object to use with psPAS for the acmecorp.privilegecloud.cyberark.cloud ISPSS Privilege Cloud instance.
    #>
    [CmdletBinding()]
    param(
        # The URL of the tenant to authenticate to.
        [Parameter(ParameterSetName = 'JWT', Mandatory = $true)]
        [Parameter(ParameterSetName = 'PASSession', Mandatory = $true)]
        [string] $TenantUrl,
        # The username to authenticate to the tenant with.
        [Parameter(ParameterSetName = 'JWT', Mandatory = $true)]
        [Parameter(ParameterSetName = 'PASSession', Mandatory = $true)]
        [string] $Username,
        # Output should be a PASSession object. The default is a JWT token.
        [Parameter(ParameterSetName = 'PASSession')]
        [switch] $AsPASSession,
        # Privileged Cloud tenant URL.
        [Parameter(ParameterSetName = 'PASSession', Mandatory = $true)]
        [string] $PCloudBaseUrl
    )

    $StartAuthenticationBody = @{
        TenantId = $TenantId
        User     = $Username
        Version  = '1.0'
    } | ConvertTo-Json

    $Response = Invoke-RestMethod -Method POST -Uri "$TenantUrl/Security/StartAuthentication" -ContentType 'application/json' -Body $StartAuthenticationBody -SessionVariable AuthenticationSession

    $SessionId = $Response.Result.SessionId
    # TenantId does not seem to be mandatory despite the documentation. Even if it is not provided, the response will contain the TenantId and we will use that in case it becomes mandatory one day.
    $TenantId = $Response.Result.TenantId
    $Challenges = $Response.Result.Challenges

    # foreach ($Challenge in $Challenges) {
    #     # A challenge may only have a single mechanism (i.e. password as the first challenge). In that case, we can skip the selection prompt.
    #     if ($Challenge.Mechanisms.Count -eq 1) {
    #         $ChallengeResponse = Invoke-AuthenticationChallengeResponse -SessionId $SessionId -TenantId $TenantId -Mechanism $Challenge.Mechanisms[0]
    #     } else {
    #         $MechanismChoice = $null

    #         $Challenge.Mechanisms | ForEach-Object { Write-Host $_.Name - $_.PromptSelectMech }
    #         while ($null -eq $MechanismChoice -or $MechanismChoice -eq '') {
    #             $MechanismChoice = Read-Host -Prompt 'Select a mechanism to authenticate with'
    #             $Mechanism = $Challenge.Mechanisms | Where-Object { $_.Name -eq $MechanismChoice }
    #         }
    #         Write-Host "Selected Mechanism: $Mechanism"

    #         $ChallengeResponse = Invoke-AuthenticationChallengeResponse -SessionId $SessionId -TenantId $TenantId -Mechanism $Mechanism
    #     }
    # }

    foreach ($Challenge in $Challenges) {

        if ($Challenge.Mechanisms.Count -eq 1) {

            $ChallengeResponse = Invoke-AuthenticationChallengeResponse `
                -SessionId $SessionId `
                -TenantId $TenantId `
                -Mechanism $Challenge.Mechanisms[0]

        } else {

            $Mechanism = Select-Mechanism -Mechanisms $Challenge.Mechanisms

            Write-Verbose "Selected Mechanism: $($Mechanism.Name)"

            $ChallengeResponse = Invoke-AuthenticationChallengeResponse `
                -SessionId $SessionId `
                -TenantId $TenantId `
                -Mechanism $Mechanism
        }
    }


    $IspssToken = $null
    if ($ChallengeResponse.success) {
        if ($AsPASSession) {
            $Jwt = $ChallengeResponse.Result.Token

            $PCloudExternalVersion = Get-PCloudExternalVersion -PCloudBaseUrl $PCloudBaseUrl -Token $Jwt

            $WebSessionHeaders = New-Object -TypeName 'System.Collections.Generic.Dictionary[[string], [string]]'
            $WebSessionHeaders.Add('Authorization', "Bearer $Jwt")

            $WebSession = New-Object Microsoft.PowerShell.Commands.WebRequestSession
            $WebSession.Headers = $WebSessionHeaders
            $IspssToken = [PSCustomObject]@{
                User            = $Username
                BaseURI         = "$PCloudBaseUrl/PasswordVault"
                ExternalVersion = $PCloudExternalVersion
                WebSession      = $WebSession
            }
            $IspssToken.PSObject.TypeNames.Insert(0, 'psPAS.CyberArk.Vault.Session')
        } else {
            $IspssToken = $ChallengeResponse.Result.Token
        }
    }

    $IspssToken
}

function Invoke-AuthenticationChallengeResponse {
    param (
        $SessionId,
        $TenantId,
        $Mechanism
    )

    # No matter the mechanism, the response body needs to include these.
    $Body = @{
        SessionId   = $SessionId
        Tenant      = $TenantId
        MechanismId = $Mechanism.MechanismId
    }

    if ($Mechanism.AnswerType -eq 'Text') {
        $RequestBody = $Body
        $RequestBody.Action = 'Answer'
        # Required otherwise the text mechanism answers are shown in the console as plaintext.
        $Answer = Read-Host -Prompt $Mechanism.PromptMechChosen -AsSecureString
        $BSTR = [System.Runtime.InteropServices.Marshal]::SecureStringToBSTR($Answer)
        $RequestBody.Answer = ([System.Runtime.InteropServices.Marshal]::PtrToStringAuto($BSTR))
    } elseif ($Mechanism.AnswerType -eq 'StartTextOob' -or $Mechanism.AnswerType -eq 'StartOob') {
        $RequestBody = $Body
        $RequestBody.Action = 'StartOOB'
    }

    try {
        Write-Host "Invoking Authentication Challenge Response with body: $($RequestBody | ConvertTo-Json -Compress)"
        $Response = Invoke-RestMethod -Method POST -Uri "$TenantUrl/Security/AdvanceAuthentication" -ContentType 'application/json' -Body ($RequestBody | ConvertTo-Json) -WebSession $AuthenticationSession

        # Present the mechanism prompt for OOB mechanisms so they know to check their e-mail or phone. We don't do this for OATH because we assume OATH will be done by entering a code and we ask for that next
        if ($Mechanism.AnswerType -eq 'StartTextOob' -and $Mechanism.Name -ne 'OATH') {
            Write-Host $Mechanism.PromptMechChosen
        }

        # TODO: Refactor this. OATH OTP is treated as out of band because if the user enrolled the OATH OTP in the CyberArk Mobile app, then when choosing OATH OTP as the mechanism, they can open the
        # CyberArk Mobile app and approve a request like the OTP mechanism rather than enter the OATH OTP.
        # https://identity-developer.cyberark.com/reference/post_security-advanceauthentication#section-oath-otp
        if ($Mechanism.Name -eq 'OATH') {
            Write-Host 'Immediately prompting for OATH OTP...'
            $RequestBody = $Body
            $RequestBody.Action = 'Answer'
            $RequestBody.Answer = $(Read-Host -Prompt $Mechanism.PromptMechChosen)

            $Response = Invoke-RestMethod -Method POST -Uri "$TenantUrl/Security/AdvanceAuthentication" -ContentType 'application/json' -Body ($RequestBody | ConvertTo-Json) -WebSession $AuthenticationSession
        } elseif ($Mechanism.Name -eq 'DUO') {
            Write-Host 'Launching browser in order to complete Duo authentication. Authentication will continue once Duo authentication is complete.'
            Start-Process "$($Mechanism.ThirdPartyMfaRequest)"
        }
    } catch {
        Write-Error $_.Exception.Response
    }

while ($Response.Result.Summary -eq 'OobPending') {

    # Prompt user for MFA code on a single line, updating in place
    $userCode = Read-HostTimeout 'Code' 10

    if ($userCode) {
        # User supplied a code → submit Answer
        $RequestBody = $Body.Clone()
        $RequestBody.Action = 'Answer'
        $RequestBody.Answer = $userCode

        Write-Host "`rSubmitting code...`n"  # moves to next line after submission
    }
    else {
        # No code → Poll
        $RequestBody = $Body.Clone()
        $RequestBody.Action = 'Poll'
    }

    try {
        $Response = Invoke-RestMethod `
            -Method POST `
            -Uri "$TenantUrl/Security/AdvanceAuthentication" `
            -ContentType 'application/json' `
            -Body ($RequestBody | ConvertTo-Json) `
            -WebSession $AuthenticationSession
    }
    catch {
        Write-Error $_.Exception.Response
        break
    }
}

if ($Response.success -eq $false) {
    Write-Error $Response.Message -ErrorAction Stop
}

$Response

}

function Get-PCloudExternalVersion {
    <#
     # Used to get the version of the Privilege Cloud tenant so that the information can be included in the session object we create when AsPASSession is true.
    #>
    [CmdletBinding()]
    param(
        [Parameter(Mandatory = $true)]
        $PCloudBaseUrl,
        [Parameter(Mandatory = $true)]
        $Token
    )

    $ExternalVersion = $null
    try {
        $Headers = @{
            Authorization = "Bearer $Token"
        }
        $Response = Invoke-RestMethod -Method GET -Uri "$PCloudBaseUrl/PasswordVault/WebServices/PIMServices.svc/Server" -Headers $Headers -ContentType 'application/json'
        $ExternalVersion = $Response.ExternalVersion
    } catch {
        Write-Error $_.ErrorDetails.Message -ErrorAction Stop
    }

    $ExternalVersion
}

function Read-HostTimeout {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)]
        [string] $Prompt,

        [Parameter(Mandatory)]
        [int] $TimeoutSeconds
    )

    Write-Host -NoNewline "${Prompt}: "

    $endTime = [DateTime]::UtcNow.AddSeconds($TimeoutSeconds)
    $input = ''

    while ([DateTime]::UtcNow -lt $endTime) {

        if ([Console]::KeyAvailable) {
            $key = [Console]::ReadKey($true)

            if ($key.Key -eq 'Enter') {
                Write-Host
                return $input
            }

            if ($key.Key -eq 'Backspace') {
                if ($input.Length -gt 0) {
                    $input = $input.Substring(0, $input.Length - 1)
                    Write-Host "`b `b" -NoNewline
                }
                continue
            }

            if (-not [char]::IsControl($key.KeyChar)) {
                $input += $key.KeyChar
                Write-Host -NoNewline $key.KeyChar
            }
        }

        Start-Sleep -Milliseconds 100
    }

    Write-Host
    return $null
}

function Select-Mechanism {
    param (
        [Parameter(Mandatory)]
        [array]$Mechanisms
    )

    $index = 0

    while ($true) {
        Clear-Host
        Write-Host "Select a mechanism to authenticate with:`n"

        for ($i = 0; $i -lt $Mechanisms.Count; $i++) {
            if ($i -eq $index) {
                Write-Host "> $($Mechanisms[$i].Name) - $($Mechanisms[$i].PromptSelectMech)" -ForegroundColor Cyan
            }
            else {
                Write-Host "  $($Mechanisms[$i].Name) - $($Mechanisms[$i].PromptSelectMech)"
            }
        }

        Write-Host ""
        Write-Host "(Use Up/Down arrow keys, Enter to select)"

        $key = [System.Console]::ReadKey($true)

        switch ($key.Key) {
            'UpArrow' {
                if ($index -gt 0) { $index-- }
            }
            'DownArrow' {
                if ($index -lt $Mechanisms.Count - 1) { $index++ }
            }
            'Enter' {
                return $Mechanisms[$index]
            }
        }
    }
}
