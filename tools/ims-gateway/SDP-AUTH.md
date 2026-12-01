# ServiceDesk Plus OAuth2 Authentication

## Overview

The IMS Gateway authenticates to ServiceDesk Plus with OAuth2. The clients, such as `geneos incident raise`, are not involved and need no ServiceDesk Plus credentials. You need to provide a `client-id` and `client-secret` in the `sdp` section of the IMS Gateway configuration file, `ims-gateway.yaml`. These credentials can be obtained by registering your application in the ServiceDesk Plus admin console. Once you have the credentials, you can store them securely using Cordial's encrypted configuration feature.

Next, you have to obtain a grant token (code) from ServiceDesk Plus. This token is used to request access tokens for API calls. The grant token can be generated in the ServiceDesk Plus admin console under the OAuth settings. The code is only valid for up  to 10 minutes after generation, so ensure you use it promptly. Run the `ims-gateway sdp-auth` command to generate and store an access and refresh token in your user configuration directory. Run it as the same user, and on the same host, as the IMS Gateway, as that is where the IMS Gateway reads the tokens from. The tokens are encrypted with that user's key file.

Once the initial tokens are stored, the IMS Gateway will automatically refresh them as needed, so you don't have to worry about manually refreshing tokens.

## Create a Self-Client

First, you have to locate the correct URL for your ServiceDesk Plus API Console. Depending on your region the URL will differ. There is a list on the Zoho developer site. For Europe this is http://api-console.zoho.com/. For a full list see: (https://www.zoho.com/analytics/api/v2/api-specification.html)

Once you are connected then create a new "Self Client" application. This will generate a `client_id` and `client_secret` for you to use in your configuration file. Save these in your `ims-gateway.yaml` configuration file under the `sdp` section. You can use `geneos aes password -p <your_password>` to encrypt the `client_secret` for added security in the configuration file.

>[!CRITICAL]
> The initial access token is only valid for a short period, which you select, up to a MAXIMUM of 10 minutes. Ensure you use it promptly to generate the access and refresh tokens.

Next, use "Generate Code". The scope should be (at minimum) `SDP.requests.ALL`:

![generate code](screenshots/image.png)

Use `ims-gateway sdp-auth`, as the user that runs the IMS Gateway, to use the above code to generate and store the access and refresh tokens in your user configuration directory. The tokens are encrypted with your key file. Once stored, the IMS Gateway will automatically refresh them as needed, so you don't have to worry about manually refreshing tokens.

## Implementation Details

The file `${HOME}/.config/geneos/sdp.token.json`, in the home directory of the user that runs the IMS Gateway, is used to store the encrypted access and refresh tokens. The `ims-gateway sdp-auth` command creates or updates this file, and the IMS Gateway updates it when it refreshes the tokens. A file of the same name in the working directory is not used.
