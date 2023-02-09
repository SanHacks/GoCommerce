## WIX API Details

### WIX API Secret Key
``b78bd781-ffaa-4baf-952e-5df62f396304``

### WIX API App ID
``250142eb-051f-44c2-a209-43229b74c05e``

### WIX API Callback URL
``https://sync.ngrok.io/``

## Wix Public Keys
******
-----BEGIN PUBLIC KEY-----
````
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAgTNOtWbm99zew9kHWr53
wTEPOnOE3fpvpV4hlGoo6vgRJMJ1nVHem9MOP3P9qVzuw7COa6l/PKC6FytyI7o2
EOwkt61+DQr/tN573GFGJQQmayRlyzaFXxBHfwbv6YYjp/5L0HytCELB3OzVlkE+
hUnM2YiFMXpmbrhqijAfsAUbVQRqT6Z7K+FreBy4nUarOgWUnrQuXlS1FQbhhQrS
ZWNPMilNJ69+XmwKTHdjgtBsVRTJKty2bwZVlaex6bmf6CvEqhMqvouAunjqyZ+5
4jMOUxT4D6mcwhsm7hEi3pdEvxC9vV55YuXP0Rni9LajoPOarSSlI3wkOCYyUU+o
+wIDAQAB
````
### Shopify Credentials

Admin Access Token: ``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``

API Key: ``18f41fb9245e4925e5eac44ba45f88b1``

API Secret Key: ``6d9c27fd83f3173e60a78dd3fc662450``
## Shopify OAuth Flow
1. The merchant makes a request to install the app.

2. The app redirects to Shopify to load the OAuth grant screen and requests the merchant to authorize the required scopes.
3. The merchant authorizes the app by consenting to the requested scopes.
4. The app receives an authorization grant. This is a temporary credential representing the authorization.
5. The app requests an access token by authenticating with Shopify and presenting the authorization grant.
6. Shopify authenticates the app, validates the authorization grant, and then issues and returns an access token. The app can now request data from Shopify.
7. The app uses the access token to make requests to the Shopify API.
8. Shopify validates the access token and returns the requested data.